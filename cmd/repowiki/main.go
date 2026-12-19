// Command repowiki はリポジトリから wiki を生成する。
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"

	"github.com/yito0000/repowiki/internal/pipeline"
	"github.com/yito0000/repowiki/internal/platform/llm"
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
	fs.IntVar(&f.concurrency, "concurrency", pipeline.DefaultConcurrency, "number of LLM calls to run at the same time")
	fs.BoolVar(&f.userSettings, "user-settings", false, "let Claude Code load your ~/.claude settings (CLAUDE.md, skills, hooks); changes to them do not invalidate the cache")
	fs.IntVar(&f.usageLimit, "usage-limit", pipeline.DefaultUsageLimit, "stop starting new LLM calls when the subscription usage reaches this percentage (1-100)")
	fs.BoolVar(&f.allowCredits, "allow-credits", false, "do not stop on the subscription usage, and continue with usage credits")
	fs.StringVar(&f.callgraph, "callgraph", pipeline.DefaultCallGraph, "algorithm of the call graph: vta or cha")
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
	req := pipeline.GenerateRequest{
		Repo: positional[0], Out: f.out,
		NoLLM: f.noLLM, DryRun: f.dryRun, Frozen: f.frozen, WithCoverage: f.withCoverage,
		UserSettings: f.userSettings, AllowCredits: f.allowCredits,
		Version:   version,
		NewClient: newClient,
		Log:       func(s string) { fmt.Fprintf(stdout, "repowiki: %s\n", s) },
		Warn:      warnTo(stderr),
	}
	if f.set["goos"] {
		req.GOOS = &f.goos
	}
	if f.set["goarch"] {
		req.GOARCH = &f.goarch
	}
	if f.set["pkgsite"] {
		req.Pkgsite = &f.pkgsite
	}
	if f.set["callgraph"] {
		req.CallGraph = &f.callgraph
	}
	if f.set["concurrency"] {
		req.Concurrency = &f.concurrency
	}
	if f.set["usage-limit"] {
		req.UsageLimit = &f.usageLimit
	}
	res, err := pipeline.Generate(ctx, req)
	if code, done := exitFor("generate", err, stderr); done {
		return code
	}
	if res.DryRun {
		return exitOK
	}
	fmt.Fprintf(stdout, "repowiki: wrote %d pages to %s\n", res.Pages, f.out)
	if res.Partial {
		return exitPartial
	}
	return exitOK
}

// newClient は LLM の Client を作る。nil なら pipeline が Claude Code を呼ぶ。テストでは偽の Client に差し替える。
var newClient func(userSettings bool, mon *llm.UsageMonitor) llm.Client

// warnTo は、警告を stderr に書く関数を返す。
func warnTo(stderr io.Writer) func(string) {
	return func(s string) { fmt.Fprintf(stderr, "repowiki: warning: %s\n", s) }
}

// exitFor は pipeline のエラーを終了コードにする。err が nil なら done は false。
// 理由を警告で伝え終えたエラー（ErrUsageLimit、ErrLLMFailed）は、ほかに何も書かない。
func exitFor(cmd string, err error, stderr io.Writer) (code int, done bool) {
	var usage *pipeline.UsageError
	switch {
	case err == nil:
		return exitOK, false
	case errors.Is(err, pipeline.ErrUsageLimit):
		return exitUsageLimit, true
	case errors.Is(err, pipeline.ErrLLMFailed):
		return exitError, true
	case errors.As(err, &usage):
		fmt.Fprintf(stderr, "repowiki %s: %v\n", cmd, err)
		return exitUsage, true
	}
	fmt.Fprintf(stderr, "repowiki %s: %v\n", cmd, err)
	return exitError, true
}
