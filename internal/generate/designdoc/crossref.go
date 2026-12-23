package designdoc

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"sort"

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
	via := map[string]bool{}
	for _, f := range u.Funcs {
		for _, id := range signatureTypes(g, f, domainTypes) {
			old, seen := via[id]
			via[id] = !direct[f] && (!seen || old)
		}
	}
	return conceptRefs(via)
}

// useCaseRules は、rules のうちユースケースが通る規則を ID の順に返す。
// 規則の側の「この規則を通るユースケース」と食い違わないよう、ReachingUseCases と同じく深さの上限を使わない。
func useCaseRules(g *graph.Graph, u UseCase, rules []string) []ConceptRef {
	if len(rules) == 0 {
		return nil
	}
	via := map[string]bool{}
	for _, r := range rules {
		for _, reach := range ReachingUseCases(g, []UseCase{u}, r) {
			via[r] = reach.ViaCandidate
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
// 別のパッケージの型は、ファイルが import するパッケージの名前で見分ける。import に別名を付けた型は見つけられない。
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

// importedPackages は、ファイルが import するリポジトリ内のパッケージの ID を、パッケージの名前から引く表を返す。
// 同じ名前のパッケージを二つ import するファイルでは、どちらを指すか決められないので空にする。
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
		if pd == nil {
			continue
		}
		if _, dup := out[pd.Name]; dup {
			out[pd.Name] = ""
			continue
		}
		out[pd.Name] = p.ID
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
// 同じアンカーになる見出しには、GitHub と同じく二つめから -1、-2 を付ける。
func sectionAnchors(before, ids []string, title func(id string) string) map[string]string {
	count := map[string]int{}
	next := func(heading string) string {
		a := Anchor(heading)
		n := count[a]
		count[a]++
		if n > 0 {
			return fmt.Sprintf("%s-%d", a, n)
		}
		return a
	}
	for _, h := range before {
		next(h)
	}
	sorted := slices.Clone(ids)
	sort.Strings(sorted)
	out := map[string]string{}
	for _, id := range sorted {
		out[id] = next(title(id))
	}
	return out
}

// conceptItems は、参照を、確かに届くものと、候補の呼び出しの先だけにあるものの二つの項目に分けて足す。
// text は、並べたリンクと、候補の側の項目かから、項目の文を作る。並べるものがなければ、その項目は書かない。limit が 0 でなければ、項目ごとに limit 件まで並べて残りの数を書く。
func (p *Page) conceptItems(lang i18n.Lang, target string, refs []ConceptRef, limit int, link func(id string) string, text func(links string, via bool) string) {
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
			links = append(links, link(r.ID))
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
