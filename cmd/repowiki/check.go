package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/yito0000/repowiki/internal/analyze/apidef"
	"github.com/yito0000/repowiki/internal/analyze/ci"
	"github.com/yito0000/repowiki/internal/analyze/docs"
	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/analyze/infra"
	sqlanalyze "github.com/yito0000/repowiki/internal/analyze/sql"
	vcsanalyze "github.com/yito0000/repowiki/internal/analyze/vcs"
	"github.com/yito0000/repowiki/internal/generate/reference"
	"github.com/yito0000/repowiki/internal/output/render"
	"github.com/yito0000/repowiki/internal/output/verify"
	"github.com/yito0000/repowiki/internal/platform/config"
	"github.com/yito0000/repowiki/internal/platform/repofs"
	"github.com/yito0000/repowiki/internal/platform/vcs"
)

// analysis は解析の結果。構造グラフは Result.Graph にまとめて入る。
type analysis struct {
	*golang.Result
	// Schema はテーブルを組み立てたスキーマの出どころ。
	Schema sqlanalyze.Result
}

// analyzeRepo は generate と check で共通の規則でリポジトリを解析する。
func analyzeRepo(ctx context.Context, repo, out string, cfg config.Config, cg golang.CallGraphMode, warn func(string)) (*analysis, error) {
	// 実体がリポジトリの外にあるファイルは、どの解析も読まない（repofs.ReadFile）。ここで一度だけ警告する。
	// リンク先は利用者の手元のパスなので、警告には含めない
	links, err := repofs.OutsideLinks(repo, []string{out})
	if err != nil {
		return nil, err
	}
	for _, l := range links {
		warn(l + " is a symbolic link to outside the repository; it is not read")
	}
	gres, err := golang.Analyze(ctx, golang.Options{RepoRoot: repo, OutDir: out, GOOS: cfg.GOOS, GOARCH: cfg.GOARCH, Warn: warn, CallGraph: cg})
	if err != nil {
		return nil, err
	}
	res := &analysis{Result: gres}
	if err := ci.Analyze(repo, res.Graph, warn); err != nil {
		return nil, err
	}
	if _, err := vcsanalyze.Analyze(ctx, repo, res.Graph, warn); err != nil {
		return nil, err
	}
	if err := docs.Analyze(repo, out, res.Graph); err != nil {
		return nil, err
	}
	if err := infra.Analyze(repo, out, res.Graph, warn); err != nil {
		return nil, err
	}
	// API 定義はエンドポイントと gRPC のサービスに結ぶので、Go の解析の後に読む
	if err := apidef.Analyze(repo, out, res.Graph, warn); err != nil {
		return nil, err
	}
	// テーブルは Go の型を読んだ後に組み立てる。ORM のモデルと sqlc の生成型を結ぶため
	if res.Schema, err = sqlanalyze.Analyze(sqlanalyze.Options{RepoRoot: repo, OutDir: out}, res.Graph); err != nil {
		return nil, err
	}
	return res, nil
}

const checkUsage = "usage: repowiki check <repository path> --out <dir> [--goos <os>] [--goarch <arch>] [--format text|json]\n"

func runCheck(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	var outFlag, goos, goarch, format string
	set := map[string]bool{}
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, checkUsage)
		fs.PrintDefaults()
	}
	fs.StringVar(&outFlag, "out", "", "output directory of the wiki to check (required)")
	fs.StringVar(&goos, "goos", "", "GOOS of the build configuration to analyze (default linux)")
	fs.StringVar(&goarch, "goarch", "", "GOARCH of the build configuration to analyze (default amd64)")
	fs.StringVar(&format, "format", "text", "output format: text or json")
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return exitOK
			}
			return exitUsage
		}
		args = fs.Args()
		if len(args) == 0 {
			break
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
	fs.Visit(func(fl *flag.Flag) { set[fl.Name] = true })
	if len(positional) != 1 || outFlag == "" {
		fmt.Fprint(stderr, checkUsage)
		return exitUsage
	}
	if format != "text" && format != "json" {
		fmt.Fprintf(stderr, "repowiki check: --format: must be text or json, got %q\n", format)
		return exitUsage
	}
	if set["goos"] {
		if err := config.ValidateGOOS(goos); err != nil {
			fmt.Fprintf(stderr, "repowiki check: --goos: %v\n", err)
			return exitUsage
		}
	}
	if set["goarch"] {
		if err := config.ValidateGOARCH(goarch); err != nil {
			fmt.Fprintf(stderr, "repowiki check: --goarch: %v\n", err)
			return exitUsage
		}
	}
	repo, err := filepath.Abs(positional[0])
	if err != nil {
		fmt.Fprintf(stderr, "repowiki check: %v\n", err)
		return exitError
	}
	out, err := filepath.Abs(outFlag)
	if err != nil {
		fmt.Fprintf(stderr, "repowiki check: %v\n", err)
		return exitError
	}
	ev, err := render.ReadEvidence(filepath.Join(out, render.EvidenceFileName))
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintf(stderr, "repowiki check: %s has no %s; run repowiki generate first\n", outFlag, render.EvidenceFileName)
		return exitUsage
	}
	if err != nil {
		fmt.Fprintf(stderr, "repowiki check: %v\n", err)
		return exitUsage
	}
	cfg, warns, err := config.Load(repo)
	if err != nil {
		fmt.Fprintf(stderr, "repowiki check: %v\n", err)
		return exitUsage
	}
	warn := func(s string) { fmt.Fprintf(stderr, "repowiki: warning: %s\n", s) }
	for _, w := range warns {
		warn(w)
	}
	if set["goos"] {
		cfg.GOOS = goos
	}
	if set["goarch"] {
		cfg.GOARCH = goarch
	}
	res, err := analyzeRepo(ctx, repo, out, cfg, golang.CallGraphVTA, warn)
	if err != nil {
		fmt.Fprintf(stderr, "repowiki check: %v\n", err)
		return exitError
	}
	pages := map[string]string{}
	for _, p := range ev.Pages() {
		if data, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(p))); err == nil {
			pages[p] = string(data)
		}
	}
	feats, err := reference.Load(repo)
	if err != nil {
		fmt.Fprintf(stderr, "repowiki check: %v\n", err)
		return exitUsage
	}
	excluded := reference.Expand(res.Graph, feats).Excluded
	result, err := verify.Check(verify.Input{Evidence: ev, Pages: pages, Graph: res.Graph, GoVersion: res.GoVersion, HasTags: vcs.HasTags(ctx, repo), Excluded: excluded})
	if err != nil {
		fmt.Fprintf(stderr, "repowiki check: %v\n", err)
		return exitError
	}
	if format == "json" {
		if err := result.WriteJSON(stdout); err != nil {
			fmt.Fprintf(stderr, "repowiki check: %v\n", err)
			return exitError
		}
	} else {
		result.WriteText(stdout)
	}
	if result.Failed() {
		return exitError
	}
	return exitOK
}
