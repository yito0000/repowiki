// Command repowiki はリポジトリから wiki を生成する。
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/analyze/golang/tests"
	"github.com/yito0000/repowiki/internal/generate/reference"
	"github.com/yito0000/repowiki/internal/generate/testdesign"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"

	"github.com/yito0000/repowiki/internal/generate/designdoc"
	"github.com/yito0000/repowiki/internal/output/render"
	"github.com/yito0000/repowiki/internal/platform/config"
	"github.com/yito0000/repowiki/internal/platform/vcs"
	"github.com/yito0000/repowiki/internal/platform/workspace"
)

// version は .evidence.json と --version に出す repowiki の版。
// リリースのバイナリでは -ldflags で上書きする。空なら、go install などで埋め込まれたビルド情報から取る。
var version = ""

func init() {
	if version == "" {
		info, _ := debug.ReadBuildInfo()
		version = buildVersion(info)
	}
}

// buildVersion は、ビルド情報に記録された本体のモジュールの版を返す。版がなければ devel を返す。
func buildVersion(info *debug.BuildInfo) string {
	if info == nil || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "devel"
	}
	return info.Main.Version
}

const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
	// exitUsageLimit は利用上限で止まったことを示す。ページは書き出さない。
	exitUsageLimit = 3
	// exitPartial は、失敗した LLM の呼び出しがあったが、ページは書き出したことを示す。
	// 失敗した部分は次の実行で呼び直す。ページを書かなかった失敗は exitError にする
	exitPartial = 4
)

const usage = `usage: repowiki <command> [arguments]

commands:
  generate   analyze a repository and write the wiki
  check      check a generated wiki against the current repository
  html       write browsable HTML from a generated wiki
  version    print the version

run "repowiki generate -h" for the flags of generate.
`

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	switch args[0] {
	case "generate":
		return runGenerate(ctx, args[1:], stdout, stderr)
	case "check":
		return runCheck(ctx, args[1:], stdout, stderr)
	case "html":
		return runHTML(ctx, args[1:], stdout, stderr)
	case "version", "--version":
		fmt.Fprintln(stdout, "repowiki "+version)
		return exitOK
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return exitOK
	default:
		fmt.Fprintf(stderr, "repowiki: unknown command %q\n\n%s", args[0], usage)
		return exitUsage
	}
}

type generateFlags struct {
	out, goos, goarch, pkgsite string
	noLLM                      bool
	dryRun                     bool
	concurrency                int
	userSettings               bool
	usageLimit                 int
	allowCredits               bool
	callgraph                  string
	frozen                     bool
	withCoverage               bool
	set                        map[string]bool
}

const generateUsage = "usage: repowiki generate <repository path> --out <dir> [--no-llm] [--dry-run] [--goos <os>] [--goarch <arch>] [--pkgsite auto|always|never|<URL>]\n" +
	"                         [--concurrency <n>] [--user-settings] [--usage-limit <percent>] [--allow-credits] [--callgraph vta|cha] [--frozen] [--with-coverage]\n"

// parseGenerate はフラグと位置引数を解釈する。フラグは位置引数の前後どちらに置いてもよい。
func parseGenerate(args []string, stderr io.Writer) (generateFlags, []string, error) {
	f := generateFlags{set: map[string]bool{}}
	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, generateUsage)
		fs.PrintDefaults()
	}
	fs.StringVar(&f.out, "out", "", "output directory of the wiki (required)")
	fs.BoolVar(&f.noLLM, "no-llm", false, "write only the facts extracted from the code, without calling an LLM")
	fs.BoolVar(&f.dryRun, "dry-run", false, "analyze the repository and print the estimate of the LLM calls, without calling an LLM or writing anything")
	fs.StringVar(&f.goos, "goos", "", "GOOS of the build configuration to analyze (default linux)")
	fs.StringVar(&f.goarch, "goarch", "", "GOARCH of the build configuration to analyze (default amd64)")
	fs.StringVar(&f.pkgsite, "pkgsite", "", "link to pkg.go.dev: auto, always, never, or the URL of a pkgsite instance (default auto)")
	fs.IntVar(&f.concurrency, "concurrency", 4, "number of LLM calls to run at the same time")
	fs.BoolVar(&f.userSettings, "user-settings", false, "let Claude Code load your ~/.claude settings (CLAUDE.md, skills, hooks); changes to them do not invalidate the cache")
	fs.IntVar(&f.usageLimit, "usage-limit", 50, "stop starting new LLM calls when the subscription usage reaches this percentage (1-100)")
	fs.BoolVar(&f.allowCredits, "allow-credits", false, "do not stop on the subscription usage, and continue with usage credits")
	fs.StringVar(&f.callgraph, "callgraph", "vta", "algorithm of the call graph: vta or cha")
	fs.BoolVar(&f.withCoverage, "with-coverage", false, "run the tests of the repository with go test -coverprofile and show the statement coverage (runs the code under analysis)")
	fs.BoolVar(&f.frozen, "frozen", false, fmt.Sprintf("keep %s, %s, %s, and %s unchanged; new packages and entry points are listed as unsorted instead of being added (without this flag, only new items are added, and existing entries, titles, and hand edits are kept)", workspace.Components, workspace.Features, workspace.Domain, workspace.Pages))

	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return f, nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			break
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
	fs.Visit(func(fl *flag.Flag) { f.set[fl.Name] = true })
	return f, positional, nil
}

func runGenerate(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	f, positional, err := parseGenerate(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return exitOK
	}
	if err != nil {
		return exitUsage
	}
	if len(positional) != 1 || f.out == "" {
		fmt.Fprint(stderr, generateUsage)
		return exitUsage
	}
	if f.dryRun && f.noLLM {
		fmt.Fprintln(stderr, "repowiki generate: --dry-run and --no-llm cannot be used together; --dry-run estimates the LLM calls, and --no-llm makes none")
		return exitUsage
	}
	if err := config.ValidateConcurrency(f.concurrency); err != nil {
		fmt.Fprintf(stderr, "repowiki generate: --concurrency: %v\n", err)
		return exitUsage
	}
	if err := config.ValidateUsageLimit(f.usageLimit); err != nil {
		fmt.Fprintf(stderr, "repowiki generate: --usage-limit: %v\n", err)
		return exitUsage
	}
	if err := config.ValidateCallGraph(f.callgraph); err != nil {
		fmt.Fprintf(stderr, "repowiki generate: --callgraph: %v\n", err)
		return exitUsage
	}
	for name, validate := range map[string]func(string) error{"goos": config.ValidateGOOS, "goarch": config.ValidateGOARCH, "pkgsite": config.ValidatePkgsite} {
		if !f.set[name] {
			continue
		}
		v := map[string]string{"goos": f.goos, "goarch": f.goarch, "pkgsite": f.pkgsite}[name]
		if err := validate(v); err != nil {
			fmt.Fprintf(stderr, "repowiki generate: --%s: %v\n", name, err)
			return exitUsage
		}
	}

	repo, err := filepath.Abs(positional[0])
	if err != nil {
		fmt.Fprintf(stderr, "repowiki generate: %v\n", err)
		return exitError
	}
	out, err := filepath.Abs(f.out)
	if err != nil {
		fmt.Fprintf(stderr, "repowiki generate: %v\n", err)
		return exitError
	}
	if st, err := os.Stat(repo); err != nil || !st.IsDir() {
		fmt.Fprintf(stderr, "repowiki generate: %s is not a directory\n", positional[0])
		return exitUsage
	}

	cfg, warns, err := config.Load(repo)
	if err != nil {
		fmt.Fprintf(stderr, "repowiki generate: %v\n", err)
		return exitUsage
	}
	warn := func(s string) { fmt.Fprintf(stderr, "repowiki: warning: %s\n", s) }
	for _, w := range warns {
		warn(w)
	}
	// コマンドラインの指定を設定ファイルより優先する
	if f.set["goos"] {
		cfg.GOOS = f.goos
	}
	if f.set["goarch"] {
		cfg.GOARCH = f.goarch
	}
	if f.set["pkgsite"] {
		cfg.Pkgsite = f.pkgsite
	}
	// フラグを指定しなかった項目は、設定ファイルの値を使う。どちらもなければフラグの既定値のまま
	if !f.set["callgraph"] && cfg.CallGraph != "" {
		f.callgraph = cfg.CallGraph
	}
	if !f.set["concurrency"] && cfg.Concurrency != 0 {
		f.concurrency = cfg.Concurrency
	}
	if !f.set["usage-limit"] && cfg.UsageLimit != 0 {
		f.usageLimit = cfg.UsageLimit
	}

	// 単位の一覧は解析の前に読み、予約した slug などの誤りがあれば始めない
	var comps, feats, domain *registry.Registry
	if !f.noLLM {
		if comps, err = registry.Load(repo, workspace.Components, "components", graph.KindPackage); err != nil {
			fmt.Fprintf(stderr, "repowiki generate: %v\n", err)
			return exitUsage
		}
		if feats, err = reference.Load(repo); err != nil {
			fmt.Fprintf(stderr, "repowiki generate: %v\n", err)
			return exitUsage
		}
		if domain, err = registry.Load(repo, workspace.Domain, designdoc.DomainKey, graph.KindType, graph.KindInterface); err != nil {
			fmt.Fprintf(stderr, "repowiki generate: %v\n", err)
			return exitUsage
		}
	}

	res, err := analyzeRepo(ctx, repo, out, cfg, golang.CallGraphMode(f.callgraph), warn)
	if err != nil {
		fmt.Fprintf(stderr, "repowiki generate: %v\n", err)
		return exitError
	}
	for _, w := range releaseTargetWarnings(res.Graph, res.GOOS, res.GOARCH) {
		warn(w)
	}
	if f.callgraph == string(golang.CallGraphCHA) {
		fmt.Fprintln(stdout, "repowiki: call graph built with CHA (--callgraph=cha)")
	}
	llmCfg := cfg.WithDefaults()
	if f.dryRun {
		// 見積もりだけを出して戻る。ページの組み立て、一覧と pages.yaml の保存、カバレッジの実行、.repowiki/ の作成はすべてこの後にある
		return estimateLLM(f, llmCfg, repo, res, stdout, warn, comps, feats, domain)
	}
	recorded, err := render.LoadFilePages(repo)
	if err != nil {
		fmt.Fprintf(stderr, "repowiki generate: %s: %v\n", workspace.Pages, err)
		return exitError
	}
	filePages := render.DecideFilePages(res.Graph, recorded, llmCfg.FilePageLines, llmCfg.FilePageDecls)
	if f.frozen {
		// 記録にある分け方のまま書き、新たに条件を満たしたファイルは警告だけにする
		var kept []string
		for _, id := range filePages {
			if slices.Contains(recorded, id) {
				kept = append(kept, id)
			} else {
				warn(fmt.Sprintf("--frozen: %s exceeds the threshold for its own page but is not in %s; it stays in the package page", id, workspace.Pages))
			}
		}
		filePages = kept
	}
	site := &render.Site{
		Graph:     res.Graph,
		RepoRoot:  repo,
		OutDir:    out,
		Pkgsite:   render.PkgsiteOptions{Mode: cfg.Pkgsite, PseudoVersion: cfg.PkgsitePseudoVersion},
		VCS:       vcs.Read(ctx, repo),
		GOOS:      res.GOOS,
		GOARCH:    res.GOARCH,
		Repowiki:  version,
		GoVersion: res.GoVersion,
		FilePages: filePages,
		MaxNodes:  llmCfg.DiagramMaxNodes,
		// ユースケースのシーケンス図は --no-llm でも描く
		SequenceDepth: llmCfg.SequenceMaxDepth,
		CHA:           res.CallGraph == golang.CallGraphCHA,
	}

	recordedDB, err := render.LoadSplitDatabases(repo)
	if err != nil {
		fmt.Fprintf(stderr, "repowiki generate: %s: %v\n", workspace.Pages, err)
		return exitError
	}
	splitDB, heldDB := designdoc.DecideSplit(res.Graph, res.Schema.Sources, recordedDB, f.frozen)
	for _, id := range heldDB {
		warn(fmt.Sprintf("--frozen: the database %s has more than %d tables but is not in %s; its tables stay in one page", id, designdoc.SplitTables, workspace.Pages))
	}
	site.DBSources = res.Schema.Sources
	site.SplitDatabases = splitDB
	site.Frozen = f.frozen
	site.InferForeignKeys = cfg.InferForeignKeys
	if f.withCoverage {
		site.Coverage = coverage(ctx, repo, res, warn)
	}

	failed := false
	if !f.noLLM {
		lo, code := summarizeRepo(ctx, f, llmCfg, repo, res, stdout, warn, comps, feats, domain)
		if code != exitOK && lo == nil {
			return code
		}
		if code == exitUsageLimit {
			return code
		}
		failed = code != exitOK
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
		recordedRef, err := render.LoadSplitReference(repo)
		if err != nil {
			fmt.Fprintf(stderr, "repowiki generate: %s: %v\n", workspace.Pages, err)
			return exitError
		}
		split := reference.DecideSplit(res.Graph, recordedRef)
		if split.ByModule && !recordedRef {
			if f.frozen {
				warn(fmt.Sprintf("--frozen: the modules are released with independent versions, but the reference is not split because %s has no split_reference", workspace.Pages))
				split = reference.Split{}
			} else {
				for _, m := range referenceMoves(res.Graph, lo.features, split) {
					fmt.Fprintf(stdout, "repowiki: the reference is split by module; moved %s\n", m)
				}
			}
		}
		site.ReferenceSplit = split
		if !f.frozen {
			if err := render.SaveSplitReference(repo, split.ByModule); err != nil {
				fmt.Fprintf(stderr, "repowiki generate: %v\n", err)
				return exitError
			}
			if err := render.SaveFilePages(repo, filePages); err != nil {
				fmt.Fprintf(stderr, "repowiki generate: %v\n", err)
				return exitError
			}
			if err := render.SaveSplitDatabases(repo, splitDB); err != nil {
				fmt.Fprintf(stderr, "repowiki generate: %v\n", err)
				return exitError
			}
		}
		// プロダクト概要は、ほかのすべての要約とページを決めた後に書かせる
		switch code := describeOverview(ctx, f, lo, site, stdout, warn); code {
		case exitOK:
		case exitError:
			failed = true
		default:
			return code
		}
	}

	files, err := site.Build()
	if err != nil {
		fmt.Fprintf(stderr, "repowiki generate: %v\n", err)
		return exitError
	}
	if err := render.Write(out, files); err != nil {
		fmt.Fprintf(stderr, "repowiki generate: %v\n", err)
		return exitError
	}
	// .evidence.json と .diagrams.json はページに数えない
	fmt.Fprintf(stdout, "repowiki: wrote %d pages to %s\n", len(files)-2, f.out)
	if failed {
		return exitPartial
	}
	return exitOK
}

// coverage は --with-coverage のとき、モジュールごとに解析対象のテストを go test -coverprofile で実行し、パッケージごとの文単位のカバレッジを返す。
// テストを実行する環境と解析のビルド構成が違うか、テストが失敗したら、警告してカバレッジを載せない。
func coverage(ctx context.Context, repo string, res *analysis, warn func(string)) map[string]testdesign.Coverage {
	if res.GOOS != runtime.GOOS || res.GOARCH != runtime.GOARCH {
		warn(fmt.Sprintf("--with-coverage: the tests cannot run for %s/%s on this %s/%s machine; set --goos and --goarch to the machine to measure the coverage", res.GOOS, res.GOARCH, runtime.GOOS, runtime.GOARCH))
		return nil
	}
	out := map[string]testdesign.Coverage{}
	for _, m := range res.Graph.NodesOfKind(graph.KindModule) {
		md, _ := graph.Data[*graph.ModuleData](m)
		if md == nil {
			continue
		}
		cov, err := tests.RunCoverage(ctx, filepath.Join(repo, filepath.FromSlash(md.Dir)), golang.TestEnv(repo, res.GOOS, res.GOARCH))
		if err != nil {
			warn("--with-coverage: the coverage is not shown: " + err.Error())
			return nil
		}
		for p, c := range cov {
			out[p] = testdesign.Coverage{Statements: c.Statements, Covered: c.Covered}
		}
	}
	return out
}

// referenceMoves は、機能別リファレンスをモジュールごとに分けたことで URL が変わった機能のページを「前 -> 後」の形で返す。
func referenceMoves(g *graph.Graph, feats *registry.Registry, split reference.Split) []string {
	if feats == nil || !split.ByModule {
		return nil
	}
	mods := reference.FeatureModules(g, feats, split)
	var out []string
	for _, u := range feats.Units {
		out = append(out, reference.FeaturePath("", u.Slug)+" -> "+reference.FeaturePath(mods[u.Slug], u.Slug))
	}
	return out
}

// releaseTargetWarnings は、リリース自動化の設定のビルドの対象に、解析に使ったビルド構成が含まれていないときの警告を返す。
// 対象が書かれていない設定は判定しない。
func releaseTargetWarnings(g *graph.Graph, goos, goarch string) []string {
	var out []string
	for _, n := range g.NodesOfKind(graph.KindReleaseTarget) {
		d, ok := graph.Data[*graph.ReleaseTargetData](n)
		if !ok {
			continue
		}
		if len(d.GOOS) > 0 && !slices.Contains(d.GOOS, goos) {
			out = append(out, fmt.Sprintf("%s builds for %s but the analysis uses GOOS=%s; files for those targets may be excluded. Set --goos or goos in %s to one of: %s",
				d.File, strings.Join(d.GOOS, ", "), goos, workspace.Config, strings.Join(d.GOOS, ", ")))
		}
		if len(d.GOARCH) > 0 && !slices.Contains(d.GOARCH, goarch) {
			out = append(out, fmt.Sprintf("%s builds for %s but the analysis uses GOARCH=%s. Set --goarch or goarch in %s to one of: %s",
				d.File, strings.Join(d.GOARCH, ", "), goarch, workspace.Config, strings.Join(d.GOARCH, ", ")))
		}
	}
	return out
}
