// Package graph は言語に依存しないコード構造グラフを表す。
// 言語ごとの解析器はこの型に変換して渡し、要約やページ生成は言語を知らずに済むようにする。
package graph

type NodeKind string

const (
	KindPackage   NodeKind = "package"
	KindType      NodeKind = "type"
	KindFunction  NodeKind = "function"
	KindInterface NodeKind = "interface"
)

type EdgeKind string

const (
	EdgeContains   EdgeKind = "contains"
	EdgeImports    EdgeKind = "imports"
	EdgeCalls      EdgeKind = "calls"
	EdgeImplements EdgeKind = "implements"
)

// Location は wiki の記述からソースへリンクするための根拠になる。
type Location struct {
	File      string
	StartLine int
	EndLine   int
}

type Node struct {
	ID       string
	Kind     NodeKind
	Name     string
	Location Location
}

type Edge struct {
	From string
	To   string
	Kind EdgeKind
}

type Graph struct {
	nodes map[string]Node
	edges []Edge
}

func New() *Graph {
	return &Graph{nodes: map[string]Node{}}
}

func (g *Graph) AddNode(n Node) {
	g.nodes[n.ID] = n
}

func (g *Graph) AddEdge(e Edge) {
	g.edges = append(g.edges, e)
}

func (g *Graph) Node(id string) (Node, bool) {
	n, ok := g.nodes[id]
	return n, ok
}

func (g *Graph) Outgoing(id string, kind EdgeKind) []Edge {
	var out []Edge
	for _, e := range g.edges {
		if e.From == id && e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}
