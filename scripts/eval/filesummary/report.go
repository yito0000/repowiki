package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/platform/llm"
)

var verdictLabel = map[string]string{supported: "正しい", contradicted: "重い矛盾", minor: "細かい矛盾", unsupported: "確かめられない"}

// writeReview は、人が採点を確かめるためのページを書く。重い矛盾、細かい矛盾、確かめられない、正しい、の順に並べる。
func writeReview(file string, c Case, rep int, row Row, blocks []llm.Block) error {
	var sb strings.Builder
	fmt.Fprintf(&sb, "# %s（%d 回目）\n\n", c.ID, rep+1)
	var fs []string
	for _, f := range c.Files {
		fs = append(fs, fmt.Sprintf("[%s](../../../../../%s)", f, f))
	}
	fmt.Fprintf(&sb, "ソース：%s\n\n", strings.Join(fs, "、"))
	fmt.Fprintf(&sb, "生成：%s ／ 判定：%s ／ 重い矛盾 %.0f・細かい矛盾 %.0f・確かめられない %.0f・全 %.0f ブロック\n\n", row.Model, row.JudgeModel, row.Grade["wrong"], row.Grade["minor"], row.Grade["unverified"], row.Grade["blocks"])
	vs := append([]Verdict(nil), row.Meta.Verdicts...)
	order := map[string]int{contradicted: 0, minor: 1, unsupported: 2, supported: 3}
	sort.SliceStable(vs, func(i, j int) bool { return order[vs[i].Verdict] < order[vs[j].Verdict] })
	for _, v := range vs {
		b := blocks[v.Block-1]
		fmt.Fprintf(&sb, "## ブロック %d：%s\n\n", v.Block, verdictLabel[v.Verdict])
		if len(c.Files) > 1 {
			fmt.Fprintf(&sb, "対象：`%s`\n\n", b.Target)
		}
		f := fence(b.Text)
		fmt.Fprintf(&sb, "%stext\n%s\n%s\n\n判定の理由：%s\n\n", f, b.Text, f, v.Explanation)
		if v.Quote != "" {
			f = fence(v.Quote)
			fmt.Fprintf(&sb, "%sgo\n%s\n%s\n\n", f, v.Quote, f)
		}
	}
	return os.WriteFile(file, []byte(sb.String()), 0o644)
}

// price は 100 万トークンあたりの USD。2026-12-10 時点の Anthropic API の定価。
type price struct{ in, out, read float64 }

var prices = map[string]price{
	"claude-sonnet-5-5": {2, 10, 0.10},
	"claude-sonnet-5-6": {2, 10, 0.10},
	"claude-opus-5-5":   {4, 20, 0.20},
	"claude-opus-5-6":   {4, 20, 0.20},
	"claude-haiku-5-5":  {0.10, 0.50, 0.01}, // 入力が 10 万トークンまでの単価
}

// cost は定価に換算した費用。キャッシュの書き込みは、5 分が入力の 1.25 倍、1 時間が 2 倍。
func cost(model string, u Usage) (float64, error) {
	p, ok := prices[model]
	if !ok {
		return 0, fmt.Errorf("no price for %s", model)
	}
	w5 := float64(u.CacheWrite - u.CacheWrite1h)
	return (float64(u.Input)*p.in + float64(u.Output)*p.out + float64(u.CacheRead)*p.read + w5*p.in*1.25 + float64(u.CacheWrite1h)*p.in*2) / 1e6, nil
}

// stat は平均と 95% 信頼区間の半幅（正規近似）。
func stat(xs []float64) (mean, half float64) {
	if len(xs) == 0 {
		return math.NaN(), math.NaN()
	}
	for _, x := range xs {
		mean += x
	}
	mean /= float64(len(xs))
	if len(xs) < 2 {
		return mean, math.NaN()
	}
	var ss float64
	for _, x := range xs {
		ss += (x - mean) * (x - mean)
	}
	return mean, 1.96 * math.Sqrt(ss/float64(len(xs)-1)/float64(len(xs)))
}

// wilson は割合の 95% 信頼区間。全件が合格か不合格でも幅が 0 にならない。
func wilson(p float64, n int) (lo, hi float64) {
	const z = 1.96
	N := float64(n)
	c := (p + z*z/(2*N)) / (1 + z*z/N)
	h := z * math.Sqrt(p*(1-p)/N+z*z/(4*N*N)) / (1 + z*z/N)
	return max(0, c-h), min(1, c+h)
}

// caseMeans は、ケースごとに繰り返しの平均を取る。
func caseMeans(rows []Row, f func(Row) (float64, bool)) map[string]float64 {
	sum, n := map[string]float64{}, map[string]int{}
	for _, r := range rows {
		if r.Status != "ok" {
			continue
		}
		if x, ok := f(r); ok {
			sum[r.PromptID] += x
			n[r.PromptID]++
		}
	}
	for id := range sum {
		sum[id] /= float64(n[id])
	}
	return sum
}

func values(m map[string]float64) []float64 {
	var out []float64
	for _, x := range m {
		out = append(out, x)
	}
	return out
}

func metric(id string) func(Row) (float64, bool) {
	return func(r Row) (float64, bool) { x, ok := r.Grade[id]; return x, ok }
}

// runSummary は、results.jsonl の行から集計し直して表を出す。
func runSummary(args []string) error {
	fs := flag.NewFlagSet("summary", flag.ExitOnError)
	fs.Parse(args)
	variants := fs.Args()
	if len(variants) == 0 {
		variants = []string{"baseline"}
	}
	var base []Row
	for i, v := range variants {
		rows, err := readRows(filepath.Join(flowDir, v, "results.jsonl"))
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return fmt.Errorf("%s has no results", v)
		}
		var genCost, judgeCost, reported float64
		truncated, retried := 0, 0
		for _, r := range rows {
			if r.Meta.Grader != rows[0].Meta.Grader || i > 0 && r.Meta.Grader != base[0].Meta.Grader {
				return fmt.Errorf("%s: rows were graded by different graders; run with -regrade", v)
			}
			c, err := cost(r.Model, r.Usage)
			if err != nil {
				return err
			}
			genCost += c
			reported += r.Meta.ReportedCost
			if r.JudgeUsage != nil {
				if c, err = cost(r.JudgeModel, *r.JudgeUsage); err != nil {
					return err
				}
				judgeCost += c
			}
			if r.Status != "ok" {
				truncated++
			}
			if r.Meta.Attempts > 1 {
				retried++
			}
		}
		errRows, err := os.ReadFile(filepath.Join(flowDir, v, "errors.jsonl"))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		clean := values(caseMeans(rows, metric("clean")))
		p, _ := stat(clean)
		lo, hi := wilson(p, len(clean))
		fmt.Printf("%s  %s  cases %d  rows %d  truncated %d  failed attempts %d  rows with retries %d\n", v, rows[0].Model, len(clean), len(rows), truncated, strings.Count(string(errRows), "\n"), retried)
		fmt.Printf("  clean       %.1f%%  [%.1f, %.1f]\n", p*100, lo*100, hi*100)
		for _, id := range []string{"wrong", "minor", "unverified", "blocks", "coverage"} {
			m, h := stat(values(caseMeans(rows, metric(id))))
			fmt.Printf("  %-10s  %.2f  ±%.2f per case\n", id, m, h)
		}
		lat, h := stat(values(caseMeans(rows, func(r Row) (float64, bool) { return r.LatencyS, true })))
		fmt.Printf("  latency     %.1fs  ±%.1f\n", lat, h)
		fmt.Printf("  cost        $%.4f per summary (Claude Code reported $%.4f), judge $%.4f per summary, total $%.2f\n", genCost/float64(len(rows)), reported/float64(len(rows)), judgeCost/float64(len(rows)), genCost+judgeCost)
		if i == 0 {
			base = rows
			continue
		}
		for _, id := range []string{"clean", "wrong", "minor", "unverified", "coverage"} {
			a, b := caseMeans(base, metric(id)), caseMeans(rows, metric(id))
			var d []float64
			for id, x := range b {
				if y, ok := a[id]; ok {
					d = append(d, x-y)
				}
			}
			m, h := stat(d)
			fmt.Printf("  vs %s  %-10s  %+.2f  ±%.2f over %d paired cases\n", variants[0], id, m, h, len(d))
		}
	}
	return nil
}
