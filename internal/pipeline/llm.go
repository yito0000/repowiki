package pipeline

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/yito0000/repowiki/internal/generate/designdoc"
	"github.com/yito0000/repowiki/internal/generate/reference"
	"github.com/yito0000/repowiki/internal/generate/summarize"
	"github.com/yito0000/repowiki/internal/generate/testdesign"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/output/render"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/config"
	"github.com/yito0000/repowiki/internal/platform/llm"
	"github.com/yito0000/repowiki/internal/platform/llm/claudecode"
	"github.com/yito0000/repowiki/internal/platform/workspace"
)

// callBudget は一回の呼び出しの費用の上限（USD）。
const callBudget = 2.0

const componentsHeader = "# repowiki がパッケージを束ねたコンポーネント。書き換えると次の生成の入力になる。\n" +
	"# slug はページのアンカーになるので、title だけを変えれば表示名だけが変わる。\n"

// llmOutput は LLM が書いたものの集まり。
type llmOutput struct {
	summaries    *render.Summaries
	descriptions map[string][]llm.Block
	// jobs はジョブのノード ID ごとの、ジョブが作るものと出す先の説明。
	jobs map[string][]llm.Block
	// tables はテーブルのノード ID ごとの用途の説明。
	tables map[string][]llm.Block
	// infra は IaC のリソースのノード ID ごとの説明。
	infra map[string][]llm.Block
	// features はパッケージの ID を展開した機能の一覧、featureDesc は機能の slug ごとのブロック、unsorted は --frozen で一覧に足さなかった対象。
	features    *registry.Registry
	featureDesc map[string][]llm.Block
	unsorted    []string
	// domain はドメインの型の一覧、domainDesc は型のノード ID ごとの説明。
	domain     *registry.Registry
	domainDesc map[string][]llm.Block
	// tests はテスト関数のノード ID ごとのケースと分岐の判断。
	tests map[string][]llm.Block
	// usecases はユースケースの ID ごとの流れの説明、rules は規則に選ばれた関数の ID ごとの説明。
	usecases, rules map[string][]llm.Block
	// api は API 定義と結ばれていないエンドポイントのノード ID ごとの入出力の説明。
	api map[string][]llm.Block
	// moduleKeys はモジュール要約のキー、pageKeys は設計書のページのパスごとの、LLM の呼び出しのキーをまとめたもの。
	// プロダクト概要のキーの材料にする。
	moduleKeys map[string]string
	pageKeys   map[string]string
	// failed は、失敗した呼び出しがあったこと。ページは書き出し、失敗した部分は次の実行で呼び直す。
	failed bool
	// opts と mon はプロダクト概要の呼び出しに引き継ぐ。
	opts summarize.Options
	mon  *llm.UsageMonitor
}

// fill は、LLM が書いたものをページの組み立てに渡す。
func (lo *llmOutput) fill(site *render.Site, comps *registry.Registry) {
	site.Summaries = lo.summaries
	site.Components = comps
	site.ComponentDescriptions = lo.descriptions
	site.BuildDeployDescriptions = lo.jobs
	site.TableDescriptions = lo.tables
	site.InfraDescriptions = lo.infra
	site.Features = lo.features
	site.FeatureDescriptions = lo.featureDesc
	site.UnsortedFeatures = lo.unsorted
	site.APIDescriptions = lo.api
	site.Domain = lo.domain
	site.DomainDescriptions = lo.domainDesc
	site.UseCaseDescriptions = lo.usecases
	site.Rules = lo.rules
	site.TestJudgments = lo.tests
}

// llmOptions は LLM の工程に共通の設定を組み立てる。通常の実行と --dry-run で同じものを使い、キャッシュキーをそろえる。
func llmOptions(req GenerateRequest, s settings, repo string, an *analysis, mon *llm.UsageMonitor, store *cache.Store) summarize.Options {
	res := an.Result
	newClient := req.NewClient
	if newClient == nil {
		newClient = func(userSettings bool, mon *llm.UsageMonitor) llm.Client {
			return &claudecode.Client{UserSettings: userSettings, OnRateLimit: mon.Observe}
		}
	}
	client := &llm.Retrying{Client: newClient(req.UserSettings, mon), Retries: 2, Backoff: 30 * time.Second, MaxWait: 15 * time.Minute, OnAuthFailure: mon.StopForAuth}
	cfg := s.llm
	return summarize.Options{
		Graph: res.Graph, RepoRoot: repo, Client: client, Store: store,
		Models: summarize.Models{Summary: cfg.Models.Summary, Page: cfg.Models.Page},
		// 認証の環境変数はキーに入れない。repowiki の版も入れず、プロンプトの変更は種類ごとのテンプレートの版で判定する
		Common:       []string{res.GOOS + "/" + res.GOARCH, goMinorVersion(res.GoVersion), cfg.Instructions, cfg.Language, strconv.FormatBool(req.UserSettings), "callgraph=" + string(res.CallGraph)},
		Language:     cfg.Language,
		Instructions: cfg.Instructions,
		Concurrency:  s.concurrency,
		Monitor:      mon,
		Budget:       callBudget,
		Log:          req.Log,
	}
}

func newMonitor(req GenerateRequest, s settings) *llm.UsageMonitor {
	return &llm.UsageMonitor{Limit: float64(s.usageLimit) / 100, AllowCredits: req.AllowCredits}
}

// describedDatabases は、テーブルを説明させるデータベース（テーブルを一つ以上持つ出どころ）の ID を返す。
func describedDatabases(an *analysis) []string {
	var ids []string
	for _, s := range an.Schema.Sources {
		if s.Tables > 0 {
			ids = append(ids, s.ID)
		}
	}
	return ids
}

// logEstimate は要約の工程の前に出す見積もりのログを書く。通常の実行と --dry-run で同じ文言にする。
func logEstimate(log func(string), plan summarize.Plan, an *analysis, feats *registry.Registry) {
	g := an.Graph
	log(fmt.Sprintf("%d of %d LLM calls are not in the cache (about %d input tokens); grouping and describing the components take up to 2 more calls, describing the CI jobs up to %d more, describing the tables at least %d more, describing the infrastructure up to 1 more, grouping and describing the features up to %d more, and describing the endpoints up to %d more",
		plan.Misses, plan.Total, plan.Tokens, len(g.NodesOfKind(graph.KindWorkflow)), len(describedDatabases(an)), len(feats.Units)+1, summarize.APICalls(g)))
	if plan.Invalidated > 0 {
		log(fmt.Sprintf("%d of them were cached before but cannot be reused because the prompt template, models, build configuration, Go minor version, language, or instructions changed", plan.Invalidated))
	}
}

// logUseCaseEstimate は、ユースケースと規則の呼び出しの数の見積もりのログを書く。
func logUseCaseEstimate(log func(string), opts summarize.Options, glossary summarize.Glossary, ucs []designdoc.UseCase, depth int, ruleCands []string) {
	log(fmt.Sprintf("describing the use cases takes up to %d LLM calls and choosing the business rules up to %d", summarize.UseCaseCalls(opts, glossary, ucs, depth), summarize.RuleCalls(opts.Graph, ruleCands)))
}

// estimateLLM は --dry-run の見積もりを出す。LLM を呼ばず、.repowiki/ にも何も書かない。
// ユースケースと規則の数は、今ある一覧から作った用語集で数える。束ねで一覧が増えると実際の数は変わりうるので、上限として出す。
func estimateLLM(req GenerateRequest, s settings, repo string, an *analysis, u units) error {
	opts := llmOptions(req, s, repo, an, newMonitor(req, s), &cache.Store{Repo: repo})
	runner, err := summarize.New(opts)
	if err != nil {
		req.Warn(err.Error())
		return ErrLLMFailed
	}
	logEstimate(req.Log, runner.Plan(), an, u.feats)
	glossary := summarize.NewGlossary(u.feats.Units, u.comps.Units).Add("domain", u.domain.Units)
	ucs := designdoc.UseCases(an.Graph, s.llm.SequenceMaxDepth)
	ruleCands := designdoc.RuleCandidates(an.Graph, designdoc.DomainTypes(an.Graph, u.domain))
	logUseCaseEstimate(req.Log, opts, glossary, ucs, s.llm.SequenceMaxDepth, ruleCands)
	req.Log("dry run: no LLM calls were made and nothing was written")
	return nil
}

// llmRun は、LLM を呼ぶ工程に共通の値と、失敗した呼び出しがあったかを持つ。
type llmRun struct {
	req  GenerateRequest
	s    settings
	repo string
	an   *analysis
	u    units
	opts summarize.Options
	mon  *llm.UsageMonitor
	// failed は、失敗した呼び出しがあったこと。
	failed bool
}

// fail は、失敗を警告し、記録する。
func (r *llmRun) fail(msg string) {
	r.req.Warn(msg)
	r.failed = true
}

// summarizeRepo は工程 2〜9 である。要約を作り、単位を束ね、機能別リファレンスと設計書の説明を書かせる。
// 利用上限で止まったら ErrUsageLimit を、要約を使ってページを書けなければ ErrLLMFailed を返す。
func summarizeRepo(ctx context.Context, req GenerateRequest, s settings, repo string, an *analysis, u units) (*llmOutput, error) {
	r := &llmRun{req: req, s: s, repo: repo, an: an, u: u}
	result, err := r.summarizeCode(ctx)
	if err != nil {
		return nil, err
	}
	g := r.group(ctx, result)
	lo, left := r.describe(ctx, result, g)
	if r.mon.AuthFailed() {
		req.Warn(authStopMessage)
		return nil, ErrLLMFailed
	}
	if r.mon.Stopped() {
		// 残りは、束ねられていないパッケージがあれば束ねの一回、説明が書けていなければ説明の一回、書けていないワークフロー、テーブルの組、インフラ構成の数
		if !g.domainSelected {
			left++
		}
		if !g.featuresGrouped {
			left++
		}
		if !req.Frozen && len(u.comps.Unassigned(g.pkgIDs)) > 0 {
			left++
		}
		if lo.descriptions == nil {
			left++
		}
		// プロダクト概要はほかの呼び出しの後の一回
		left++
		req.Warn(usageStopMessage(r.mon, s.usageLimit, "grouping and describing the components, the CI jobs, the tables, the infrastructure, the features, the domain types, the use cases, the business rules, the test cases, the endpoints, and the product overview", left))
		return nil, ErrUsageLimit
	}
	if len(result.Failed) > 0 {
		r.fail(fmt.Sprintf("%d LLM calls failed; their summaries are missing from the pages:", len(result.Failed)))
		for _, fl := range result.Failed {
			req.Warn("  " + fl)
		}
	}
	lo.failed = r.failed
	return lo, nil
}

// summarizeCode は工程 2〜4（ファイル要約、パッケージ要約、モジュール要約）である。
func (r *llmRun) summarizeCode(ctx context.Context) (*summarize.Result, error) {
	req := r.req
	if wrote, err := config.WriteInitial(r.repo); err != nil {
		req.Warn(fmt.Sprintf("cannot write %s: %v", workspace.Config, err))
	} else if wrote {
		req.Log(fmt.Sprintf("wrote %s with language: %s; edit it to change the output language", workspace.Config, r.s.llm.Language))
	}
	if req.UserSettings {
		req.Warn("--user-settings lets Claude Code read your ~/.claude settings; editing CLAUDE.md does not regenerate existing summaries")
	}

	r.mon = newMonitor(req, r.s)
	if err := workspace.EnsureGitignore(r.repo); err != nil {
		req.Warn(fmt.Sprintf("cannot write %s: %v", workspace.Gitignore, err))
	}
	r.opts = llmOptions(req, r.s, r.repo, r.an, r.mon, &cache.Store{Repo: r.repo})
	runner, err := summarize.New(r.opts)
	if err != nil {
		req.Warn(err.Error())
		return nil, ErrLLMFailed
	}
	logEstimate(req.Log, runner.Plan(), r.an, r.u.feats)
	result := runner.Run(ctx)
	req.Log(fmt.Sprintf("made %d LLM calls; total cost $%.4f", result.Calls, result.Cost))

	if r.mon.AuthFailed() {
		req.Warn(authStopMessage)
		return nil, ErrLLMFailed
	}
	if result.Stopped {
		req.Warn(usageStopMessage(r.mon, r.s.usageLimit, "", result.Remaining))
		return nil, ErrUsageLimit
	}
	return result, nil
}

// grouping は束ねの結果である。
type grouping struct {
	// pkgIDs は要約したパッケージの ID。
	pkgIDs []string
	// expanded はパッケージの ID を展開した機能の一覧、unsorted は --frozen で一覧に足さなかった対象。
	expanded *registry.Registry
	unsorted []string
	// featuresGrouped と domainSelected は、機能の束ねとドメインの型の選択が失敗しなかったこと。
	featuresGrouped, domainSelected bool
}

// group は工程 7（機能の束ね）である。あわせて、パッケージをコンポーネントに束ね、ドメインの型を選ばせる。
// どれも一覧にないものだけを LLM に渡し、--frozen では一覧を変えない。
func (r *llmRun) group(ctx context.Context, result *summarize.Result) grouping {
	req, g, u := r.req, r.an.Graph, r.u
	out := grouping{featuresGrouped: true, domainSelected: true}

	// コンポーネント：一覧にないパッケージだけを束ねさせ、--frozen では未分類のままにする
	for _, id := range u.comps.Missing(g) {
		req.Warn(fmt.Sprintf("%s: %s is not found in the repository; edit the file if it was moved or removed", workspace.Components, id))
	}
	for _, id := range u.comps.WrongKind(g) {
		req.Warn(fmt.Sprintf("%s: %s is not a package and is ignored", workspace.Components, id))
	}
	for _, n := range summarize.SummaryPackages(g) {
		out.pkgIDs = append(out.pkgIDs, n.ID)
	}
	slices.Sort(out.pkgIDs)
	if unassigned := u.comps.Unassigned(out.pkgIDs); len(unassigned) > 0 {
		if req.Frozen {
			req.Warn(fmt.Sprintf("--frozen: %d packages are not in %s and are listed as unsorted: %s", len(unassigned), workspace.Components, strings.Join(unassigned, ", ")))
		} else if err := summarize.GroupPackages(ctx, r.opts, u.comps, unassigned, result.Packages); err != nil {
			r.fail(fmt.Sprintf("grouping packages into components failed: %v", err))
		} else if err := u.comps.Save(r.repo, workspace.Components, componentsHeader); err != nil {
			r.fail(fmt.Sprintf("cannot write %s: %v", workspace.Components, err))
		}
	}
	// 機能：一覧にない入口、設定のキー、公開 API だけを束ねさせ、--frozen では未分類のままにする
	for _, id := range u.feats.Missing(g) {
		req.Warn(fmt.Sprintf("%s: %s is not found in the repository; edit the file if it was moved or removed", workspace.Features, id))
	}
	for _, id := range u.feats.WrongKind(g) {
		req.Warn(fmt.Sprintf("%s: %s cannot be a member of a feature and is ignored", workspace.Features, id))
	}
	targets := reference.Targets(g)
	if unassigned := reference.Expand(g, u.feats).Unassigned(targets); len(unassigned) > 0 {
		if req.Frozen {
			req.Warn(fmt.Sprintf("--frozen: %d entry points, configuration keys, or public declarations are not in %s and are listed as unsorted", len(unassigned), workspace.Features))
			out.unsorted = unassigned
		} else if err := summarize.GroupFeatures(ctx, r.opts, u.feats, unassigned, result.Packages, result.Modules); err != nil {
			r.fail(fmt.Sprintf("grouping into features failed: %v", err))
			out.featuresGrouped = false
		} else if err := u.feats.Save(r.repo, workspace.Features, reference.Header); err != nil {
			r.fail(fmt.Sprintf("cannot write %s: %v", workspace.Features, err))
		}
	}
	out.expanded = reference.Expand(g, u.feats)

	// ドメインの型：domain.yaml にない候補だけを選ばせ、--frozen では選ばない
	for _, id := range u.domain.Missing(g) {
		req.Warn(fmt.Sprintf("%s: %s is not found in the repository; edit the file if it was moved or removed", workspace.Domain, id))
	}
	for _, id := range u.domain.WrongKind(g) {
		req.Warn(fmt.Sprintf("%s: %s is not a type and is ignored", workspace.Domain, id))
	}
	if cands := u.domain.Unassigned(designdoc.DomainCandidates(g)); len(cands) > 0 {
		if req.Frozen {
			req.Warn(fmt.Sprintf("--frozen: %d candidate domain types are not in %s and are not considered", len(cands), workspace.Domain))
		} else if err := summarize.SelectDomain(ctx, r.opts, u.domain, cands, designdoc.DomainCandidateLimit); err != nil {
			r.fail(fmt.Sprintf("choosing the domain types failed: %v", err))
			out.domainSelected = false
		} else if err := u.domain.Save(r.repo, workspace.Domain, designdoc.DomainHeader); err != nil {
			r.fail(fmt.Sprintf("cannot write %s: %v", workspace.Domain, err))
		}
	}
	return out
}

// describe は工程 8（機能別リファレンス）と工程 9（設計書）の説明を書かせる。利用上限で止まったときに残る呼び出しの数も返す。
func (r *llmRun) describe(ctx context.Context, result *summarize.Result, grp grouping) (*llmOutput, int) {
	g, u, opts := r.an.Graph, r.u, r.opts
	glossary := summarize.NewGlossary(u.feats.Units, u.comps.Units).Add("domain", u.domain.Units)
	descriptions, _, err := summarize.DescribeComponents(ctx, opts, u.comps.Units, result.Packages, glossary)
	var componentsKey string
	if len(u.comps.Units) > 0 {
		componentsKey = summarize.ComponentsKey(opts, u.comps.Units, result.Packages, glossary)
	}
	if err != nil {
		r.fail(fmt.Sprintf("describing the components failed: %v", err))
	}
	failAll := func(what string, failed []string) {
		for _, fl := range failed {
			r.fail(what + " failed: " + fl)
		}
	}
	// CI のジョブの説明：ワークフローごとに一回
	jobs := summarize.DescribeBuildDeploy(ctx, opts, g)
	failAll("describing the CI jobs", jobs.Failed)
	// テーブルと列の用途：データベースごとに一回（テーブルが多ければ分ける）
	tables := summarize.DescribeTables(ctx, opts, g, describedDatabases(r.an))
	failAll("describing the tables", tables.Failed)
	// インフラ構成のリソースの説明：ページごとに一回
	infraDesc := summarize.DescribeInfrastructure(ctx, opts, g)
	failAll("describing the infrastructure", infraDesc.Failed)
	// 機能のページ：機能ごとに一回
	var featureInputs []summarize.FeatureInput
	for _, un := range grp.expanded.Units {
		in := summarize.FeatureInput{Unit: un, Members: un.Members}
		for _, ex := range reference.Examples(g, r.repo, un.Members) {
			in.Examples = append(in.Examples, summarize.FeatureExample{Label: ex.Label, Code: ex.Code, Evidence: ex.Evidence})
		}
		featureInputs = append(featureInputs, in)
	}
	featureDesc := summarize.DescribeFeatures(ctx, opts, glossary, featureInputs, result.Packages)
	failAll("describing the features", featureDesc.Failed)
	// ドメインの型の説明：ページごとに一回
	domainDesc := summarize.DescribeDomain(ctx, opts, glossary, designdoc.DomainTypes(g, u.domain))
	failAll("describing the domain types", domainDesc.Failed)
	// ユースケースの流れ：ユースケースごとに一回（多ければ起点のパッケージごと）。規則：候補をページごとに一回（多ければパッケージごと）
	depth := r.s.llm.SequenceMaxDepth
	ucs := designdoc.UseCases(g, depth)
	ruleCands := designdoc.RuleCandidates(g, designdoc.DomainTypes(g, u.domain))
	logUseCaseEstimate(r.req.Log, opts, glossary, ucs, depth, ruleCands)
	ucDesc := summarize.DescribeUseCases(ctx, opts, glossary, ucs, depth)
	ruleDesc := summarize.SelectRules(ctx, opts, glossary, ruleCands)
	failAll("describing the use cases", ucDesc.Failed)
	failAll("choosing the business rules", ruleDesc.Failed)
	// テスト設計のケースと分岐の判断：テーブル駆動テストを持つパッケージごとに一回
	testJudge := summarize.JudgeTests(ctx, opts)
	failAll("judging the test cases", testJudge.Failed)
	// API 定義と結ばれていないエンドポイントの入出力：パッケージごとに一回（20 ごとに分ける）
	apiDesc := summarize.DescribeEndpoints(ctx, opts, g)
	failAll("describing the endpoints", apiDesc.Failed)

	left := jobs.Left + tables.Left + infraDesc.Left + featureDesc.Left + apiDesc.Left + domainDesc.Left + ucDesc.Left + ruleDesc.Left + testJudge.Left
	return &llmOutput{
		summaries:    &render.Summaries{Files: result.Files, Packages: result.Packages, Modules: result.Modules, Missing: result.Missing},
		descriptions: descriptions,
		jobs:         jobs.Jobs,
		tables:       tables.Tables,
		infra:        infraDesc.Resources,
		features:     grp.expanded,
		featureDesc:  featureDesc.Features,
		unsorted:     grp.unsorted,
		api:          apiDesc.Endpoints,
		domain:       u.domain,
		domainDesc:   domainDesc.Types,
		usecases:     ucDesc.Blocks,
		rules:        ruleDesc.Blocks,
		tests:        testJudge.Blocks,
		moduleKeys:   result.ModuleKeys,
		pageKeys: map[string]string{
			designdoc.ArchitecturePath:   summarize.PageKey(componentsKey),
			designdoc.BuildDeployPath:    summarize.PageKey(jobs.Keys...),
			designdoc.DatabasePath:       summarize.PageKey(tables.Keys...),
			designdoc.DomainPath:         summarize.PageKey(domainDesc.Keys...),
			designdoc.InfrastructurePath: summarize.PageKey(infraDesc.Keys...),
			designdoc.UseCasesPath:       summarize.PageKey(ucDesc.Keys...),
			designdoc.BusinessLogicPath:  summarize.PageKey(ruleDesc.Keys...),
			testdesign.PagePath:          summarize.PageKey(testJudge.Keys...),
			designdoc.APIPath:            summarize.PageKey(apiDesc.Keys...),
			reference.IndexPath:          summarize.PageKey(featureDesc.Keys...),
		},
		opts: opts,
		mon:  r.mon,
	}, left
}

// describeOverview は工程 10（プロダクト概要）である。ほかのすべての要約とページを決めた後に、目的と入口を書かせて site に渡す。
// 利用上限で止まったら ErrUsageLimit を返す。失敗したら failed を true にする。
func describeOverview(ctx context.Context, req GenerateRequest, s settings, lo *llmOutput, site *render.Site) (failed bool, err error) {
	in := summarize.OverviewInput{Modules: lo.summaries.Modules, ModuleKeys: lo.moduleKeys}
	if lo.features != nil {
		in.Features = lo.features.Units
	}
	for _, p := range site.Pages() {
		in.Pages = append(in.Pages, summarize.OverviewPage{Path: p.Path, Title: p.Title, Lead: p.Lead, Key: lo.pageKeys[p.Path]})
	}
	res := summarize.DescribeOverview(ctx, lo.opts, in)
	if res.Calls > 0 {
		req.Log(fmt.Sprintf("made %d LLM call for the product overview; cost $%.4f", res.Calls, res.Cost))
	}
	if lo.mon.AuthFailed() {
		req.Warn(authStopMessage)
		return true, nil
	}
	if res.Left > 0 {
		req.Warn(usageStopMessage(lo.mon, s.usageLimit, "describing the product overview", res.Left))
		return false, ErrUsageLimit
	}
	site.Overview = res.Blocks
	for _, fl := range res.Failed {
		req.Warn("describing the product overview failed: " + fl)
		return true, nil
	}
	return false, nil
}

// authStopMessage は、認証の失敗で止まったときのログ。
const authStopMessage = "stopped: claude could not authenticate (the login has expired, or claude is not logged in). " +
	"Run \"claude auth login\" (or set ANTHROPIC_API_KEY) and run generate again. Finished summaries are cached. The pages were not written."

// usageStopMessage は、利用上限で止まったときのログを組み立てる。止まった理由、使用率、リセットの時刻、残りの呼び出しの数を出す。
// stage が空でなければ、どの工程で止まったかを添える。
func usageStopMessage(mon *llm.UsageMonitor, limit int, stage string, left int) string {
	reason, rl, ok := mon.Status()
	msg := "stopped: " + reason
	if stage != "" {
		msg += " while " + stage
	}
	if ok {
		msg += fmt.Sprintf("; usage %.0f%% (limit %d%%)", rl.Utilization*100, limit)
		if !rl.ResetsAt.IsZero() {
			msg += "; resets at " + rl.ResetsAt.Format(time.RFC3339)
		}
	}
	return msg + fmt.Sprintf("; %d calls are left. Finished summaries are cached; run generate again later to continue. The pages were not written.", left)
}

// goMinorVersion は go env GOVERSION の値から、キャッシュキーに入れる Go のメジャー版とマイナー版（go1.27）を取り出す。
// パッチ版の更新で標準ライブラリの公開 API は変わらないので、パッチ版では要約を作り直さない。
// go1.N の形で始まらない値（devel の版など）はそのまま返す。
func goMinorVersion(v string) string {
	rest, ok := strings.CutPrefix(v, "go1.")
	if !ok {
		return v
	}
	n := 0
	for n < len(rest) && rest[n] >= '0' && rest[n] <= '9' {
		n++
	}
	if n == 0 {
		return v
	}
	return "go1." + rest[:n]
}
