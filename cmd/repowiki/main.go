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

	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/config"
	"github.com/yito0000/repowiki/internal/render"
	"github.com/yito0000/repowiki/internal/vcs"
)

// version は .evidence.json に記録する repowiki の版。リリース時に -ldflags で上書きする。
var version = "v0.1.0-dev"

const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

const usage = `usage: repowiki <command> [arguments]

commands:
  generate   analyze a repository and write the wiki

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
	set                        map[string]bool
}

const generateUsage = "usage: repowiki generate <repository path> --out <dir> [--no-llm] [--goos <os>] [--goarch <arch>] [--pkgsite auto|always|never|<URL>]\n"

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
	if !f.noLLM {
		warn("LLM summaries are not implemented yet; writing fact-only pages as with --no-llm")
	}

	res, err := golang.Analyze(ctx, golang.Options{RepoRoot: repo, OutDir: out, GOOS: cfg.GOOS, GOARCH: cfg.GOARCH, Warn: warn})
	if err != nil {
		fmt.Fprintf(stderr, "repowiki generate: %v\n", err)
		return exitError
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
	return exitOK
}
