package designdoc

import (
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// BusinessLogicPath は設計書「ビジネスロジック」のページのパス。
const BusinessLogicPath = "design/business-logic.md"

var (
	branchRe   = regexp.MustCompile(`\b(if|switch)\b`)
	errorRetRe = regexp.MustCompile(`errors\.New|fmt\.Errorf|return [^\n]*[Ee]rr`)
)

// RuleCandidates は、ビジネスロジックの候補の関数を ID の順に返す。
// 候補は、ドメインの型のメソッドと、ドメインの型を引数に取る関数のうち、条件分岐（if、switch）か、エラーを返す検証を持つもの。
// テストと生成コードの関数は外す。
func RuleCandidates(g *graph.Graph, domainTypes []string) []string {
	if len(domainTypes) == 0 {
		return nil
	}
	isDomain := map[string]bool{}
	var names []*regexp.Regexp
	for _, id := range domainTypes {
		isDomain[id] = true
		if n, ok := g.Node(id); ok {
			names = append(names, regexp.MustCompile(`\b`+regexp.QuoteMeta(n.Name)+`\b`))
		}
	}
	var out []string
	for _, k := range []graph.NodeKind{graph.KindMethod, graph.KindFunction} {
		for _, n := range g.NodesOfKind(k) {
			dd, ok := graph.Data[*graph.DeclData](n)
			if !ok || testOrGenerated(g, n.Location.File) {
				continue
			}
			related := k == graph.KindMethod && isDomain[graph.DeclID(dd.Package, dd.Receiver)]
			if !related {
				params := paramsOf(dd.Signature)
				for _, re := range names {
					if re.MatchString(params) {
						related = true
						break
					}
				}
			}
			if !related {
				continue
			}
			body := dd.Source
			if i := strings.Index(body, "{"); i >= 0 {
				body = body[i:]
			}
			validates := strings.Contains(resultsOf(dd.Signature), "error") && errorRetRe.MatchString(body)
			if branchRe.MatchString(body) || validates {
				out = append(out, n.ID)
			}
		}
	}
	sort.Strings(out)
	return out
}

// paramsOf は関数の宣言の文字列から引数の部分を返す。メソッドの受け手は含めない。
func paramsOf(sig string) string {
	s := strings.TrimPrefix(sig, "func ")
	if strings.HasPrefix(s, "(") { // 受け手を飛ばす
		if i := strings.Index(s, ")"); i >= 0 {
			s = s[i+1:]
		}
	}
	start := strings.Index(s, "(")
	if start < 0 {
		return ""
	}
	depth := 0
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[start+1 : i]
			}
		}
	}
	return s[start+1:]
}

// resultsOf は関数の宣言の文字列から戻り値の部分を返す。
func resultsOf(sig string) string {
	p := paramsOf(sig)
	i := strings.Index(sig, p+")")
	if i < 0 {
		return ""
	}
	return sig[i+len(p)+1:]
}

// RuleReach は規則に到達するユースケース。ViaCandidate は、候補の呼び出しを経由しないと届かないことを示す。
type RuleReach struct {
	UseCase      UseCase
	ViaCandidate bool
}

// ReachingUseCases は、関数 id に呼び出しグラフで届くユースケースを返す。深さの上限は使わない。
// 起点がインターフェースのメソッドなら、実装の候補のどれかから届けばよく、候補を経由するとみなす。
func ReachingUseCases(g *graph.Graph, ucs []UseCase, id string) []RuleReach {
	var out []RuleReach
	for _, u := range ucs {
		if len(u.Dispatch.Candidates) > 0 {
			if slices.ContainsFunc(u.Dispatch.Candidates, func(c string) bool { _, ok := reachable(g, c, true)[id]; return ok }) {
				out = append(out, RuleReach{UseCase: u, ViaCandidate: true})
			}
			continue
		}
		if via, ok := reachable(g, u.Start, true)[id]; ok {
			out = append(out, RuleReach{UseCase: u, ViaCandidate: via})
		}
	}
	return out
}

// BusinessLogicInput はビジネスロジックのページの入力。
type BusinessLogicInput struct {
	Graph *graph.Graph
	Links Links
	Depth int
	// DomainTypes はドメインの型。空ならページを作らない。
	DomainTypes []string
	// Rules は LLM が規則として選んだ候補の関数の ID ごとの説明。nil なら（--no-llm）ページを作らない。
	Rules    map[string][]llm.Block
	LLMBlock func(from string, b llm.Block) block.Block
}

// BusinessLogic はビジネスロジックのページを組み立てる。ドメインの型がないか、規則が一つも選ばれなければ nil を返す。
func BusinessLogic(in BusinessLogicInput) *Page {
	g := in.Graph
	if len(in.DomainTypes) == 0 || len(in.Rules) == 0 {
		return nil
	}
	cands := map[string]bool{}
	for _, id := range RuleCandidates(g, in.DomainTypes) {
		cands[id] = true
	}
	var rules []string
	for id := range in.Rules {
		if cands[id] {
			rules = append(rules, id)
		}
	}
	if len(rules) == 0 {
		return nil
	}
	sort.Strings(rules)
	lang := in.Links.Lang()
	ucs := UseCases(g, in.Depth, lang)
	p := &Page{Path: BusinessLogicPath}
	p.heading(1, lang.T("ビジネスロジック"))
	p.para(lang.T("ユースケースの途中で適用される規則。ドメインの型のメソッドと、ドメインの型を引数に取る関数のうち、分岐か検証を持つものから LLM が選んだ。"), rules...)
	for _, id := range rules {
		n, _ := g.Node(id)
		p.heading(2, funcLabel(g, id))
		if in.LLMBlock != nil {
			for _, b := range in.Rules[id] {
				p.Blocks = append(p.Blocks, in.LLMBlock(p.Path, b))
			}
		}
		p.para(lang.F("根拠の関数 %s", mdLink(code(n.Name), in.Links.Source(p.Path, n.Location.File, n.Location.StartLine))), id)
		reach := ReachingUseCases(g, ucs, id)
		if len(reach) == 0 {
			continue
		}
		p.heading(3, lang.T("この規則を通るユースケース"))
		for _, r := range reach {
			text := mdLink(r.UseCase.Title, in.Links.Page(p.Path, UseCasesPath)+"#"+Anchor(r.UseCase.Title))
			if r.ViaCandidate {
				text = lang.F("%s（インターフェースや関数の値を通した候補の呼び出しを経由する）", text)
			}
			p.item(text, id, r.UseCase.ID)
		}
	}
	return p
}
