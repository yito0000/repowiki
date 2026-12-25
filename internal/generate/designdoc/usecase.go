package designdoc

import (
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/generate/mermaid"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// UseCasesPath は設計書「ユースケース」のページのパス。
const UseCasesPath = "design/usecases.md"

// UseCase は一つの入口から呼び出しグラフを辿った範囲。
type UseCase struct {
	// ID は入口のノード ID（エンドポイント、コマンド、gRPC のサービスのメソッド、main 関数）。説明のブロックの Target にも使う。
	ID    string
	Title string
	// Start は起点の関数。Candidates があるときは、ハンドラのメソッドを宣言したインターフェース。
	Start string
	// Calls は辿った呼び出しの辺を、辿った順に並べたもの。図に描くのは、このうちパッケージをまたぐ辺だけである。
	Calls []graph.Edge
	// Funcs は辿った関数（起点を含む、辿った順）。外部の関数も含む。
	Funcs []string
	// Anchor は、ユースケースのページにある節のアンカー。題が同じか、記号だけが違うユースケースには番号が付く。
	Anchor string
	// Truncated は上限の深さにあって、その先の呼び出しを描かなかった関数。
	Truncated []string
	// Candidates は、ハンドラがインターフェースのメソッドで、実装を一つに決められないときの、実装の候補のメソッド。
	// インターフェースのメソッドはグラフのノードではなく、パッケージやソースを引けないので、起点にはインターフェースを使う。
	Candidates []string
}

// Evidence は図の根拠のノード ID（入口と、辿った関数のうちリポジトリ内のもの）。同じパッケージの中の呼び出し先のように、矢印を描かない関数も含む。
func (u UseCase) Evidence(g *graph.Graph) []string {
	ev := []string{u.ID}
	for _, f := range u.Funcs {
		if _, ok := g.Node(f); ok {
			ev = append(ev, f)
		}
	}
	return ev
}

// startLabel は入口から起点への矢印に書く名前。起点がインターフェースなら、呼ばれるメソッドの名前（どの候補でも同じ）にする。
func (u UseCase) startLabel(g *graph.Graph) string {
	if len(u.Candidates) > 0 {
		return shortFunc(g, u.Candidates[0])
	}
	return shortFunc(g, u.Start)
}

// UseCases は入口ごとのユースケースを組み立てる。depth は起点を 1 段めとした深さの上限。
// 起点は、HTTP のエンドポイントは処理する関数（実装を一つに決められなければ、メソッドを宣言したインターフェース）、CLI のコマンドは定義した位置を含む関数（同じパッケージの一つの関数からだけ呼ばれるなら、その呼び出し元）、
// gRPC のサービスは実装の型のメソッド、main 関数はほかの入口に届かないものだけにする。
// lang は Title の言語。main 関数の Title の括弧だけが変わる。
func UseCases(g *graph.Graph, depth int, lang i18n.Lang) []UseCase {
	if depth <= 0 {
		depth = 5
	}
	var out []UseCase
	for _, n := range g.NodesOfKind(graph.KindEndpoint) {
		d, _ := graph.Data[*graph.EndpointData](n)
		if d == nil || d.ViaImport {
			continue
		}
		start, cands := endpointStart(g, n.ID)
		if start == "" {
			continue
		}
		out = append(out, trace(g, UseCase{ID: n.ID, Title: d.Method + " " + d.Path, Start: start, Candidates: cands}, depth))
	}
	for _, n := range g.NodesOfKind(graph.KindCommand) {
		if len(childCommands(g, n.ID)) > 0 {
			continue // サブコマンドを持つコマンドは、サブコマンドごとに扱う
		}
		start := commandFunc(g, n)
		if start == "" {
			continue
		}
		cd, _ := graph.Data[*graph.CommandData](n)
		title := n.Name
		if cd != nil {
			title = cd.Path
		}
		out = append(out, trace(g, UseCase{ID: n.ID, Title: title, Start: start}, depth))
	}
	for _, s := range g.NodesOfKind(graph.KindService) {
		sd, _ := graph.Data[*graph.ServiceData](s)
		rpcs := map[string]bool{}
		for _, e := range g.Incoming(s.ID, graph.EdgeSpecifies) {
			if m, ok := g.Node(e.From); ok {
				if md, ok := graph.Data[*graph.RPCMethodData](m); ok {
					rpcs[md.Method] = true
				}
			}
		}
		for _, e := range g.Outgoing(s.ID, graph.EdgeServes) {
			for _, m := range methodsOf(g, e.To) {
				dd, _ := graph.Data[*graph.DeclData](m)
				if !dd.Exported || (len(rpcs) > 0 && !rpcs[strings.TrimPrefix(m.Name, dd.Receiver+".")]) {
					continue
				}
				name := strings.TrimPrefix(m.Name, dd.Receiver+".")
				out = append(out, trace(g, UseCase{ID: m.ID, Title: sd.Name + "." + name, Start: m.ID}, depth))
			}
		}
	}
	for _, m := range mainFuncs(g) {
		n, _ := g.Node(m)
		out = append(out, trace(g, UseCase{ID: m, Title: lang.F("main（%s）", path.Dir(n.Location.File)), Start: m}, depth))
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	headings := []string{lang.T("ユースケース")}
	for _, u := range out {
		headings = append(headings, u.Title)
	}
	for i, a := range headingAnchors(headings)[1:] {
		out[i].Anchor = a
	}
	return out
}

// endpointStart はエンドポイントの起点を返す。処理する関数が決まるハンドラを優先し、
// なければ、ハンドラのメソッドを宣言したインターフェースと、実装の候補を返す。どちらもなければ空。
func endpointStart(g *graph.Graph, id string) (string, []string) {
	var iface string
	var cands []string
	for _, e := range g.Outgoing(id, graph.EdgeHandles) {
		if start := handlerFunc(g, e.To); start != "" {
			return start, nil
		}
		if hd, ok := graph.EdgeAttr[graph.HandlesData](e); ok && iface == "" && len(hd.Candidates) > 0 {
			iface, cands = hd.Interface, hd.Candidates
		}
	}
	return iface, cands
}

func handlerFunc(g *graph.Graph, id string) string {
	n, ok := g.Node(id)
	if !ok {
		return ""
	}
	switch n.Kind {
	case graph.KindFunction, graph.KindMethod:
		return id
	case graph.KindType:
		if _, ok := g.Node(id + ".ServeHTTP"); ok {
			return id + ".ServeHTTP"
		}
	}
	return ""
}

func childCommands(g *graph.Graph, id string) []string {
	var out []string
	for _, n := range g.NodesOfKind(graph.KindCommand) {
		if strings.HasPrefix(n.ID, id+" ") && !strings.Contains(strings.TrimPrefix(n.ID, id+" "), " ") {
			out = append(out, n.ID)
		}
	}
	return out
}

// enclosingFunc は、ソースの位置を含む関数かメソッドのノード ID を返す。
func enclosingFunc(g *graph.Graph, loc graph.Location) string {
	f, ok := g.Node(graph.FileID(loc.File))
	if !ok || loc.StartLine == 0 {
		return ""
	}
	for _, e := range g.Outgoing(f.ID, graph.EdgeContains) {
		n, ok := g.Node(e.To)
		if !ok || (n.Kind != graph.KindFunction && n.Kind != graph.KindMethod) {
			continue
		}
		if n.Location.StartLine <= loc.StartLine && loc.StartLine <= n.Location.EndLine {
			return n.ID
		}
	}
	return ""
}

func commandFunc(g *graph.Graph, n graph.Node) string {
	fn := enclosingFunc(g, n.Location)
	if fn == "" {
		return ""
	}
	// フラグを解釈する関数が、コマンドを実行する一つの関数からだけ呼ばれているなら、その関数を起点にする
	callers := g.Incoming(fn, graph.EdgeCalls)
	if len(callers) == 1 {
		c, ok := g.Node(callers[0].From)
		fd, _ := graph.Data[*graph.DeclData](mustNode(g, fn))
		cd, _ := graph.Data[*graph.DeclData](c)
		if ok && fd != nil && cd != nil && fd.Package == cd.Package && c.Name != "main" && c.Name != "run" {
			return c.ID
		}
	}
	return fn
}

func methodsOf(g *graph.Graph, typeID string) []graph.Node {
	pkg, name, ok := strings.Cut(typeID, "#")
	if !ok {
		return nil
	}
	var out []graph.Node
	for _, m := range g.NodesOfKind(graph.KindMethod) {
		if dd, ok := graph.Data[*graph.DeclData](m); ok && dd.Package == pkg && dd.Receiver == name {
			out = append(out, m)
		}
	}
	return out
}

// mainFuncs は、ほかの入口に届かない main 関数を返す。届くかは、main から呼び出しグラフで辿れる関数に、
// エンドポイントの登録、gRPC のサービスの登録、CLI のコマンドの定義を含む関数があるかで決める。
func mainFuncs(g *graph.Graph) []string {
	entryFuncs := map[string]bool{}
	for _, n := range g.NodesOfKind(graph.KindEndpoint) {
		if d, ok := graph.Data[*graph.EndpointData](n); ok && !d.ViaImport {
			entryFuncs[d.Registrar] = true
		}
	}
	for _, n := range g.NodesOfKind(graph.KindService) {
		if d, ok := graph.Data[*graph.ServiceData](n); ok {
			for _, e := range g.Incoming(d.Register, graph.EdgeCalls) {
				entryFuncs[e.From] = true
			}
		}
	}
	for _, n := range g.NodesOfKind(graph.KindCommand) {
		if fn := enclosingFunc(g, n.Location); fn != "" {
			entryFuncs[fn] = true
		}
	}
	var out []string
	for _, n := range g.NodesOfKind(graph.KindFunction) {
		dd, ok := graph.Data[*graph.DeclData](n)
		if !ok || n.Name != "main" {
			continue
		}
		p, ok := g.Node(dd.Package)
		if pd, _ := graph.Data[*graph.PackageData](p); !ok || pd == nil || pd.Name != "main" {
			continue
		}
		reached := false
		for id := range reachable(g, n.ID, true) {
			if entryFuncs[id] {
				reached = true
				break
			}
		}
		if !reached {
			out = append(out, n.ID)
		}
	}
	return out
}

func mustNode(g *graph.Graph, id string) graph.Node {
	n, _ := g.Node(id)
	return n
}

// reachable は、from から calls の辺で辿れる関数の ID と、そこまでの道が候補の辺を含むかを返す。
// withCandidates が偽なら候補の辺を辿らない。値が真なら、直接の辺だけでは届かないことを示す。
func reachable(g *graph.Graph, from string, withCandidates bool) map[string]bool {
	direct := map[string]bool{from: false}
	queue := []string{from}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, e := range g.Outgoing(cur, graph.EdgeCalls) {
			cand := isCandidate(e)
			if cand && !withCandidates {
				continue
			}
			via := direct[cur] || cand
			if old, seen := direct[e.To]; seen && (!old || via) {
				continue
			}
			direct[e.To] = via
			if _, ok := g.Node(e.To); ok {
				queue = append(queue, e.To)
			}
		}
	}
	return direct
}

func isCandidate(e graph.Edge) bool {
	d, _ := graph.EdgeAttr[graph.CallsData](e)
	return d.Candidate
}

// follows は、呼び出しの辺の先の関数をさらに辿るかを返す。リポジトリの外の関数は辿らない。
// 関数の値を通した候補の呼び出しは、無名関数を囲む関数に寄せた辺のことが多いので、矢印だけを描いて先を辿らない。
// インターフェースのメソッドの候補（実装の型のメソッド）は辿る。
func follows(g *graph.Graph, e graph.Edge) bool {
	n, ok := g.Node(e.To)
	return ok && !(isCandidate(e) && n.Kind == graph.KindFunction)
}

// trace は起点から深さの上限まで呼び出しを辿る。関数は一度だけ展開し、外部の関数は展開しない。
func trace(g *graph.Graph, u UseCase, depth int) UseCase {
	expanded := map[string]bool{}
	inFuncs := map[string]bool{}
	addFunc := func(id string) {
		if !inFuncs[id] {
			inFuncs[id] = true
			u.Funcs = append(u.Funcs, id)
		}
	}
	addFunc(u.Start)
	var walk func(id string, level int)
	walk = func(id string, level int) {
		// 候補が別の候補を呼ぶときは、ここでは矢印だけを描く。その候補は、後で 1 段めとして必ず展開する
		if expanded[id] || (level > 1 && slices.Contains(u.Candidates, id)) {
			return
		}
		expanded[id] = true
		out := g.Outgoing(id, graph.EdgeCalls)
		if len(out) == 0 {
			return
		}
		if level >= depth {
			u.Truncated = append(u.Truncated, id)
			return
		}
		for _, e := range out {
			u.Calls = append(u.Calls, e)
			addFunc(e.To)
			if follows(g, e) {
				walk(e.To, level+1)
			}
		}
	}
	walk(u.Start, 1)
	// 起点がインターフェースなら、実装の候補への候補の辺を足し、候補を 1 段めとして辿る。インターフェースに処理はなく、実装が決まるときと同じ深さまで辿るためである
	for _, c := range u.Candidates {
		u.Calls = append(u.Calls, graph.Edge{From: u.Start, To: c, Kind: graph.EdgeCalls, Data: graph.CallsData{Candidate: true}})
		addFunc(c)
		walk(c, 1)
	}
	return u
}

// UseCasesInput はユースケースのページの入力。
type UseCasesInput struct {
	Graph *graph.Graph
	Links Links
	Depth int
	// CHA は呼び出しグラフを CHA で作ったことを示す。
	CHA bool
	// Descriptions はユースケースの ID ごとの流れの説明。nil なら（--no-llm）シーケンス図だけを載せる。
	Descriptions map[string][]llm.Block
	LLMBlock     func(from string, b llm.Block) block.Block
	// DomainTypes と Rules は、ドメインモデルとビジネスロジックのページに載せる型と規則。空なら（--no-llm）、そこへのリンクを置かない。
	DomainTypes []string
	Rules       map[string][]llm.Block
	// PackagePage はパッケージのノード ID から、そのパッケージのページのパスを返す。nil なら参加者にページを付けない。
	PackagePage func(pkgID string) string
}

// UseCasesPage はユースケースのページを組み立てる。入口が一つもなければ nil を返す。
func UseCasesPage(in UseCasesInput) *Page {
	g := in.Graph
	lang := in.Links.Lang()
	ucs := UseCases(g, in.Depth, lang)
	if len(ucs) == 0 {
		return nil
	}
	p := &Page{Path: UseCasesPath}
	p.heading(1, lang.T("ユースケース"))
	var all []string
	for _, u := range ucs {
		all = append(all, u.ID)
	}
	p.para(lang.T("入口（HTTP のエンドポイント、CLI のコマンド、gRPC のメソッド、ほかの入口を持たない main）ごとに、静的な呼び出しグラフを辿った処理の流れ。"+
		"点線の矢印は、インターフェースや関数の値を通した呼び出しで、実際に呼ばれるかを断定できない候補である。"), all...)
	if in.CHA {
		p.para(lang.T("呼び出しグラフは CHA で作ったため、候補の呼び出しが実際より多く描かれている。"), all...)
	}
	rules := selectedRules(g, in.DomainTypes, in.Rules)
	typeAnchor, ruleAnchor := typeAnchors(g, lang, in.DomainTypes), ruleAnchors(g, lang, rules)
	typeLink := func(id string) string {
		return mdLink(code(mustNode(g, id).Name), in.Links.Page(p.Path, DomainPath)+"#"+typeAnchor[id])
	}
	ruleLink := func(id string) string {
		return mdLink(code(funcLabel(g, id)), in.Links.Page(p.Path, BusinessLogicPath)+"#"+ruleAnchor[id])
	}
	for _, u := range ucs {
		p.heading(2, u.Title)
		types, passed := linksOf(UseCaseTypes(g, u, in.DomainTypes), typeLink), linksOf(useCaseRules(g, u, rules), ruleLink)
		if in.LLMBlock != nil {
			for _, b := range in.Descriptions[u.ID] {
				b.Text = flowText(lang, b, types, passed)
				p.Blocks = append(p.Blocks, in.LLMBlock(p.Path, b))
			}
		}
		p.diagram(sequence(lang, g, u, in.PackagePage), u.Evidence(g)...)
		p.conceptItems(lang, u.ID, types, 0, func(links string, via bool) string {
			if via {
				return lang.F("候補の呼び出しの先にだけ登場するドメインの型：%s", links)
			}
			return lang.F("登場するドメインの型：%s", links)
		})
		p.conceptItems(lang, u.ID, passed, 0, func(links string, via bool) string {
			if via {
				return lang.F("候補の呼び出しの先でだけ通る規則：%s", links)
			}
			return lang.F("通る規則：%s", links)
		})
	}
	return p
}

// sequence はユースケースのシーケンス図を書き出す。参加者は入口と、リポジトリ内のパッケージである。
// 矢印はパッケージをまたぐ呼び出しだけを、辿った順に描く。外部の関数への呼び出しと同じパッケージの中の呼び出しは描かず、
// 両端と名前と線の種類が同じ矢印は最初の一つだけを描く。「以下省略」は、上限で止めた関数の先に図にない矢印が残るとき、
// その関数を含むパッケージに一つだけ添える。
// pkgPage が nil でなければ、パッケージの参加者にそのパッケージのページを付ける。
func sequence(lang i18n.Lang, g *graph.Graph, u UseCase, pkgPage func(pkgID string) string) mermaid.Diagram {
	// pkgOf は関数を含むパッケージのノード ID を返す。リポジトリの外の関数なら空
	pkgOf := func(f string) string {
		n, _ := g.Node(f)
		if dd, ok := graph.Data[*graph.DeclData](n); ok {
			return dd.Package
		}
		return ""
	}
	arrow := func(e graph.Edge) mermaid.Message {
		return mermaid.Message{From: pkgOf(e.From), To: pkgOf(e.To), Label: shortFunc(g, e.To), Dotted: isCandidate(e)}
	}
	crosses := func(m mermaid.Message) bool { return m.From != "" && m.To != "" && m.From != m.To }
	entry := "entry:" + u.ID
	parts := []mermaid.Participant{{ID: entry, Label: u.Title}}
	inParts := map[string]bool{entry: true}
	drawn := map[mermaid.Message]bool{}
	var msgs []mermaid.Message
	draw := func(m mermaid.Message) {
		if !crosses(m) || drawn[m] {
			return
		}
		drawn[m] = true
		msgs = append(msgs, m)
		for _, id := range []string{m.From, m.To} {
			if !inParts[id] {
				inParts[id] = true
				pt := mermaid.Participant{ID: id, Label: packageLabel(g, id)}
				if pkgPage != nil {
					pt.Page = pkgPage(id)
				}
				parts = append(parts, pt)
			}
		}
	}
	truncated := map[string]bool{}
	for _, t := range u.Truncated {
		truncated[t] = true
	}
	inDiagram := map[mermaid.Message]bool{}
	for _, e := range u.Calls {
		inDiagram[arrow(e)] = true
	}
	// omits は、上限で止めた関数 f の先を辿ると、図にない矢印が増えるかを返す
	omits := func(f string) bool {
		seen := map[string]bool{f: true}
		for queue := []string{f}; len(queue) > 0; queue = queue[1:] {
			for _, e := range g.Outgoing(queue[0], graph.EdgeCalls) {
				if m := arrow(e); crosses(m) && !inDiagram[m] {
					return true
				}
				if follows(g, e) && !seen[e.To] {
					seen[e.To] = true
					queue = append(queue, e.To)
				}
			}
		}
		return false
	}
	noted := map[string]bool{}
	note := func(f string) {
		// 参加者にならなかったパッケージへの注記は、SequenceDiagramOf が描かない
		if p := pkgOf(f); truncated[f] && p != "" && !noted[p] && omits(f) {
			noted[p] = true
			msgs = append(msgs, mermaid.Message{From: p, Note: lang.T("以下省略")})
		}
	}
	draw(mermaid.Message{From: entry, To: pkgOf(u.Start), Label: u.startLabel(g)})
	for _, e := range u.Calls {
		draw(arrow(e))
		note(e.To)
	}
	note(u.Start)
	return mermaid.SequenceDiagramOf(parts, msgs)
}

// packageLabel はシーケンス図の参加者にするパッケージの名前。リポジトリのルートからの相対ディレクトリにし、ルートのパッケージはパッケージ名にする。
// インポートパスの末尾の要素だけでは、cmd/seed（package main）と seed のように別のパッケージが同じ名前になる。
func packageLabel(g *graph.Graph, id string) string {
	n, _ := g.Node(id)
	pd, _ := graph.Data[*graph.PackageData](n)
	if pd == nil {
		return path.Base(id)
	}
	if d := packageDirLabel(n); d != "." {
		return d
	}
	return pd.Name
}

// funcLabel は関数の表示名。リポジトリ内の関数はパッケージ名を付けた名前、外部の関数は ID から作った名前にする。
func funcLabel(g *graph.Graph, id string) string {
	if n, ok := g.Node(id); ok && n.Kind != graph.KindExternal {
		if dd, ok := graph.Data[*graph.DeclData](n); ok {
			return graph.ShortPackage(g, dd.Package) + "." + n.Name
		}
		return n.Name
	}
	return shortDecl(g, id)
}

// shortFunc は矢印に書く関数の名前（メソッドならメソッドの名前だけ）。
func shortFunc(g *graph.Graph, id string) string {
	_, name, ok := strings.Cut(id, "#")
	if !ok {
		return id
	}
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return name
}

var anchorDrop = regexp.MustCompile(`[^\p{L}\p{N}\- _]`)

// Anchor は見出しの文字列から、GitHub の Markdown の表示と同じ形のアンカーを作る。
func Anchor(heading string) string {
	s := strings.ToLower(strings.TrimSpace(heading))
	s = anchorDrop.ReplaceAllString(s, "")
	return strings.ReplaceAll(s, " ", "-")
}
