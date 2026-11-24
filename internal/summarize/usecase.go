package summarize

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/yito0000/repowiki/internal/cache"
	"github.com/yito0000/repowiki/internal/designdoc"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/llm"
)

// UseCaseSections はユースケースの流れの説明の節。RuleSections は規則の説明の節。
var (
	UseCaseSections = []string{"flow"}
	RuleSections    = []string{"rule"}
)

// 呼び出しをまとめる閾値。ユースケースが UseCaseGroupLimit を超えたら起点のパッケージごとに、
// 規則の候補が RuleGroupLimit を超えたら関数のパッケージごとに一回にまとめる。
const (
	UseCaseGroupLimit = 50
	RuleGroupLimit    = 100
)

// DescribeResult はユースケースと規則の説明の結果。
type DescribeResult struct {
	// Keys はこの結果を作った呼び出しのキャッシュキー。プロダクト概要のキーの材料にする。
	Keys []string
	// Blocks は Target（ユースケースの ID か規則の関数の ID）ごとのブロック。
	Blocks      map[string][]llm.Block
	Cost        float64
	Calls, Left int
	Failed      []string
}

func pkgOfDecl(g *graph.Graph, id string) string {
	n, _ := g.Node(id)
	if dd, ok := graph.Data[*graph.DeclData](n); ok {
		return dd.Package
	}
	pkg, _, _ := strings.Cut(id, "#")
	return pkg
}

// groupUseCases はユースケースを呼び出しの単位に分ける。
func groupUseCases(g *graph.Graph, ucs []designdoc.UseCase) [][]designdoc.UseCase {
	if len(ucs) <= UseCaseGroupLimit {
		out := make([][]designdoc.UseCase, len(ucs))
		for i, u := range ucs {
			out[i] = []designdoc.UseCase{u}
		}
		return out
	}
	byPkg := map[string][]designdoc.UseCase{}
	for _, u := range ucs {
		p := pkgOfDecl(g, u.Start)
		byPkg[p] = append(byPkg[p], u)
	}
	var out [][]designdoc.UseCase
	for _, p := range sortedUseCaseKeys(byPkg) {
		out = append(out, byPkg[p])
	}
	return out
}

func sortedUseCaseKeys(m map[string][]designdoc.UseCase) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// UseCaseCalls は DescribeUseCases が呼びうる回数を返す。
func UseCaseCalls(g *graph.Graph, ucs []designdoc.UseCase) int { return len(groupUseCases(g, ucs)) }

// UseCasePrompt はユースケースの組の流れの説明のプロンプトと、Target と根拠に使ってよい ID、キャッシュキーの部品を返す。
func UseCasePrompt(opts Options, glossary Glossary, group []designdoc.UseCase, depth int) (string, []string, []string, []string) {
	g := opts.Graph
	r := &Runner{opts: opts}
	var sb strings.Builder
	sb.WriteString(r.header("Explain the flow of processing of each use case below: what happens, step by step, from the entry point through the calls listed. "+
		"Some calls are marked as candidates: they go through an interface or a function value, and the static call graph cannot tell which of the candidate functions is actually called. "+
		"For a candidate call, never state which implementation is called; say that one of the candidates is called. "+
		"Write a few short blocks for each use case with `target` set to its id, and list in `evidence` the functions the block is about.", UseCaseSections))
	sb.WriteString(glossary.Text())
	keyParts := []string{"usecase", TemplateVersion, opts.Models.Page}
	keyParts = append(keyParts, opts.Common...)
	keyParts = append(keyParts, "depth="+strconv.Itoa(depth), glossary.Key())
	var targets, allowed []string
	for _, u := range group {
		targets = append(targets, u.ID)
		allowed = append(allowed, u.ID)
		keyParts = append(keyParts, u.ID)
		fmt.Fprintf(&sb, "\nUse case %q (id=%s), starting at %s\n", u.Title, u.ID, u.Start)
		sb.WriteString("Calls:\n")
		for _, e := range u.Calls {
			d, _ := graph.EdgeAttr[graph.CallsData](e)
			mark := ""
			if d.Candidate {
				mark = " (candidate: may not be the function actually called)"
			}
			fmt.Fprintf(&sb, "- %s -> %s%s\n", e.From, e.To, mark)
			keyParts = append(keyParts, e.From, e.To, strconv.FormatBool(d.Candidate))
		}
		for _, t := range u.Truncated {
			fmt.Fprintf(&sb, "- %s calls more functions that are omitted\n", t)
		}
		for _, f := range u.Funcs {
			n, ok := g.Node(f)
			dd, _ := graph.Data[*graph.DeclData](n)
			if !ok || dd == nil {
				continue
			}
			if !slices.Contains(allowed, f) {
				allowed = append(allowed, f)
			}
			keyParts = append(keyParts, f, graph.ContentHash(n))
			fmt.Fprintf(&sb, "Function id=%s\n", f)
			sb.WriteString(repoInput("function=\""+f+"\"", dd.Source))
		}
	}
	return sb.String(), targets, allowed, keyParts
}

// DescribeUseCases は、ユースケースごとに（多ければ起点のパッケージごとに）一回、処理の流れを説明させる。結果はキャッシュする。
// キャッシュキーは、共通の部品、深さの上限、用語集、図に描いた範囲の関数の内容ハッシュと辺から作る。
func DescribeUseCases(ctx context.Context, opts Options, glossary Glossary, ucs []designdoc.UseCase, depth int) DescribeResult {
	res := DescribeResult{Blocks: map[string][]llm.Block{}}
	for _, group := range groupUseCases(opts.Graph, ucs) {
		prompt, targets, allowed, keyParts := UseCasePrompt(opts, glossary, group, depth)
		describeCached(ctx, opts, &res, cache.Key(keyParts...), llm.Request{Stage: llm.StagePage, Model: opts.Models.Page, Prompt: prompt, Sections: UseCaseSections, Targets: targets, Allowed: allowed, Budget: opts.Budget},
			"use case "+group[0].Title, targets)
	}
	return res
}

// SelectRules は、規則の候補の関数のソースを渡し、ビジネスの規則か不変条件を実装しているものだけを説明させる。
// 説明のあるものが選ばれた規則になる。候補が多ければ関数のパッケージごとに分けて呼ぶ。候補の外の関数のブロックは捨てる。
// キャッシュキーは、共通の部品、用語集、候補の関数の内容ハッシュから作る。
func SelectRules(ctx context.Context, opts Options, glossary Glossary, candidates []string) DescribeResult {
	res := DescribeResult{Blocks: map[string][]llm.Block{}}
	if len(candidates) == 0 {
		return res
	}
	g := opts.Graph
	groups := [][]string{candidates}
	if len(candidates) > RuleGroupLimit {
		byPkg := map[string][]string{}
		var pkgs []string
		for _, id := range candidates {
			p := pkgOfDecl(g, id)
			if _, ok := byPkg[p]; !ok {
				pkgs = append(pkgs, p)
			}
			byPkg[p] = append(byPkg[p], id)
		}
		sort.Strings(pkgs)
		groups = nil
		for _, p := range pkgs {
			groups = append(groups, byPkg[p])
		}
	}
	r := &Runner{opts: opts}
	for _, group := range groups {
		var sb strings.Builder
		sb.WriteString(r.header("Among the candidate functions below, choose the ones that implement a business rule or an invariant of the domain (for example, a validation of an order or a condition for a state change), "+
			"and for each chosen function write one or two short blocks that state the rule, with `target` set to its id. Write nothing for a function that is only technical. Choosing none is a correct answer.", RuleSections))
		sb.WriteString(glossary.Text())
		keyParts := []string{"rules", TemplateVersion, opts.Models.Page}
		keyParts = append(keyParts, opts.Common...)
		keyParts = append(keyParts, glossary.Key())
		for _, id := range group {
			n, _ := g.Node(id)
			dd, _ := graph.Data[*graph.DeclData](n)
			keyParts = append(keyParts, id, graph.ContentHash(n))
			fmt.Fprintf(&sb, "\nCandidate id=%s\n", id)
			if dd != nil {
				sb.WriteString(repoInput("function=\""+id+"\"", dd.Source))
			}
		}
		describeCached(ctx, opts, &res, cache.Key(keyParts...), llm.Request{Stage: llm.StagePage, Model: opts.Models.Page, Prompt: sb.String(), Sections: RuleSections, Targets: group, Allowed: group, Budget: opts.Budget},
			"rules of "+pkgOfDecl(g, group[0]), group)
	}
	return res
}

// RuleCalls は SelectRules が呼びうる回数を返す。
func RuleCalls(g *graph.Graph, candidates []string) int {
	if len(candidates) == 0 {
		return 0
	}
	if len(candidates) <= RuleGroupLimit {
		return 1
	}
	pkgs := map[string]bool{}
	for _, id := range candidates {
		pkgs[pkgOfDecl(g, id)] = true
	}
	return len(pkgs)
}

// describeCached はキャッシュを見て、なければ呼び、Target が targets にあるブロックだけを res に入れる。
func describeCached(ctx context.Context, opts Options, res *DescribeResult, key string, req llm.Request, label string, targets []string) {
	res.Keys = append(res.Keys, key)
	keep := func(blocks []llm.Block) {
		for _, b := range blocks {
			if slices.Contains(targets, b.Target) {
				res.Blocks[b.Target] = append(res.Blocks[b.Target], b)
			}
		}
	}
	if e, ok, err := opts.Store.Get(key); err == nil && ok {
		keep(e.Blocks)
		return
	}
	if opts.Monitor.Stopped() {
		res.Left++
		return
	}
	resp, err := opts.Client.Complete(ctx, req)
	res.Calls++
	res.Cost += resp.Cost
	if err != nil {
		if opts.Monitor.Stopped() && (errors.Is(err, llm.ErrRateLimited) || errors.Is(err, llm.ErrCreditsRequired)) {
			res.Left++
			return
		}
		res.Failed = append(res.Failed, fmt.Sprintf("%s: %v", label, err))
		return
	}
	if err := opts.Store.Put(key, cache.Entry{Blocks: resp.Blocks, Cost: resp.Cost}); err != nil {
		res.Failed = append(res.Failed, fmt.Sprintf("%s: %v", label, err))
	}
	keep(resp.Blocks)
}
