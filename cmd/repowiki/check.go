package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/yito0000/repowiki/internal/pipeline"
)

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
	req := pipeline.CheckRequest{Repo: positional[0], Out: outFlag, Warn: warnTo(stderr)}
	if set["goos"] {
		req.GOOS = &goos
	}
	if set["goarch"] {
		req.GOARCH = &goarch
	}
	result, err := pipeline.Check(ctx, req)
	if code, done := exitFor("check", err, stderr); done {
		return code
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
