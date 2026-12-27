package summarize

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/designdoc"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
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

// UseCaseInputBudget は流れの説明の一回の入力の上限（トークン）。出力の分を空けて、モデルの上限より小さくする。
const UseCaseInputBudget = 150000

// useCaseBudget は判定に使う上限。テストで小さくする。
var (
	useCaseBudget     = UseCaseInputBudget
	useCaseGroupLimit = UseCaseGroupLimit
)

// groupUseCases はユースケースを呼び出しの単位に分ける。ユースケースが UseCaseGroupLimit 以下なら一つずつ、
// 超えたら起点のパッケージごとにまとめる。まとめた入力が上限を超えるときは、パッケージの中を上限に収まる組に分ける。
func groupUseCases(opts Options, glossary Glossary, ucs []designdoc.UseCase, concepts map[string]designdoc.UseCaseConcepts, depth int) [][]designdoc.UseCase {
	if len(ucs) <= useCaseGroupLimit {
		out := make([][]designdoc.UseCase, len(ucs))
		for i, u := range ucs {
			out[i] = []designdoc.UseCase{u}
		}
		return out
	}
	byPkg := map[string][]designdoc.UseCase{}
	for _, u := range ucs {
		p := pkgOfDecl(opts.Graph, u.Start)
		byPkg[p] = append(byPkg[p], u)
	}
	var out [][]designdoc.UseCase
	for _, p := range sortedUseCaseKeys(byPkg) {
		var cur []designdoc.UseCase
		for _, u := range byPkg[p] {
			next := append(slices.Clip(cur), u)
			if len(cur) > 0 {
				// ソースを省く前の大きさで判定する。省いた後の大きさでは、別の組に回せるユースケースのソースまで省いてしまう
				if prompt, _, _, _ := useCasePrompt(opts, glossary, next, concepts, depth, 0); estimateTokens(prompt) > useCaseBudget {
					out = append(out, cur)
					next = []designdoc.UseCase{u}
				}
			}
			cur = next
		}
		if len(cur) > 0 {
			out = append(out, cur)
		}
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
func UseCaseCalls(opts Options, glossary Glossary, ucs []designdoc.UseCase, concepts map[string]designdoc.UseCaseConcepts, depth int) int {
	return len(groupUseCases(opts, glossary, ucs, concepts, depth))
}

// UseCasePrompt はユースケースの組の流れの説明のプロンプトと、Target と根拠に使ってよい ID、キャッシュキーの部品を返す。
func UseCasePrompt(opts Options, glossary Glossary, group []designdoc.UseCase, concepts map[string]designdoc.UseCaseConcepts, depth int) (string, []string, []string, []string) {
	return useCasePrompt(opts, glossary, group, concepts, depth, useCaseBudget)
}

// useCasePrompt は budget（トークン）に収まらない関数のソースを省いてプロンプトを作る。budget が 0 なら省かない。
func useCasePrompt(opts Options, glossary Glossary, group []designdoc.UseCase, concepts map[string]designdoc.UseCaseConcepts, depth, budget int) (string, []string, []string, []string) {
	g := opts.Graph
	r := &Runner{opts: opts}
	var sb strings.Builder
	sb.WriteString(r.header("Explain the flow of processing of each use case below: what happens, step by step, from the entry point through the calls listed. "+
		"Some calls are marked as candidates: they go through an interface or a function value, and the static call graph cannot tell which of the candidate functions is actually called. "+
		"For a candidate call, never state which implementation is called; say that one of the candidates is called. "+
		"Write a few short blocks for each use case with `target` set to its id, and list in `evidence` the functions the block is about. "+
		"Put the blocks in the order in which the processing happens. The calls are not listed in that order: read the order from the sources, and do not state an order that the sources given do not show. "+
		"Some use cases also list the domain types involved and the functions that may implement a business rule. "+
		"Where a step creates, checks, changes, reads, or stores one of those types, or applies one of those rules, say in the block what happens to the concept or what the rule requires, and add the id of the type or function to `evidence`. "+
		"Do not add the id of a type that the block does not explain, and leave out the types and functions that play no part worth explaining.", UseCaseSections))
	sb.WriteString(glossary.Text())
	keyParts := []string{KindUseCase, templateVersion(KindUseCase), opts.Models.Page}
	keyParts = append(keyParts, opts.Common...)
	keyParts = append(keyParts, "depth="+strconv.Itoa(depth), glossary.Key())
	var targets, allowed []string
	for _, u := range group {
		targets = append(targets, u.ID)
		allowed = append(allowed, u.ID)
		keyParts = append(keyParts, u.ID)
		fmt.Fprintf(&sb, "\nUse case %q (id=%s), starting at %s\n", u.Title, u.ID, u.Start)
		c := concepts[u.ID]
		if len(c.Types) > 0 {
			sb.WriteString("Domain types involved:\n")
			for _, t := range c.Types {
				n, _ := g.Node(t.ID)
				dd, _ := graph.Data[*graph.DeclData](n)
				synopsis := ""
				if dd != nil {
					synopsis = dd.Synopsis
				}
				fmt.Fprintf(&sb, "- type id=%s synopsis=%q%s\n", t.ID, synopsis, candidateNote(t))
				keyParts = append(keyParts, "type", t.ID, synopsis, strconv.FormatBool(t.ViaCandidate))
				if !slices.Contains(allowed, t.ID) {
					allowed = append(allowed, t.ID)
				}
			}
		}
		if len(c.Rules) > 0 {
			sb.WriteString("Functions that may implement a business rule:\n")
			for _, t := range c.Rules {
				fmt.Fprintf(&sb, "- %s%s\n", t.ID, candidateNote(t))
				keyParts = append(keyParts, "rule", t.ID, strconv.FormatBool(t.ViaCandidate))
			}
		}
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
			src := repoInput("function=\""+f+"\"", dd.Source)
			// 一つのユースケースでも上限を超えるときは、収まらない関数のソースを省き、ID だけを示す
			if budget > 0 && (sb.Len()+len(src)+2)/3 > budget {
				fmt.Fprintf(&sb, "Function id=%s (source omitted to fit the input limit)\n", f)
				continue
			}
			fmt.Fprintf(&sb, "Function id=%s\n", f)
			sb.WriteString(src)
		}
	}
	return sb.String(), targets, allowed, keyParts
}

// candidateNote は、候補の呼び出しの先にだけある型と規則に付ける注記。
func candidateNote(c designdoc.ConceptRef) string {
	if c.ViaCandidate {
		return " (only beyond a candidate call)"
	}
	return ""
}

// DescribeUseCases は、ユースケースごとに（多ければ起点のパッケージごとに）一回、処理の流れを説明させる。結果はキャッシュする。
// キャッシュキーは、共通の部品、深さの上限、用語集、図に描いた範囲の関数の内容ハッシュと辺、触れさせる型と規則の候補（concepts、ユースケースの ID ごと）から作る。
func DescribeUseCases(ctx context.Context, opts Options, glossary Glossary, ucs []designdoc.UseCase, concepts map[string]designdoc.UseCaseConcepts, depth int) DescribeResult {
	res := DescribeResult{Blocks: map[string][]llm.Block{}}
	for _, group := range groupUseCases(opts, glossary, ucs, concepts, depth) {
		prompt, targets, allowed, keyParts := UseCasePrompt(opts, glossary, group, concepts, depth)
		describeCached(ctx, opts, &res, cache.Key(keyParts...), llm.Request{Stage: llm.StagePage, Model: opts.Models.Page, Prompt: prompt, Sections: UseCaseSections, Targets: targets, Allowed: allowed, Budget: opts.Budget},
			useCaseLabel(opts.Graph, group), targets)
	}
	return res
}

// useCaseLabel は失敗のログに出す呼び出しの名前。まとめた組は起点のパッケージと数で示す。
func useCaseLabel(g *graph.Graph, group []designdoc.UseCase) string {
	if len(group) == 1 {
		return "use case " + group[0].Title
	}
	return fmt.Sprintf("%d use cases of %s", len(group), pkgOfDecl(g, group[0].Start))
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
		keyParts := []string{KindRules, templateVersion(KindRules), opts.Models.Page}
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
	res.Calls += 1 + resp.Retries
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
