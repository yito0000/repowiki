package main

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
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
)

// callBudget は一回の呼び出しの費用の上限（USD）。
const callBudget = 2.0

// newClient は LLM の Client を作る。テストでは偽の Client に差し替える。
var newClient = func(userSettings bool, mon *llm.UsageMonitor) llm.Client {
	return &claudecode.Client{UserSettings: userSettings, OnRateLimit: mon.Observe}
}

// componentsRelPath はコンポーネントの一覧の、リポジトリのルートからの位置。
const componentsRelPath = ".repowiki/components.yaml"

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
	// opts と mon はプロダクト概要の呼び出しに引き継ぐ。
	opts summarize.Options
	mon  *llm.UsageMonitor
}

// llmOptions は LLM の段階に共通の設定を組み立てる。通常の実行と --dry-run で同じものを使い、キャッシュキーをそろえる。
func llmOptions(f generateFlags, cfg config.Config, repo string, an *analysis, mon *llm.UsageMonitor, store *cache.Store, logf func(string, ...any)) summarize.Options {
	res := an.Result
	client := &llm.Retrying{Client: newClient(f.userSettings, mon), Retries: 2, Backoff: 30 * time.Second, MaxWait: 15 * time.Minute, OnAuthFailure: mon.StopForAuth}
	return summarize.Options{
		Graph: res.Graph, RepoRoot: repo, Client: client, Store: store,
		Models: summarize.Models{Summary: cfg.Models.Summary, Page: cfg.Models.Page},
		// 認証の環境変数はキーに入れない。repowiki の版も入れず、プロンプトの変更は種類ごとのテンプレートの版で判定する
		Common:       []string{res.GOOS + "/" + res.GOARCH, goMinorVersion(res.GoVersion), cfg.Instructions, cfg.Language, strconv.FormatBool(f.userSettings), "callgraph=" + string(res.CallGraph)},
		Language:     cfg.Language,
		Instructions: cfg.Instructions,
		Concurrency:  f.concurrency,
		Monitor:      mon,
		Budget:       callBudget,
		Log:          func(s string) { logf("%s", s) },
	}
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

// logEstimate は要約の段階の前に出す見積もりのログを書く。通常の実行と --dry-run で同じ文言にする。
func logEstimate(logf func(string, ...any), plan summarize.Plan, an *analysis, feats *registry.Registry) {
	g := an.Graph
	logf("%d of %d LLM calls are not in the cache (about %d input tokens); grouping and describing the components take up to 2 more calls, describing the CI jobs up to %d more, describing the tables at least %d more, describing the infrastructure up to 1 more, grouping and describing the features up to %d more, and describing the endpoints up to %d more",
		plan.Misses, plan.Total, plan.Tokens, len(g.NodesOfKind(graph.KindWorkflow)), len(describedDatabases(an)), len(feats.Units)+1, summarize.APICalls(g))
	if plan.Invalidated > 0 {
		logf("%d of them were cached before but cannot be reused because the prompt template, models, build configuration, Go minor version, language, or instructions changed", plan.Invalidated)
	}
}

// estimateLLM は --dry-run の見積もりを出す。LLM を呼ばず、.repowiki/ にも何も書かない。
// ユースケースと規則の数は、今ある一覧から作った用語集で数える。束ねで一覧が増えると実際の数は変わりうるので、上限として出す。
func estimateLLM(f generateFlags, cfg config.Config, repo string, an *analysis, stdout io.Writer, warn func(string), comps, feats, domain *registry.Registry) int {
	logf := func(format string, a ...any) { fmt.Fprintf(stdout, "repowiki: "+format+"\n", a...) }
	mon := &llm.UsageMonitor{Limit: float64(f.usageLimit) / 100, AllowCredits: f.allowCredits}
	opts := llmOptions(f, cfg, repo, an, mon, &cache.Store{Root: filepath.Join(repo, ".repowiki")}, logf)
	runner, err := summarize.New(opts)
	if err != nil {
		warn(err.Error())
		return exitError
	}
	logEstimate(logf, runner.Plan(), an, feats)
	glossary := summarize.NewGlossary(feats.Units, comps.Units).Add("domain", domain.Units)
	ucs := designdoc.UseCases(an.Graph, cfg.SequenceMaxDepth)
	ruleCands := designdoc.RuleCandidates(an.Graph, designdoc.DomainTypes(an.Graph, domain))
	logf("describing the use cases takes up to %d LLM calls and choosing the business rules up to %d", summarize.UseCaseCalls(opts, glossary, ucs, cfg.SequenceMaxDepth), summarize.RuleCalls(an.Graph, ruleCands))
	logf("dry run: no LLM calls were made and nothing was written")
	return exitOK
}

// summarizeRepo は要約とコンポーネントの束ねと説明を作る。利用上限で止まったら exitUsageLimit を、失敗した呼び出しがあれば exitError を返す。
// 要約を使ってページを書けない場合は nil を返す。
func summarizeRepo(ctx context.Context, f generateFlags, cfg config.Config, repo string, an *analysis, stdout io.Writer, warn func(string), comps, feats, domain *registry.Registry) (*llmOutput, int) {
	res := an.Result
	logf := func(format string, a ...any) { fmt.Fprintf(stdout, "repowiki: "+format+"\n", a...) }
	if wrote, err := config.WriteInitial(repo); err != nil {
		warn(fmt.Sprintf("cannot write %s: %v", config.RelPath, err))
	} else if wrote {
		logf("wrote %s with language: %s; edit it to change the output language", config.RelPath, cfg.Language)
	}
	if f.userSettings {
		warn("--user-settings lets Claude Code read your ~/.claude settings; editing CLAUDE.md does not regenerate existing summaries")
	}

	mon := &llm.UsageMonitor{Limit: float64(f.usageLimit) / 100, AllowCredits: f.allowCredits}
	store := &cache.Store{Root: filepath.Join(repo, ".repowiki")}
	if err := cache.EnsureGitignore(store.Root); err != nil {
		warn(fmt.Sprintf("cannot write .repowiki/.gitignore: %v", err))
	}
	opts := llmOptions(f, cfg, repo, an, mon, store, logf)
	runner, err := summarize.New(opts)
	if err != nil {
		warn(err.Error())
		return nil, exitError
	}
	dbSources := describedDatabases(an)
	logEstimate(logf, runner.Plan(), an, feats)
	result := runner.Run(ctx)
	logf("made %d LLM calls; total cost $%.4f", result.Calls, result.Cost)

	if mon.AuthFailed() {
		warn(authStopMessage)
		return nil, exitError
	}
	if result.Stopped {
		warn(usageStopMessage(mon, f.usageLimit, "", result.Remaining))
		return nil, exitUsageLimit
	}
	code := exitOK

	// コンポーネント：一覧にないパッケージだけを束ねさせ、--frozen では未分類のままにする
	for _, id := range comps.Missing(res.Graph) {
		warn(fmt.Sprintf("%s: %s is not found in the repository; edit the file if it was moved or removed", componentsRelPath, id))
	}
	for _, id := range comps.WrongKind(res.Graph) {
		warn(fmt.Sprintf("%s: %s is not a package and is ignored", componentsRelPath, id))
	}
	var pkgIDs []string
	for _, n := range summarize.SummaryPackages(res.Graph) {
		pkgIDs = append(pkgIDs, n.ID)
	}
	slices.Sort(pkgIDs)
	if unassigned := comps.Unassigned(pkgIDs); len(unassigned) > 0 {
		if f.frozen {
			warn(fmt.Sprintf("--frozen: %d packages are not in %s and are listed as unsorted: %s", len(unassigned), componentsRelPath, strings.Join(unassigned, ", ")))
		} else if err := summarize.GroupPackages(ctx, opts, comps, unassigned, result.Packages); err != nil {
			warn(fmt.Sprintf("grouping packages into components failed: %v", err))
			code = exitError
		} else if err := comps.Save(repo, componentsRelPath, componentsHeader); err != nil {
			warn(fmt.Sprintf("cannot write %s: %v", componentsRelPath, err))
			code = exitError
		}
	}
	// 機能：一覧にない入口、設定のキー、公開 API だけを束ねさせ、--frozen では未分類のままにする
	for _, id := range feats.Missing(res.Graph) {
		warn(fmt.Sprintf("%s: %s is not found in the repository; edit the file if it was moved or removed", reference.RelPath, id))
	}
	for _, id := range feats.WrongKind(res.Graph) {
		warn(fmt.Sprintf("%s: %s cannot be a member of a feature and is ignored", reference.RelPath, id))
	}
	targets := reference.Targets(res.Graph)
	var unsorted []string
	featuresGrouped := true
	if unassigned := reference.Expand(res.Graph, feats).Unassigned(targets); len(unassigned) > 0 {
		if f.frozen {
			warn(fmt.Sprintf("--frozen: %d entry points, configuration keys, or public declarations are not in %s and are listed as unsorted", len(unassigned), reference.RelPath))
			unsorted = unassigned
		} else if err := summarize.GroupFeatures(ctx, opts, feats, unassigned, result.Packages, result.Modules); err != nil {
			warn(fmt.Sprintf("grouping into features failed: %v", err))
			featuresGrouped = false
			code = exitError
		} else if err := feats.Save(repo, reference.RelPath, reference.Header); err != nil {
			warn(fmt.Sprintf("cannot write %s: %v", reference.RelPath, err))
			code = exitError
		}
	}
	expanded := reference.Expand(res.Graph, feats)

	// ドメインの型：domain.yaml にない候補だけを選ばせ、--frozen では選ばない
	for _, id := range domain.Missing(res.Graph) {
		warn(fmt.Sprintf("%s: %s is not found in the repository; edit the file if it was moved or removed", designdoc.DomainRelPath, id))
	}
	for _, id := range domain.WrongKind(res.Graph) {
		warn(fmt.Sprintf("%s: %s is not a type and is ignored", designdoc.DomainRelPath, id))
	}
	domainSelected := true
	if cands := domain.Unassigned(designdoc.DomainCandidates(res.Graph)); len(cands) > 0 {
		if f.frozen {
			warn(fmt.Sprintf("--frozen: %d candidate domain types are not in %s and are not considered", len(cands), designdoc.DomainRelPath))
		} else if err := summarize.SelectDomain(ctx, opts, domain, cands, designdoc.DomainCandidateLimit); err != nil {
			warn(fmt.Sprintf("choosing the domain types failed: %v", err))
			domainSelected = false
			code = exitError
		} else if err := domain.Save(repo, designdoc.DomainRelPath, designdoc.DomainHeader); err != nil {
			warn(fmt.Sprintf("cannot write %s: %v", designdoc.DomainRelPath, err))
			code = exitError
		}
	}
	glossary := summarize.NewGlossary(feats.Units, comps.Units).Add("domain", domain.Units)
	descriptions, cost, err := summarize.DescribeComponents(ctx, opts, comps.Units, result.Packages, glossary)
	var componentsKey string
	if len(comps.Units) > 0 {
		componentsKey = summarize.ComponentsKey(opts, comps.Units, result.Packages, glossary)
	}
	result.Cost += cost
	if err != nil {
		warn(fmt.Sprintf("describing the components failed: %v", err))
		code = exitError
	}
	// CI のジョブの説明：ワークフローごとに一回
	jobs := summarize.DescribeBuildDeploy(ctx, opts, res.Graph)
	result.Cost += jobs.Cost
	for _, fl := range jobs.Failed {
		warn("describing the CI jobs failed: " + fl)
		code = exitError
	}
	// テーブルと列の用途：データベースごとに一回（テーブルが多ければ分ける）
	tables := summarize.DescribeTables(ctx, opts, res.Graph, dbSources)
	result.Cost += tables.Cost
	for _, fl := range tables.Failed {
		warn("describing the tables failed: " + fl)
		code = exitError
	}
	// インフラ構成のリソースの説明：ページごとに一回
	infraDesc := summarize.DescribeInfrastructure(ctx, opts, res.Graph)
	result.Cost += infraDesc.Cost
	for _, fl := range infraDesc.Failed {
		warn("describing the infrastructure failed: " + fl)
		code = exitError
	}
	// 機能のページ：機能ごとに一回
	var featureInputs []summarize.FeatureInput
	for _, u := range expanded.Units {
		in := summarize.FeatureInput{Unit: u, Members: u.Members}
		for _, ex := range reference.Examples(res.Graph, repo, u.Members) {
			in.Examples = append(in.Examples, summarize.FeatureExample{Label: ex.Label, Code: ex.Code, Evidence: ex.Evidence})
		}
		featureInputs = append(featureInputs, in)
	}
	featureDesc := summarize.DescribeFeatures(ctx, opts, glossary, featureInputs, result.Packages)
	result.Cost += featureDesc.Cost
	for _, fl := range featureDesc.Failed {
		warn("describing the features failed: " + fl)
		code = exitError
	}
	// ドメインの型の説明：ページごとに一回
	domainDesc := summarize.DescribeDomain(ctx, opts, glossary, designdoc.DomainTypes(res.Graph, domain))
	result.Cost += domainDesc.Cost
	for _, fl := range domainDesc.Failed {
		warn("describing the domain types failed: " + fl)
		code = exitError
	}
	// ユースケースの流れ：ユースケースごとに一回（多ければ起点のパッケージごと）。規則：候補をページごとに一回（多ければパッケージごと）
	ucs := designdoc.UseCases(res.Graph, cfg.SequenceMaxDepth)
	ruleCands := designdoc.RuleCandidates(res.Graph, designdoc.DomainTypes(res.Graph, domain))
	logf("describing the use cases takes up to %d LLM calls and choosing the business rules up to %d", summarize.UseCaseCalls(opts, glossary, ucs, cfg.SequenceMaxDepth), summarize.RuleCalls(res.Graph, ruleCands))
	ucDesc := summarize.DescribeUseCases(ctx, opts, glossary, ucs, cfg.SequenceMaxDepth)
	ruleDesc := summarize.SelectRules(ctx, opts, glossary, ruleCands)
	for _, r := range []struct {
		res  summarize.DescribeResult
		what string
	}{{ucDesc, "describing the use cases"}, {ruleDesc, "choosing the business rules"}} {
		result.Cost += r.res.Cost
		for _, fl := range r.res.Failed {
			warn(r.what + " failed: " + fl)
			code = exitError
		}
	}
	// テスト設計のケースと分岐の判断：テーブル駆動テストを持つパッケージごとに一回
	testJudge := summarize.JudgeTests(ctx, opts)
	result.Cost += testJudge.Cost
	for _, fl := range testJudge.Failed {
		warn("judging the test cases failed: " + fl)
		code = exitError
	}
	// API 定義と結ばれていないエンドポイントの入出力：パッケージごとに一回（20 ごとに分ける）
	apiDesc := summarize.DescribeEndpoints(ctx, opts, res.Graph)
	result.Cost += apiDesc.Cost
	for _, fl := range apiDesc.Failed {
		warn("describing the endpoints failed: " + fl)
		code = exitError
	}
	if mon.AuthFailed() {
		warn(authStopMessage)
		return nil, exitError
	}
	if mon.Stopped() {
		// 残りは、束ねられていないパッケージがあれば束ねの一回、説明が書けていなければ説明の一回、書けていないワークフロー、テーブルの組、インフラ構成の数
		left := jobs.Left + tables.Left + infraDesc.Left + featureDesc.Left + apiDesc.Left + domainDesc.Left + ucDesc.Left + ruleDesc.Left + testJudge.Left
		if !domainSelected {
			left++
		}
		if !featuresGrouped {
			left++
		}
		if !f.frozen && len(comps.Unassigned(pkgIDs)) > 0 {
			left++
		}
		if descriptions == nil {
			left++
		}
		// プロダクト概要はほかの呼び出しの後の一回
		left++
		warn(usageStopMessage(mon, f.usageLimit, "grouping and describing the components, the CI jobs, the tables, the infrastructure, the features, the domain types, the use cases, the business rules, the test cases, the endpoints, and the product overview", left))
		return nil, exitUsageLimit
	}

	if len(result.Failed) > 0 {
		warn(fmt.Sprintf("%d LLM calls failed; their summaries are missing from the pages:", len(result.Failed)))
		for _, fl := range result.Failed {
			warn("  " + fl)
		}
		code = exitError
	}
	return &llmOutput{
		summaries:    &render.Summaries{Files: result.Files, Packages: result.Packages, Modules: result.Modules, Missing: result.Missing},
		descriptions: descriptions,
		jobs:         jobs.Jobs,
		tables:       tables.Tables,
		infra:        infraDesc.Resources,
		features:     expanded,
		featureDesc:  featureDesc.Features,
		unsorted:     unsorted,
		api:          apiDesc.Endpoints,
		domain:       domain,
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
		mon:  mon,
	}, code
}

// describeOverview は、ほかのすべての要約とページを決めた後に、プロダクト概要の目的と入口を書かせて site に渡す。
// 利用上限で止まったら exitUsageLimit を、失敗したら exitError を返す。
func describeOverview(ctx context.Context, f generateFlags, lo *llmOutput, site *render.Site, stdout io.Writer, warn func(string)) int {
	in := summarize.OverviewInput{Modules: lo.summaries.Modules, ModuleKeys: lo.moduleKeys}
	if lo.features != nil {
		in.Features = lo.features.Units
	}
	for _, p := range site.Pages() {
		in.Pages = append(in.Pages, summarize.OverviewPage{Path: p.Path, Title: p.Title, Lead: p.Lead, Key: lo.pageKeys[p.Path]})
	}
	res := summarize.DescribeOverview(ctx, lo.opts, in)
	if res.Calls > 0 {
		fmt.Fprintf(stdout, "repowiki: made %d LLM call for the product overview; cost $%.4f\n", res.Calls, res.Cost)
	}
	if lo.mon.AuthFailed() {
		warn(authStopMessage)
		return exitError
	}
	if res.Left > 0 {
		warn(usageStopMessage(lo.mon, f.usageLimit, "describing the product overview", res.Left))
		return exitUsageLimit
	}
	site.Overview = res.Blocks
	for _, fl := range res.Failed {
		warn("describing the product overview failed: " + fl)
		return exitError
	}
	return exitOK
}

// authStopMessage は、認証の失敗で止まったときのログ。
const authStopMessage = "stopped: claude could not authenticate (the login has expired, or claude is not logged in). " +
	"Run \"claude auth login\" (or set ANTHROPIC_API_KEY) and run generate again. Finished summaries are cached. The pages were not written."

// usageStopMessage は、利用上限で止まったときのログを組み立てる。止まった理由、使用率、リセットの時刻、残りの呼び出しの数を出す。
// stage が空でなければ、どの段階で止まったかを添える。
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
