// Command ddl は、repowiki の PostgreSQL の DDL パーサを評価する。
// 対象のリポジトリのマイグレーション（golang-migrate、goose）かスキーマ定義を、使い捨てのコンテナの PostgreSQL に順に適用し、
// カタログから読んだテーブルの形を正解にして、repowiki のパーサが組み立てたテーブルと比べる。
// 列、型、NULL の可否、既定値、主キー、一意制約、外部キー、CHECK 制約の数、インデックスのどれかが食い違うテーブルと、
// パーサが組み立てなかったテーブルを「形を誤ったテーブル」として数える（add-db-design の 4.1、4.2）。
//
// 使い方：
//
//	go run ./scripts/eval/ddl [-engine podman] [-image docker.io/library/postgres:17] [-json out.json] [-v] <リポジトリ>...
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	sqlanalyze "github.com/yito0000/repowiki/internal/analyze/sql"
	"github.com/yito0000/repowiki/internal/graph"
)

// SourceResult は一つの出どころの結果。
type SourceResult struct {
	Repo   string `json:"repo"`
	Source string `json:"source"`
	Origin string `json:"origin"`
	Files  int    `json:"files"`
	// Skipped はパーサが解釈できずに飛ばした文の数。ApplyError は PostgreSQL に適用できなかったときの理由。
	Skipped    int         `json:"skipped"`
	ApplyError string      `json:"applyError,omitempty"`
	Comparison *Comparison `json:"comparison,omitempty"`
	// Prefix は、途中のファイルが適用できなかったため、その手前までのファイルだけで比べたときのファイルの数。0 なら全体で比べた。
	Prefix int `json:"prefix,omitempty"`
}

func main() {
	engine := flag.String("engine", "podman", "container engine (podman or docker)")
	image := flag.String("image", "docker.io/library/postgres:17", "PostgreSQL image")
	jsonOut := flag.String("json", "", "write the detailed result as JSON to this file")
	verbose := flag.Bool("v", false, "print the mismatches of each table")
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: go run ./scripts/eval/ddl [-engine podman] [-image <image>] [-json <file>] [-v] <repository>...")
		os.Exit(2)
	}
	ctx := context.Background()
	pg := &Postgres{Engine: *engine, Container: fmt.Sprintf("repowiki-eval-ddl-%d", os.Getpid())}
	if err := pg.Start(ctx, *image); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer pg.Stop()

	var results []SourceResult
	for _, repo := range flag.Args() {
		rs, err := evalRepo(ctx, pg, repo)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", repo, err)
			continue
		}
		results = append(results, rs...)
	}
	report(os.Stdout, results, *verbose)
	if *jsonOut != "" {
		data, _ := json.MarshalIndent(results, "", "  ")
		if err := os.WriteFile(*jsonOut, data, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

var dbName = regexp.MustCompile(`[^a-z0-9_]`)

func evalRepo(ctx context.Context, pg *Postgres, repo string) ([]SourceResult, error) {
	abs, err := filepath.Abs(repo)
	if err != nil {
		return nil, err
	}
	g := graph.New()
	res, err := sqlanalyze.Analyze(sqlanalyze.Options{RepoRoot: abs}, g)
	if err != nil {
		return nil, err
	}
	var out []SourceResult
	for i, src := range res.Sources {
		if src.Origin == graph.SchemaORM {
			continue // ORM のモデルは適用できる SQL を持たない
		}
		r := SourceResult{Repo: filepath.Base(abs), Source: src.ID, Origin: src.Origin, Files: len(src.Files), Skipped: len(src.Skipped)}
		contents := map[string][]byte{}
		noTx := map[string]bool{}
		for _, f := range src.Files {
			data, err := os.ReadFile(filepath.Join(abs, filepath.FromSlash(f)))
			if err != nil {
				return nil, err
			}
			if src.Origin == graph.SchemaGoose {
				noTx[f] = gooseNoTx.Match(data)
				data = gooseUp(data)
			}
			contents[f] = data
		}
		db := dbName.ReplaceAllString(strings.ToLower(fmt.Sprintf("eval_%s_%d", filepath.Base(abs), i)), "_")
		truth, err := pg.Truth(ctx, db, src.Files, contents, noTx)
		if err != nil {
			r.ApplyError = err.Error()
			// 途中のファイルで止まった PostgreSQL 向けの出どころは、止まったファイルの手前までを両方の側で比べる
			if ae, ok := err.(*ApplyError); ok && !otherDBMS.MatchString(src.ID) {
				if k := indexOf(src.Files, ae.File); k > 0 {
					if cmp, err := comparePrefix(ctx, pg, abs, db, src, k, contents, noTx); err == nil {
						r.Prefix, r.Comparison = k, cmp
					} else {
						r.ApplyError += "; the prefix could not be compared either: " + err.Error()
					}
				}
			}
			out = append(out, r)
			continue
		}
		cmp := Compare(truth, ParsedTables(g, src.ID))
		r.Comparison = &cmp
		out = append(out, r)
	}
	return out, nil
}

// otherDBMS は、PostgreSQL 向けでないことがパスからわかる出どころ。適用に失敗しても手前までの比較はしない。
var otherDBMS = regexp.MustCompile(`(?i)(^|/)(mysql|mariadb|sqlite3?|mssql|sqlserver|oracle)(/|$|\.)`)

func indexOf(ss []string, s string) int {
	for i, x := range ss {
		if x == s {
			return i
		}
	}
	return -1
}

// comparePrefix は、出どころの最初の k 個のファイルだけを一時的なディレクトリに写して repowiki に読ませ、
// 同じ k 個のファイルを PostgreSQL に適用した正解と比べる。
func comparePrefix(ctx context.Context, pg *Postgres, root, db string, src sqlanalyze.Source, k int, contents map[string][]byte, noTx map[string]bool) (*Comparison, error) {
	tmp, err := os.MkdirTemp("", "repowiki-eval-prefix-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	files := src.Files[:k]
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			return nil, err
		}
		p := filepath.Join(tmp, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			return nil, err
		}
	}
	g := graph.New()
	res, err := sqlanalyze.Analyze(sqlanalyze.Options{RepoRoot: tmp}, g)
	if err != nil {
		return nil, err
	}
	// 写したファイルが一つだと、スキーマ定義の出どころの ID はディレクトリではなくファイルになるので、最初のファイルで探す
	id := src.ID
	for _, s := range res.Sources {
		if len(s.Files) > 0 && s.Files[0] == files[0] {
			id = s.ID
		}
	}
	truth, err := pg.Truth(ctx, db, files, contents, noTx)
	if err != nil {
		return nil, err
	}
	cmp := Compare(truth, ParsedTables(g, id))
	return &cmp, nil
}

var (
	gooseUpRe   = regexp.MustCompile(`(?i)^\s*--\s*\+goose\s+up\b`)
	gooseDownRe = regexp.MustCompile(`(?i)^\s*--\s*\+goose\s+down\b`)
	gooseNoTx   = regexp.MustCompile(`(?im)^\s*--\s*\+goose\s+no\s+transaction\b`)
)

// gooseUp は goose のマイグレーションの -- +goose Up から -- +goose Down の手前までを返す。
func gooseUp(data []byte) []byte {
	var out []string
	in := false
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		switch {
		case gooseUpRe.MatchString(line):
			in = true
		case gooseDownRe.MatchString(line):
			in = false
		case in:
			out = append(out, line)
		}
	}
	return []byte(strings.Join(out, "\n"))
}

func report(w io.Writer, results []SourceResult, verbose bool) {
	fmt.Fprintln(w, "repo\tsource\torigin\tfiles\tskipped\ttables\twrong\trate")
	total, wrong := 0, 0
	reasons := map[string]int{}
	for _, r := range results {
		if r.Comparison == nil {
			fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%d\t-\t-\tnot applied: %s\n", r.Repo, r.Source, r.Origin, r.Files, r.Skipped, firstLine(r.ApplyError))
			continue
		}
		c := r.Comparison
		total += c.Truth
		wrong += c.Wrong()
		note := ""
		if r.Prefix > 0 {
			note = fmt.Sprintf("\tfirst %d of %d files; stopped at: %s", r.Prefix, r.Files, firstLine(r.ApplyError))
		}
		if len(c.Missing) > 0 {
			reasons["missing-table"] += len(c.Missing)
		}
		for _, m := range c.Mismatches {
			for _, reason := range m.Reasons {
				reasons[reason]++
			}
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%d\t%d\t%d\t%.1f%%%s\n", r.Repo, r.Source, r.Origin, r.Files, r.Skipped, c.Truth, c.Wrong(), c.Rate(), note)
		if verbose {
			for _, t := range c.Missing {
				fmt.Fprintf(w, "  missing table %s\n", t)
			}
			for _, t := range c.Extra {
				fmt.Fprintf(w, "  extra table %s\n", t)
			}
			for _, m := range c.Mismatches {
				for _, d := range m.Details {
					fmt.Fprintf(w, "  %s: %s\n", m.Table, d)
				}
			}
		}
	}
	rate := 0.0
	if total > 0 {
		rate = float64(wrong) * 100 / float64(total)
	}
	fmt.Fprintf(w, "\ntotal: %d of %d tables have a wrong shape (%.1f%%)\n", wrong, total, rate)
	var keys []string
	for k := range reasons {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(w, "  %s: %d tables\n", k, reasons[k])
	}
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	if len(s) > 160 {
		s = s[:160] + "…"
	}
	return s
}
