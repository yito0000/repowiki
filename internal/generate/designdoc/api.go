package designdoc

import (
	"regexp"
	"sort"
	"strings"

	"golang.org/x/mod/module"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// APIPath は設計書「API 仕様」のページのパス。
const APIPath = "design/api.md"

// APIInput は API 仕様のページの入力。
type APIInput struct {
	Graph *graph.Graph
	Links Links
	// Descriptions は、API 定義と結ばれていないエンドポイントのノード ID ごとの入出力の説明。nil なら（--no-llm）入出力の列を空にする。
	Descriptions map[string][]llm.Block
}

var rfcRe = regexp.MustCompile(`\bRFC ?(\d{3,5})\b`)

// API は HTTP のエンドポイントと gRPC のサービスの一覧を組み立てる。どちらもなければ nil を返す。
// 公開されないと判定した import による登録は載せず、パッケージのページの注意点に任せる。
func API(in APIInput) *Page {
	g := in.Graph
	endpoints := apiEndpoints(g)
	services := g.NodesOfKind(graph.KindService)
	if len(endpoints) == 0 && len(services) == 0 {
		return nil
	}
	p := &Page{Path: APIPath}
	lang := in.Links.Lang()
	p.heading(1, lang.T("API 仕様"))
	var all []string
	for _, ns := range [][]graph.Node{endpoints, services} {
		for _, n := range ns {
			all = append(all, n.ID)
		}
	}
	p.para(lang.T("コードから検出したエンドポイントと gRPC のサービスの一覧。入出力は、リポジトリ内の API 定義（OpenAPI 定義と .proto）と結ばれたものは定義から、結ばれていないものはハンドラのコードを読んだ LLM の判断として書く。"), all...)

	if len(endpoints) > 0 {
		sort.SliceStable(endpoints, func(i, j int) bool {
			a, _ := graph.Data[*graph.EndpointData](endpoints[i])
			b, _ := graph.Data[*graph.EndpointData](endpoints[j])
			if a.Path != b.Path {
				return a.Path < b.Path
			}
			return a.Method < b.Method
		})
		p.heading(2, "HTTP")
		p.header(lang.T("メソッド"), lang.T("パス"), lang.T("登録"), lang.T("ハンドラ"), lang.T("入出力"), lang.T("備考"))
		for _, n := range endpoints {
			p.endpointRow(in, n)
		}
	}

	if len(services) > 0 {
		p.heading(2, "gRPC")
		p.header(lang.T("サービス"), lang.T("メソッド"), lang.T("リクエスト"), lang.T("レスポンス"), lang.T("定義"))
		for _, s := range services {
			sd, _ := graph.Data[*graph.ServiceData](s)
			methods := g.Incoming(s.ID, graph.EdgeSpecifies)
			if len(methods) == 0 {
				def := lang.T("リポジトリに .proto の定義が見つからない")
				if rn, ok := g.Node(sd.Register); ok {
					def = lang.F("登録 %s。リポジトリに .proto の定義が見つからない", mdLink(code(rn.Name), in.Links.Source(p.Path, rn.Location.File, rn.Location.StartLine)))
				}
				p.row([]string{code(sd.Name), "", "", "", def}, s.ID, sd.Register)
				continue
			}
			for _, e := range methods {
				m, _ := g.Node(e.From)
				md, _ := graph.Data[*graph.RPCMethodData](m)
				if md == nil {
					continue
				}
				p.row([]string{code(sd.Name), code(md.Method), streamed(md.Request, md.StreamsRequest), streamed(md.Response, md.StreamsResponse),
					mdLink(md.File, in.Links.Source(p.Path, md.File, m.Location.StartLine))}, s.ID, m.ID)
			}
		}
	}

	// 定義にだけあるもの：コードの入口と結ばれていない OpenAPI のオペレーションと .proto のメソッド
	var orphans []graph.Node
	for _, k := range []graph.NodeKind{graph.KindAPIOperation, graph.KindRPCMethod} {
		for _, n := range g.NodesOfKind(k) {
			if len(g.Outgoing(n.ID, graph.EdgeSpecifies)) == 0 {
				orphans = append(orphans, n)
			}
		}
	}
	if len(orphans) > 0 {
		p.heading(2, lang.T("API 定義にだけあるもの"))
		for _, n := range orphans {
			p.item(lang.F("%s（%s）はコードの入口と結び付かなかった。", code(n.Name), mdLink(n.Location.File, in.Links.Source(p.Path, n.Location.File, n.Location.StartLine))), n.ID)
		}
	}
	return p
}

func streamed(name string, stream bool) string {
	if stream {
		return "stream " + code(name)
	}
	return code(name)
}

func (p *Page) endpointRow(in APIInput, n graph.Node) {
	g := in.Graph
	lang := in.Links.Lang()
	d, _ := graph.Data[*graph.EndpointData](n)
	ev := []string{n.ID}
	reg := ""
	if d.ViaImport {
		reg = lang.F("import による登録（%s）", code(d.Source))
	} else if rn, ok := g.Node(d.Registrar); ok {
		reg = mdLink(code(rn.Name), in.Links.Source(p.Path, rn.Location.File, rn.Location.StartLine))
		ev = append(ev, rn.ID)
	}

	var handlers []string
	external := false
	var unresolved []string
	for _, e := range g.Outgoing(n.ID, graph.EdgeHandles) {
		h, ok := g.Node(e.To)
		if hd, isIface := graph.EdgeAttr[graph.HandlesData](e); !ok && isIface {
			name := code(shortDecl(g, e.To))
			if decl, ok := g.Node(hd.Interface); ok {
				name = mdLink(name, in.Links.Source(p.Path, decl.Location.File, decl.Location.StartLine))
				ev = append(ev, decl.ID)
			}
			handlers = append(handlers, lang.F("%s（インターフェース）", name))
			var cands []string
			for _, c := range hd.Candidates {
				label := code(shortDecl(g, c))
				if cn, ok := g.Node(c); ok {
					label = mdLink(label, in.Links.Source(p.Path, cn.Location.File, cn.Location.StartLine))
					ev = append(ev, c)
				}
				cands = append(cands, label)
			}
			if len(cands) > 0 {
				unresolved = append(unresolved, lang.F("ハンドラの実装を一つに決められなかった（候補：%s）", lang.Join(cands)))
			} else {
				unresolved = append(unresolved, lang.T("ハンドラの実装を一つに決められなかった"))
			}
			continue
		}
		if !ok {
			// 構造グラフにない外部の宣言は名前だけを書く
			external = true
			handlers = append(handlers, lang.F("外部の %s", code(shortDecl(g, e.To))))
			continue
		}
		if xd, ok := graph.Data[*graph.ExternalData](h); ok {
			external = true
			decl := mdLink(code(shortDecl(g, h.ID)), xd.PkgGoDevURL())
			if m := rfcRe.FindStringSubmatch(xd.Doc); m != nil {
				handlers = append(handlers, lang.F("外部の %s（%s）", decl, mdLink("RFC "+m[1], "https://www.rfc-editor.org/rfc/rfc"+m[1])))
			} else {
				handlers = append(handlers, lang.F("外部の %s", decl))
			}
			ev = append(ev, h.ID)
			continue
		}
		handlers = append(handlers, mdLink(code(h.Name), in.Links.Source(p.Path, h.Location.File, h.Location.StartLine)))
		ev = append(ev, h.ID)
	}

	var io []string
	for _, e := range g.Incoming(n.ID, graph.EdgeSpecifies) {
		op, _ := g.Node(e.From)
		od, _ := graph.Data[*graph.APIOperationData](op)
		if od == nil {
			continue
		}
		ev = append(ev, op.ID)
		var parts []string
		if len(od.Request) > 0 {
			parts = append(parts, lang.F("リクエスト %s", codes(lang, od.Request)))
		}
		for _, r := range od.Responses {
			if r.Schema != "" {
				parts = append(parts, r.Status+" "+code(r.Schema))
			} else {
				parts = append(parts, r.Status)
			}
		}
		text := lang.Join(parts)
		if text == "" {
			text = lang.T("入出力の定義なし")
		}
		io = append(io, lang.F("%s（%s）", text, mdLink(od.File, in.Links.Source(p.Path, od.File, op.Location.StartLine))))
	}

	var notes []string
	if d.PrefixUnknown {
		notes = append(notes, lang.T("パスの前置きを静的に特定できないため、登録の行のパスのまま載せている"))
	}
	if d.ViaImport && d.Exposure == graph.ExposureUnknown {
		notes = append(notes, lang.T("公開されるかを静的に判定できなかった"))
	}
	notes = append(notes, unresolved...)
	if external {
		notes = append(notes, lang.T("外部のハンドラの振る舞いは書かない"))
	}
	cells := []string{d.Method, code(d.Path), reg, lang.Join(handlers), strings.Join(io, " "), strings.Join(notes, lang.T("。"))}

	// 定義と結ばれず、外部のハンドラでも実装の決まらないハンドラでもないものは、LLM の説明を判断の行にする
	if len(io) == 0 && !external && len(unresolved) == 0 && in.Descriptions != nil {
		if bs := in.Descriptions[n.ID]; len(bs) > 0 {
			var texts []string
			for _, b := range bs {
				texts = append(texts, strings.Join(strings.Fields(b.Text), " "))
				ev = append(ev, b.Evidence...)
			}
			cells[4] = strings.Join(texts, " ")
			p.Blocks = append(p.Blocks, block.Block{Kind: block.Row, Cells: cells, Basis: block.Judgment, Evidence: ev})
			return
		}
	}
	p.row(cells, ev...)
}

// apiEndpoints は API 仕様のページに載せるエンドポイントを返す。公開されないと判定した import による登録は除く。
func apiEndpoints(g *graph.Graph) []graph.Node {
	var out []graph.Node
	for _, n := range g.NodesOfKind(graph.KindEndpoint) {
		d, ok := graph.Data[*graph.EndpointData](n)
		if !ok || (d.ViaImport && d.Exposure == graph.NotExposed) {
			continue
		}
		out = append(out, n)
	}
	return out
}

// shortDecl は宣言の ID（net/http/httputil#ReverseProxy）を、パッケージ名を付けた名前（httputil.ReverseProxy）にする。
func shortDecl(g *graph.Graph, id string) string {
	pkg, name, ok := strings.Cut(id, "#")
	if !ok {
		return id
	}
	return shortPackage(g, pkg) + "." + name
}

// shortPackage は、宣言の名前に付けるパッケージ名の代わりに、パスの最後の要素（メジャーバージョンの /vN や gopkg.in の .vN を除く）を返す。
// リポジトリ内のパッケージでは、モジュールのルートのほかの /vN は api/v2 のようなディレクトリの名前なので、除かない。
func shortPackage(g *graph.Graph, pkg string) string {
	n, _ := g.Node(pkg)
	if pd, ok := graph.Data[*graph.PackageData](n); ok && pd.ImportPath != pd.Module {
		return pkg[strings.LastIndex(pkg, "/")+1:]
	}
	return lastPathElem(pkg)
}

// lastPathElem は、パッケージかモジュールのパスの最後の要素を返す。github.com/redis/go-redis/v9 は go-redis、gopkg.in/yaml.v3 は yaml にする。
func lastPathElem(path string) string {
	if prefix, _, ok := module.SplitPathVersion(path); ok && prefix != "" {
		path = prefix
	}
	return path[strings.LastIndex(path, "/")+1:]
}
