package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/output/htmlview"
	"github.com/yito0000/repowiki/internal/output/render"
)

const htmlUsage = "usage: repowiki html <repository path> --out <wiki dir> --dest <html dir> [--source-url <url>]\n"

// runHTML は生成済みの wiki から閲覧用の HTML を書き出す。リポジトリの解析も LLM の呼び出しもしない。
func runHTML(_ context.Context, args []string, stdout, stderr io.Writer) int {
	var outFlag, destFlag, sourceURL string
	fs := flag.NewFlagSet("html", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, htmlUsage)
		fs.PrintDefaults()
	}
	fs.StringVar(&outFlag, "out", "", "output directory of the generated wiki (required)")
	fs.StringVar(&destFlag, "dest", "", "directory to write the HTML to (required); it must be empty or written by repowiki html before")
	fs.StringVar(&sourceURL, "source-url", "", "URL that source links point under, such as https://github.com/<owner>/<repo>/blob/<commit>/")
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
	if len(positional) != 1 || outFlag == "" || destFlag == "" {
		fmt.Fprint(stderr, htmlUsage)
		return exitUsage
	}
	if sourceURL != "" && !strings.HasPrefix(sourceURL, "http://") && !strings.HasPrefix(sourceURL, "https://") {
		fmt.Fprintf(stderr, "repowiki html: --source-url: must start with http:// or https://, got %q\n", sourceURL)
		return exitUsage
	}
	abs := func(p string) (string, bool) {
		a, err := filepath.Abs(p)
		if err != nil {
			fmt.Fprintf(stderr, "repowiki html: %v\n", err)
			return "", false
		}
		return a, true
	}
	repo, ok1 := abs(positional[0])
	wiki, ok2 := abs(outFlag)
	dest, ok3 := abs(destFlag)
	if !ok1 || !ok2 || !ok3 {
		return exitError
	}
	if dest == wiki {
		fmt.Fprintln(stderr, "repowiki html: --dest must differ from --out")
		return exitUsage
	}

	res, err := htmlview.Build(htmlview.Options{RepoRoot: repo, WikiDir: wiki, DestDir: dest, SourceURL: sourceURL})
	if errors.Is(err, htmlview.ErrNoEvidence) {
		fmt.Fprintf(stderr, "repowiki html: %s has no %s; run repowiki generate first\n", outFlag, render.EvidenceFileName)
		return exitError
	}
	if err != nil {
		fmt.Fprintf(stderr, "repowiki html: %v\n", err)
		return exitError
	}
	if err := htmlview.Write(dest, res.Files, res.Lang); err != nil {
		fmt.Fprintf(stderr, "repowiki html: %s: %v\n", destFlag, err)
		return exitError
	}

	if res.NoDiagrams {
		fmt.Fprintf(stderr, "repowiki html: %s has no %s; the diagrams can only be zoomed and moved. Run repowiki generate again to write it\n", outFlag, render.DiagramsFileName)
	}
	report := func(counts map[string]int, what string) {
		pages := make([]string, 0, len(counts))
		for p := range counts {
			pages = append(pages, p)
		}
		sort.Strings(pages)
		for _, p := range pages {
			fmt.Fprintf(stderr, "repowiki html: %s: %d %s\n", p, counts[p], what)
		}
	}
	report(res.Unlisted, "blocks not in "+render.EvidenceFileName+" (marked as "+htmlview.UnlistedLabel(res.Lang)+")")
	if !res.NoDiagrams {
		report(res.Static, "diagrams without matching data in "+render.DiagramsFileName+" (zoom and move only)")
	}
	fmt.Fprintf(stdout, "repowiki: wrote %d pages to %s\n", len(res.Files), destFlag)
	return exitOK
}
