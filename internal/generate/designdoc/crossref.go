package designdoc

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// typeUseCaseLimit は、ドメインの型の節に並べるユースケースの数の上限。多くの入口が使う型で、一覧が節を埋めないようにする。
const typeUseCaseLimit = 10

// ConceptRef は、ユースケースに登場するドメインの型か、ユースケースが通る規則。
// ViaCandidate は、候補の呼び出しを経由しないと届かないことを示す。
type ConceptRef struct {
	ID           string
	ViaCandidate bool
}

// UseCaseTypes は、ユースケースに登場するドメインの型を ID の順に返す。
// 登場するとは、図の深さの上限までに辿った関数に、その型のメソッドか、その型を引数か戻り値に持つ関数があることをいう。
// 上限を使うのは、最後まで辿ると、共通の型がほとんどのユースケースに並ぶためである。
func UseCaseTypes(g *graph.Graph, u UseCase, domainTypes []string) []ConceptRef {
	direct := directFuncs(u)
	// 関数の値を通した候補は、呼ばれる無名関数を囲む関数に寄せた辺のことが多い（trace を参照）。
	// 囲む関数のシグネチャは処理に関わらないので、そうした辺だけで届く関数は数えない
	called := map[string]bool{u.Start: true}
	for _, e := range u.Calls {
		if n, _ := g.Node(e.To); !isCandidate(e) || n.Kind != graph.KindFunction {
			called[e.To] = true
		}
	}
	via := map[string]bool{}
	for _, f := range u.Funcs {
		if !called[f] {
			continue
		}
		for _, id := range signatureTypes(g, f, domainTypes) {
			old, seen := via[id]
			via[id] = !direct[f] && (!seen || old)
		}
	}
	return conceptRefs(via)
}

// directFuncs は、辿った範囲の関数のうち、候補の呼び出しを経由せずに起点から届くものを返す。
func directFuncs(u UseCase) map[string]bool {
	direct := map[string]bool{u.Start: true}
	next := map[string][]string{}
	for _, e := range u.Calls {
		if !isCandidate(e) {
			next[e.From] = append(next[e.From], e.To)
		}
	}
	for queue := []string{u.Start}; len(queue) > 0; queue = queue[1:] {
		for _, to := range next[queue[0]] {
			if !direct[to] {
				direct[to] = true
				queue = append(queue, to)
			}
		}
	}
	return direct
}

// UseCaseConcepts は、ユースケースの流れの説明で触れさせる、ドメインの型と規則の候補。
type UseCaseConcepts struct {
	Types []ConceptRef
	// Rules は、規則の候補のうち、図の深さの上限までに辿った関数。その先の関数はソースを渡さず、いつ通るかを説明できないので含めない。
	Rules []ConceptRef
}

// ConceptsOf は、ユースケースの ID ごとに、登場するドメインの型と、通る規則の候補を返す。
func ConceptsOf(g *graph.Graph, ucs []UseCase, domainTypes, ruleCandidates []string) map[string]UseCaseConcepts {
	isRule := map[string]bool{}
	for _, id := range ruleCandidates {
		isRule[id] = true
	}
	out := map[string]UseCaseConcepts{}
	for _, u := range ucs {
		direct := directFuncs(u)
		via := map[string]bool{}
		for _, f := range u.Funcs {
			if isRule[f] {
				via[f] = !direct[f]
			}
		}
		out[u.ID] = UseCaseConcepts{Types: UseCaseTypes(g, u, domainTypes), Rules: conceptRefs(via)}
	}
	return out
}

// flowText は、流れの説明の一つのブロックの文に、根拠に挙がった型と規則の節へのリンクを添える。
// 説明は処理の順に並ぶので、リンクの現れる順が、型と規則が処理に関わる順になる。
// リンクにするのは types と rules（ユースケースの節に並べるもの）だけにする。
// まとめて説明させた別のユースケースの型や、規則に選ばれなかった関数は、根拠に挙がってもリンクにしない。
// 候補の呼び出しを経由しないと届かないものには、確かに届くものと読み違えないよう「候補」と添える。
func flowText(lang i18n.Lang, b llm.Block, types, rules []conceptLink) string {
	cited := func(refs []conceptLink) string {
		var links []string
		for _, r := range refs {
			if !slices.Contains(b.Evidence, r.ID) {
				continue
			}
			link := r.Link
			if r.ViaCandidate {
				link = lang.F("%s（候補）", link)
			}
			links = append(links, link)
		}
		return lang.Join(links)
	}
	text := strings.TrimSpace(b.Text)
	switch t, r := cited(types), cited(rules); {
	case t != "" && r != "":
		return lang.F("%s（ドメインの型：%s。規則：%s）", text, t, r)
	case t != "":
		return lang.F("%s（ドメインの型：%s）", text, t)
	case r != "":
		return lang.F("%s（規則：%s）", text, r)
	}
	return b.Text
}

// useCaseRules は、rules のうちユースケースが通る規則を ID の順に返す。
// 規則の側の「この規則を通るユースケース」と食い違わないよう、ReachingUseCases と同じく深さの上限を使わない。
// 規則の数だけグラフを辿り直さないよう、届く関数を一度に求める。
func useCaseRules(g *graph.Graph, u UseCase, rules []string) []ConceptRef {
	if len(rules) == 0 {
		return nil
	}
	reach := reachable(g, u.Start, true)
	// 起点から図に描いた辺が、グラフの呼び出しの辺にないこともある。その先も辿る
	for _, e := range u.Calls {
		if _, ok := reach[e.To]; ok || e.From != u.Start {
			continue
		}
		for id, v := range reachable(g, e.To, true) {
			old, seen := reach[id]
			v = v || isCandidate(e)
			reach[id] = v && (!seen || old)
		}
	}
	via := map[string]bool{}
	for _, r := range rules {
		if v, ok := reach[r]; ok {
			via[r] = v
		}
	}
	return conceptRefs(via)
}

func conceptRefs(via map[string]bool) []ConceptRef {
	var out []ConceptRef
	for id, v := range via {
		out = append(out, ConceptRef{ID: id, ViaCandidate: v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// signatureTypes は、domainTypes のうち、関数 id の受け手、引数、戻り値に現れるものを返す。
// 別のパッケージの型は、ファイルが import するパッケージの名前で見分ける。import に別名を付けたパッケージの型は見つけられない。
func signatureTypes(g *graph.Graph, id string, domainTypes []string) []string {
	n, ok := g.Node(id)
	dd, _ := graph.Data[*graph.DeclData](n)
	if !ok || dd == nil || (n.Kind != graph.KindFunction && n.Kind != graph.KindMethod) {
		return nil
	}
	found := map[string]bool{}
	if dd.Receiver != "" {
		found[graph.DeclID(dd.Package, dd.Receiver)] = true
	}
	f, err := parser.ParseFile(token.NewFileSet(), "", "package p\n"+dd.Signature, parser.SkipObjectResolution)
	if err == nil && len(f.Decls) == 1 {
		if fn, ok := f.Decls[0].(*ast.FuncDecl); ok {
			imported := importedPackages(g, n.Location.File)
			params := typeParams(fn)
			var visit func(ast.Node) bool
			visit = func(x ast.Node) bool {
				switch x := x.(type) {
				case *ast.Field: // 引数やフィールドの名前は型ではない
					ast.Inspect(x.Type, visit)
					return false
				case *ast.SelectorExpr:
					if q, ok := x.X.(*ast.Ident); ok && imported[q.Name] != "" {
						found[graph.DeclID(imported[q.Name], x.Sel.Name)] = true
					}
					return false
				case *ast.Ident:
					if params[x.Name] {
						return false
					}
					found[graph.DeclID(dd.Package, x.Name)] = true
				}
				return true
			}
			ast.Inspect(fn.Type.Params, visit)
			if fn.Type.Results != nil {
				ast.Inspect(fn.Type.Results, visit)
			}
		}
	}
	var out []string
	for _, t := range domainTypes {
		if found[t] {
			out = append(out, t)
		}
	}
	return out
}

// typeParams は、関数の型引数と、受け手に書かれた型引数の名前を返す。
func typeParams(fn *ast.FuncDecl) map[string]bool {
	out := map[string]bool{}
	if fn.Type.TypeParams != nil {
		for _, f := range fn.Type.TypeParams.List {
			for _, n := range f.Names {
				out[n.Name] = true
			}
		}
	}
	if fn.Recv == nil {
		return out
	}
	ast.Inspect(fn.Recv, func(x ast.Node) bool {
		var args []ast.Expr
		switch x := x.(type) {
		case *ast.IndexExpr:
			args = []ast.Expr{x.Index}
		case *ast.IndexListExpr:
			args = x.Indices
		}
		for _, a := range args {
			if id, ok := a.(*ast.Ident); ok {
				out[id.Name] = true
			}
		}
		return true
	})
	return out
}

// versionElem は、インポートパスの末尾にあって、パッケージの名前にならない版の要素。
var versionElem = regexp.MustCompile(`/v[0-9]+$|\.v[0-9]+$`)

// importedPackages は、ファイルが import するリポジトリ内のパッケージの ID を、パッケージの名前から引く表を返す。
// 同じ名前のパッケージを二つ import するファイルでは、片方に別名が付いていて、どちらを指すか決められないので空にする。
// リポジトリの外のパッケージの名前はグラフにないので、インポートパスの末尾の要素とみなす。
func importedPackages(g *graph.Graph, file string) map[string]string {
	n, _ := g.Node(graph.FileID(file))
	fd, _ := graph.Data[*graph.FileData](n)
	if fd == nil {
		return nil
	}
	out := map[string]string{}
	for _, imp := range fd.Imports {
		p, _ := g.Node(imp)
		pd, _ := graph.Data[*graph.PackageData](p)
		name, id := path.Base(versionElem.ReplaceAllString(imp, "")), ""
		if pd != nil {
			name, id = pd.Name, p.ID
		}
		if _, dup := out[name]; dup {
			id = ""
		}
		out[name] = id
	}
	return out
}

// selectedRules は、LLM が選んだ規則のうち、候補にある関数を ID の順に返す。ビジネスロジックのページに載るものと一致する。
func selectedRules(g *graph.Graph, domainTypes []string, rules map[string][]llm.Block) []string {
	if len(rules) == 0 {
		return nil
	}
	var out []string
	for _, id := range RuleCandidates(g, domainTypes) {
		if _, ok := rules[id]; ok {
			out = append(out, id)
		}
	}
	return out
}

// typeAnchors は、ドメインモデルのページの型の節のアンカーを、型の ID から引く表を返す。
func typeAnchors(g *graph.Graph, lang i18n.Lang, types []string) map[string]string {
	return sectionAnchors([]string{lang.T("ドメインモデル"), lang.T("クラス図"), lang.Plural("型")}, types,
		func(id string) string { return mustNode(g, id).Name })
}

// ruleAnchors は、ビジネスロジックのページの規則の節のアンカーを、規則の関数の ID から引く表を返す。
func ruleAnchors(g *graph.Graph, lang i18n.Lang, rules []string) map[string]string {
	return sectionAnchors([]string{lang.T("ビジネスロジック")}, rules, func(id string) string { return funcLabel(g, id) })
}

// sectionAnchors は、before の見出しの後に ids の節が ID の順に並ぶページのアンカーを返す。
func sectionAnchors(before, ids []string, title func(id string) string) map[string]string {
	sorted := slices.Clone(ids)
	sort.Strings(sorted)
	headings := slices.Clone(before)
	for _, id := range sorted {
		headings = append(headings, title(id))
	}
	anchors := headingAnchors(headings)[len(before):]
	out := map[string]string{}
	for i, id := range sorted {
		out[id] = anchors[i]
	}
	return out
}

// headingAnchors は、ページに順に並ぶ見出しのアンカーを返す。同じアンカーになる見出しには、GitHub と同じく二つめから -1、-2 を付ける。
func headingAnchors(headings []string) []string {
	count := map[string]int{}
	out := make([]string, len(headings))
	for i, h := range headings {
		a := Anchor(h)
		out[i] = a
		if n := count[a]; n > 0 {
			out[i] = fmt.Sprintf("%s-%d", a, n)
		}
		count[a]++
	}
	return out
}

// conceptLink は、一覧に並べるリンク。ID は根拠にするノード。
type conceptLink struct {
	ID, Link     string
	ViaCandidate bool
}

func linksOf(refs []ConceptRef, link func(id string) string) []conceptLink {
	var out []conceptLink
	for _, r := range refs {
		out = append(out, conceptLink{ID: r.ID, Link: link(r.ID), ViaCandidate: r.ViaCandidate})
	}
	return out
}

// conceptItems は、リンクを、確かに届くものと、候補の呼び出しの先だけにあるものの二つの項目に分けて足す。
// text は、並べたリンクと、候補の側の項目かから、項目の文を作る。並べるものがなければ、その項目は書かない。
// limit が 0 でなければ、項目ごとに limit 件まで並べて残りの数を書く。
func (p *Page) conceptItems(lang i18n.Lang, target string, refs []conceptLink, limit int, text func(links string, via bool) string) {
	for _, via := range []bool{false, true} {
		var links []string
		ev := []string{target}
		rest := 0
		for _, r := range refs {
			if r.ViaCandidate != via {
				continue
			}
			if limit > 0 && len(links) == limit {
				rest++
				continue
			}
			links = append(links, r.Link)
			ev = append(ev, r.ID)
		}
		if len(links) == 0 {
			continue
		}
		joined := lang.Join(links)
		if rest > 0 {
			joined = lang.F("%s ほか %d 件", joined, rest)
		}
		p.item(text(joined, via), ev...)
	}
}
