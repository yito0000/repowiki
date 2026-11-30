// Package graph は言語に依存しないコード構造グラフを表す。
// 言語ごとの解析器はこの型に変換して渡し、要約やページ生成は言語を知らずに済むようにする。
package graph

import (
	"fmt"
	"sort"
)

type NodeKind string

const (
	KindModule    NodeKind = "module"
	KindPackage   NodeKind = "package"
	KindFile      NodeKind = "file"
	KindType      NodeKind = "type"
	KindFunction  NodeKind = "function"
	KindMethod    NodeKind = "method"
	KindInterface NodeKind = "interface"
	// CI のノード。CI の種類によらず、ワークフロー、ジョブ、ステップの形で持つ。
	KindWorkflow NodeKind = "workflow"
	KindJob      NodeKind = "job"
	KindStep     NodeKind = "step"
	// 入口と設定のキー
	KindEndpoint  NodeKind = "endpoint"
	KindCommand   NodeKind = "command"
	KindFlag      NodeKind = "flag"
	KindService   NodeKind = "service"
	KindConfigKey NodeKind = "config-key"
	// KindExternal は、リポジトリが参照する外部パッケージの宣言。
	KindExternal NodeKind = "external"
	// ビルドの設定のノード。Makefile のターゲット、Dockerfile のステージ、リリース自動化の設定。
	KindMakeTarget    NodeKind = "make-target"
	KindDockerStage   NodeKind = "docker-stage"
	KindReleaseTarget NodeKind = "release-target"
	// KindTag は git のタグ。
	KindTag NodeKind = "tag"
	// KindDocSection はリポジトリ内の Markdown の文書の、見出しごとの節。
	KindDocSection NodeKind = "doc-section"
	// データベースのテーブル、列、インデックス。
	KindTable  NodeKind = "table"
	KindColumn NodeKind = "column"
	KindIndex  NodeKind = "index"
	// IaC のリソース（Terraform、Kubernetes、Compose、Helm）と、展開しない外部の Terraform のモジュールの呼び出し。
	KindInfraResource   NodeKind = "infra-resource"
	KindInfraModuleCall NodeKind = "infra-module-call"
	// API 定義のノード。OpenAPI 定義のオペレーションと、.proto のサービスのメソッド。
	KindAPIOperation NodeKind = "api-operation"
	KindRPCMethod    NodeKind = "rpc-method"
	// KindTestFunc はテスト関数（Test、Benchmark、Fuzz、Example）。同じ関数の宣言のノードとは別に、テストの構造の属性を持つ。
	KindTestFunc NodeKind = "test-func"
)

type EdgeKind string

const (
	EdgeContains   EdgeKind = "contains"
	EdgeImports    EdgeKind = "imports"
	EdgeCalls      EdgeKind = "calls"
	EdgeImplements EdgeKind = "implements"
	// EdgeNeeds は、依存するジョブから依存されるジョブへの辺。Makefile のターゲットから前提のターゲットへの辺にも使う。
	EdgeNeeds EdgeKind = "needs"
	// EdgeBuilds は、Dockerfile のステージから、土台にする（FROM）か成果物を取り込む（COPY --from）別のステージへの辺。
	EdgeBuilds EdgeKind = "builds"
	// EdgeInvokes は、CI のステップから、そのステップが呼ぶ Makefile のターゲット、Dockerfile のステージ、リリース自動化の設定への辺。
	EdgeInvokes EdgeKind = "invokes"
	// EdgeForeignKey は、参照する列から参照される列への辺。属性 ForeignKeyData で制約か推定かを区別する。
	EdgeForeignKey EdgeKind = "foreign-key"
	// EdgeMapsTo は、テーブルを読み書きする Go の型からテーブルへの辺。
	EdgeMapsTo EdgeKind = "maps-to"
	// EdgeInfraRef は、IaC のリソースから、属性の中で参照する（Compose では depends_on で依存する）リソースへの辺。
	EdgeInfraRef EdgeKind = "infra-ref"
	// EdgeSelects は、Kubernetes の Service から、ラベルセレクタで選ぶワークロードへの辺。
	EdgeSelects EdgeKind = "selects"
	// EdgeReferences は、ファイルから、そのファイルが使う別のパッケージの宣言への辺。
	EdgeReferences EdgeKind = "references"
	// EdgeHandles は、エンドポイントからそれを処理する関数か型への辺。
	EdgeHandles EdgeKind = "handles"
	// EdgeReads は、設定のキーを読む関数から設定のキーへの辺。
	EdgeReads EdgeKind = "reads"
	// EdgeServes は、gRPC のサービスから実装の型への辺。
	EdgeServes EdgeKind = "serves"
	// EdgeTypeRef は、型から、そのフィールド、埋め込み、メソッドのシグネチャに現れるリポジトリ内の型への辺。属性 TypeRefData で別を区別する。
	EdgeTypeRef EdgeKind = "type-ref"
	// EdgeTests は、テスト関数から、直接呼んでいるリポジトリ内の本体側の関数への辺。
	EdgeTests EdgeKind = "tests"
	// EdgeSpecifies は、API 定義のオペレーションやメソッドから、それに当たるエンドポイントや gRPC のサービスへの辺。
	EdgeSpecifies EdgeKind = "specifies"
)

// Location は wiki の記述からソースへリンクするための根拠になる。
// File はリポジトリのルートからのスラッシュ区切りの相対パスで、行の情報がないノードでは行は 0 になる。
type Location struct {
	File      string `json:"file,omitempty"`
	StartLine int    `json:"startLine,omitempty"`
	EndLine   int    `json:"endLine,omitempty"`
}

type Node struct {
	ID       string
	Kind     NodeKind
	Name     string
	Location Location
	// Data は種類ごとの属性。種類ごとの構造体を入れ、Data[T] で読む。
	Data NodeData
}

type Edge struct {
	From string
	To   string
	Kind EdgeKind
	// Data は辺の種類ごとの属性。属性を持たない辺（contains、imports など）では nil にする。
	Data EdgeData
}

type Graph struct {
	nodes    map[string]Node
	edges    []Edge
	outgoing map[string][]int
	incoming map[string][]int
	edgeSeen map[edgeKey]bool
}

type edgeKey struct {
	from, to string
	kind     EdgeKind
}

func New() *Graph {
	return &Graph{
		nodes:    map[string]Node{},
		outgoing: map[string][]int{},
		incoming: map[string][]int{},
		edgeSeen: map[edgeKey]bool{},
	}
}

// AddNode はノードを登録する。同じ ID のノードがすでにあれば登録せずにエラーを返す。
// 属性の中の集合的なスライスは、登録時に決まった順に並べ替える。
func (g *Graph) AddNode(n Node) error {
	if _, dup := g.nodes[n.ID]; dup {
		return fmt.Errorf("graph: duplicate node %q", n.ID)
	}
	if s, ok := n.Data.(sorter); ok {
		s.sortSlices()
	}
	g.nodes[n.ID] = n
	return nil
}

// AddEdge は辺を登録する。始点、終点、種類が同じ辺がすでにあれば何もしない。
func (g *Graph) AddEdge(e Edge) {
	k := edgeKey{e.From, e.To, e.Kind}
	if g.edgeSeen[k] {
		return
	}
	g.edgeSeen[k] = true
	g.edges = append(g.edges, e)
	i := len(g.edges) - 1
	g.outgoing[e.From] = append(g.outgoing[e.From], i)
	g.incoming[e.To] = append(g.incoming[e.To], i)
}

func (g *Graph) Node(id string) (Node, bool) {
	n, ok := g.nodes[id]
	return n, ok
}

// Nodes は全ノードを ID の順に返す。
func (g *Graph) Nodes() []Node {
	out := make([]Node, 0, len(g.nodes))
	for _, n := range g.nodes {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// NodesOfKind は指定した種類のノードを ID の順に返す。
func (g *Graph) NodesOfKind(kind NodeKind) []Node {
	var out []Node
	for _, n := range g.Nodes() {
		if n.Kind == kind {
			out = append(out, n)
		}
	}
	return out
}

// Edges は全辺を始点、種類、終点の順に並べて返す。
func (g *Graph) Edges() []Edge {
	out := append([]Edge(nil), g.edges...)
	sortEdges(out)
	return out
}

// Outgoing は id を始点とする kind の辺を、終点の順に返す。
func (g *Graph) Outgoing(id string, kind EdgeKind) []Edge {
	return g.collect(g.outgoing[id], kind)
}

// Incoming は id を終点とする kind の辺を、始点の順に返す。
func (g *Graph) Incoming(id string, kind EdgeKind) []Edge {
	return g.collect(g.incoming[id], kind)
}

func (g *Graph) collect(idx []int, kind EdgeKind) []Edge {
	var out []Edge
	for _, i := range idx {
		if g.edges[i].Kind == kind {
			out = append(out, g.edges[i])
		}
	}
	sortEdges(out)
	return out
}

func sortEdges(es []Edge) {
	sort.Slice(es, func(i, j int) bool {
		a, b := es[i], es[j]
		if a.From != b.From {
			return a.From < b.From
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.To < b.To
	})
}
