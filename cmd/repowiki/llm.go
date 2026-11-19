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

	"github.com/yito0000/repowiki/internal/cache"
	"github.com/yito0000/repowiki/internal/config"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/llm"
	"github.com/yito0000/repowiki/internal/llm/claudecode"
	"github.com/yito0000/repowiki/internal/registry"
	"github.com/yito0000/repowiki/internal/render"
	"github.com/yito0000/repowiki/internal/summarize"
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
}

// summarizeRepo は要約とコンポーネントの束ねと説明を作る。利用上限で止まったら exitUsageLimit を、失敗した呼び出しがあれば exitError を返す。
// 要約を使ってページを書けない場合は nil を返す。
func summarizeRepo(ctx context.Context, f generateFlags, cfg config.Config, repo string, an *analysis, stdout io.Writer, warn func(string), comps *registry.Registry) (*llmOutput, int) {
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
	client := &llm.Retrying{Client: newClient(f.userSettings, mon), Retries: 2, Backoff: 30 * time.Second, MaxWait: 15 * time.Minute}
	store := &cache.Store{Root: filepath.Join(repo, ".repowiki")}
	if err := cache.EnsureGitignore(store.Root); err != nil {
		warn(fmt.Sprintf("cannot write .repowiki/.gitignore: %v", err))
	}
	opts := summarize.Options{
		Graph: res.Graph, RepoRoot: repo, Client: client, Store: store,
		Models: summarize.Models{Summary: cfg.Models.Summary, Page: cfg.Models.Page},
		// 認証の環境変数はキーに入れない
		Common:       []string{version, res.GOOS + "/" + res.GOARCH, res.GoVersion, cfg.Instructions, cfg.Language, strconv.FormatBool(f.userSettings), "callgraph=" + string(res.CallGraph)},
		Language:     cfg.Language,
		Instructions: cfg.Instructions,
		Concurrency:  f.concurrency,
		Monitor:      mon,
		Budget:       callBudget,
		Log:          func(s string) { logf("%s", s) },
	}
	runner, err := summarize.New(opts)
	if err != nil {
		warn(err.Error())
		return nil, exitError
	}
	plan := runner.Plan()
	workflows := len(res.Graph.NodesOfKind(graph.KindWorkflow))
	var dbSources []string
	for _, s := range an.Schema.Sources {
		if s.Tables > 0 {
			dbSources = append(dbSources, s.ID)
		}
	}
	logf("%d of %d LLM calls are not in the cache (about %d input tokens); grouping and describing the components take up to 2 more calls, describing the CI jobs up to %d more, describing the tables at least %d more, and describing the infrastructure up to 1 more",
		plan.Misses, plan.Total, plan.Tokens, workflows, len(dbSources))
	if plan.Invalidated > 0 {
		logf("%d of them were cached before but cannot be reused because the repowiki version, prompt template, models, build configuration, Go version, language, or instructions changed", plan.Invalidated)
	}
	result := runner.Run(ctx)
	logf("made %d LLM calls; total cost $%.4f", result.Calls, result.Cost)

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
	descriptions, cost, err := summarize.DescribeComponents(ctx, opts, comps.Units, result.Packages)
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
	if mon.Stopped() {
		// 残りは、束ねられていないパッケージがあれば束ねの一回、説明が書けていなければ説明の一回、書けていないワークフロー、テーブルの組、インフラ構成の数
		left := jobs.Left + tables.Left + infraDesc.Left
		if !f.frozen && len(comps.Unassigned(pkgIDs)) > 0 {
			left++
		}
		if descriptions == nil {
			left++
		}
		warn(usageStopMessage(mon, f.usageLimit, "grouping and describing the components, the CI jobs, the tables, and the infrastructure", left))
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
	}, code
}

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
