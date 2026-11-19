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
	"slices"
	"strings"

	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/registry"

	"github.com/yito0000/repowiki/internal/config"
	"github.com/yito0000/repowiki/internal/designdoc"
	"github.com/yito0000/repowiki/internal/render"
	"github.com/yito0000/repowiki/internal/vcs"
)

// version は .evidence.json に記録する repowiki の版。リリース時に -ldflags で上書きする。
var version = "v0.1.0-dev"

const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
	// exitUsageLimit は利用上限で止まったことを示す。ページは書き出さない。
	exitUsageLimit = 3
)

const usage = `usage: repowiki <command> [arguments]

commands:
  generate   analyze a repository and write the wiki
  check      check a generated wiki against the current repository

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
	concurrency                int
	userSettings               bool
	usageLimit                 int
	allowCredits               bool
	callgraph                  string
	frozen                     bool
	set                        map[string]bool
}

const generateUsage = "usage: repowiki generate <repository path> --out <dir> [--no-llm] [--goos <os>] [--goarch <arch>] [--pkgsite auto|always|never|<URL>]\n" +
	"                         [--concurrency <n>] [--user-settings] [--usage-limit <percent>] [--allow-credits] [--callgraph vta|cha] [--frozen]\n"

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
	fs.StringVar(&f.goos, "goos", "", "GOOS of the build configuration to analyze (default linux)")
	fs.StringVar(&f.goarch, "goarch", "", "GOARCH of the build configuration to analyze (default amd64)")
	fs.StringVar(&f.pkgsite, "pkgsite", "", "link to pkg.go.dev: auto, always, never, or the URL of a pkgsite instance (default auto)")
	fs.IntVar(&f.concurrency, "concurrency", 4, "number of LLM calls to run at the same time")
	fs.BoolVar(&f.userSettings, "user-settings", false, "let Claude Code load your ~/.claude settings (CLAUDE.md, skills, hooks); changes to them do not invalidate the cache")
	fs.IntVar(&f.usageLimit, "usage-limit", 50, "stop starting new LLM calls when the subscription usage reaches this percentage (1-100)")
	fs.BoolVar(&f.allowCredits, "allow-credits", false, "do not stop on the subscription usage, and continue with usage credits")
	fs.StringVar(&f.callgraph, "callgraph", "vta", "algorithm of the call graph: vta or cha")
	fs.BoolVar(&f.frozen, "frozen", false, "do not rewrite .repowiki/components.yaml and .repowiki/pages.yaml; new packages are listed as unsorted")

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
	if f.concurrency < 1 {
		fmt.Fprintf(stderr, "repowiki generate: --concurrency: must be 1 or more, got %d\n", f.concurrency)
		return exitUsage
	}
	if f.usageLimit < 1 || f.usageLimit > 100 {
		fmt.Fprintf(stderr, "repowiki generate: --usage-limit: must be between 1 and 100, got %d\n", f.usageLimit)
		return exitUsage
	}
	if f.callgraph != string(golang.CallGraphVTA) && f.callgraph != string(golang.CallGraphCHA) {
		fmt.Fprintf(stderr, "repowiki generate: --callgraph: invalid value %q; accepted values: vta, cha\n", f.callgraph)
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

	// 単位の一覧は解析の前に読み、予約した slug などの誤りがあれば始めない
	var comps *registry.Registry
	if !f.noLLM {
		if comps, err = registry.Load(repo, componentsRelPath, "components", graph.KindPackage); err != nil {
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
	recorded, err := render.LoadFilePages(repo)
	if err != nil {
		fmt.Fprintf(stderr, "repowiki generate: %s: %v\n", render.FilePagesRelPath, err)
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
				warn(fmt.Sprintf("--frozen: %s exceeds the threshold for its own page but is not in %s; it stays in the package page", id, render.FilePagesRelPath))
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
	}

	recordedDB, err := render.LoadSplitDatabases(repo)
	if err != nil {
		fmt.Fprintf(stderr, "repowiki generate: %s: %v\n", render.FilePagesRelPath, err)
		return exitError
	}
	splitDB, heldDB := designdoc.DecideSplit(res.Graph, res.Schema.Sources, recordedDB, f.frozen)
	for _, id := range heldDB {
		warn(fmt.Sprintf("--frozen: the database %s has more than %d tables but is not in %s; its tables stay in one page", id, designdoc.SplitTables, render.FilePagesRelPath))
	}
	site.DBSources = res.Schema.Sources
	site.SplitDatabases = splitDB
	site.Frozen = f.frozen
	site.InferForeignKeys = cfg.InferForeignKeys

	failed := false
	if !f.noLLM {
		lo, code := summarizeRepo(ctx, f, llmCfg, repo, res, stdout, warn, comps)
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
		if !f.frozen {
			if err := render.SaveFilePages(repo, filePages); err != nil {
				fmt.Fprintf(stderr, "repowiki generate: %v\n", err)
				return exitError
			}
			if err := render.SaveSplitDatabases(repo, splitDB); err != nil {
				fmt.Fprintf(stderr, "repowiki generate: %v\n", err)
				return exitError
			}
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
	fmt.Fprintf(stdout, "repowiki: wrote %d pages to %s\n", len(files)-1, f.out)
	if failed {
		return exitError
	}
	return exitOK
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
				d.File, strings.Join(d.GOOS, ", "), goos, config.RelPath, strings.Join(d.GOOS, ", ")))
		}
		if len(d.GOARCH) > 0 && !slices.Contains(d.GOARCH, goarch) {
			out = append(out, fmt.Sprintf("%s builds for %s but the analysis uses GOARCH=%s. Set --goarch or goarch in %s to one of: %s",
				d.File, strings.Join(d.GOARCH, ", "), goarch, config.RelPath, strings.Join(d.GOARCH, ", ")))
		}
	}
	return out
}
