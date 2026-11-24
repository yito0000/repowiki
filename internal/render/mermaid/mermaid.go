// Package mermaid は構造グラフの部分集合から Mermaid の図の記述を書き出す。
// 図の記述は解析の順に左右されないよう、ノードと辺を ID の順に並べる。
package mermaid

import (
	"sort"
	"strconv"
	"strings"
)

// Node は図のノード。ID は構造グラフのノード ID。Page はノードの説明のページの、出力先からのパス（なければ空）。
type Node struct {
	ID    string
	Label string
	Page  string
}

// Edge は図の矢印。From から To へ描く。
type Edge struct {
	From, To string
	// Dotted は点線で描くことを示す。
	Dotted bool
}

// 図の種類。Mermaid の記述の先頭の語と同じ。
const (
	KindFlowchart = "flowchart"
	KindER        = "erDiagram"
	KindClass     = "classDiagram"
	KindSequence  = "sequenceDiagram"
)

// Diagram は図の値。記述の行の列と、図の中の名前と構造グラフのノード ID の対応を持つ。
// 記述の文字列（Source）は行の列から作るので、補助データから組み立てた記述は必ずページの記述と一致する。
type Diagram struct {
	Kind   string         `json:"kind"`
	Nodes  []DiagramNode  `json:"nodes"`
	Groups []DiagramGroup `json:"groups,omitempty"`
	Lines  []Line         `json:"lines"`
}

// DiagramNode は図の中の名前（Alias）とノード ID の対応。Group はノードを入れた枠の名前。
type DiagramNode struct {
	Alias string `json:"alias"`
	ID    string `json:"id"`
	Label string `json:"label"`
	Page  string `json:"page,omitempty"`
	Group string `json:"group,omitempty"`
}

// DiagramGroup は枠の名前とノード ID の対応。Parent は外側の枠の名前。
type DiagramGroup struct {
	Alias  string `json:"alias"`
	ID     string `json:"id"`
	Label  string `json:"label"`
	Parent string `json:"parent,omitempty"`
}

// Line は記述の一行と、その持ち主。持ち主は、ノード（Node）、辺（From と To）、枠の開きか閉じ（Group と Mark）のいずれかか、なし。
type Line struct {
	Text  string `json:"text"`
	Node  string `json:"node,omitempty"`
	From  string `json:"from,omitempty"`
	To    string `json:"to,omitempty"`
	Group string `json:"group,omitempty"`
	// Mark は枠の行で open か close。
	Mark string `json:"mark,omitempty"`
}

// Source は図の記述を返す。すべての行を改行でつなぎ、末尾に改行を付ける。
func (d Diagram) Source() string {
	if len(d.Lines) == 0 {
		return ""
	}
	return Join(d.Lines)
}

// Join は行の列を記述にする。
func Join(lines []Line) string {
	texts := make([]string, len(lines))
	for i, l := range lines {
		texts[i] = l.Text
	}
	return strings.Join(texts, "\n") + "\n"
}

// Select は、残す図の中の名前の集合から、近傍の記述にする行を、順番を保って選ぶ。
// 残すノードの行、両端を残す辺の行、残すノードを含む枠とその祖先の枠の開きと閉じの行、持ち主のない行を選ぶ。
// 枠の名前を keep に入れると、その枠も残す。viewer.js の近傍の描き直しはこれと同じ規則で行を選ぶ。
func (d Diagram) Select(keep map[string]bool) []Line {
	parent := map[string]string{}
	for _, g := range d.Groups {
		parent[g.Alias] = g.Parent
	}
	groups := map[string]bool{}
	mark := func(g string) {
		for g != "" && !groups[g] {
			groups[g] = true
			g = parent[g]
		}
	}
	for _, n := range d.Nodes {
		if keep[n.Alias] {
			mark(n.Group)
		}
	}
	for _, g := range d.Groups {
		if keep[g.Alias] {
			mark(g.Alias)
		}
	}
	kept := func(a string) bool { return keep[a] || groups[a] }
	var out []Line
	for _, l := range d.Lines {
		switch {
		case l.Node != "":
			if keep[l.Node] {
				out = append(out, l)
			}
		case l.From != "" || l.To != "":
			if kept(l.From) && kept(l.To) {
				out = append(out, l)
			}
		case l.Group != "":
			if groups[l.Group] {
				out = append(out, l)
			}
		default:
			out = append(out, l)
		}
	}
	return out
}

// Flowchart はフローチャートを書き出す。dir は LR や TD。
// 図の中の名前は ID の順に n0、n1、… と振るので、入力の順序によらず同じ記述になる。
// 両端のどちらかがノードにない矢印は描かない。
func Flowchart(dir string, nodes []Node, edges []Edge) string {
	return FlowchartDiagram(dir, nodes, edges).Source()
}

// FlowchartDiagram は Flowchart の図の値を返す。
func FlowchartDiagram(dir string, nodes []Node, edges []Edge) Diagram {
	ns := append([]Node(nil), nodes...)
	sort.Slice(ns, func(i, j int) bool { return ns[i].ID < ns[j].ID })
	alias := map[string]string{}
	d := Diagram{Kind: KindFlowchart, Lines: []Line{{Text: "flowchart " + dir}}}
	for _, n := range ns {
		if _, dup := alias[n.ID]; dup {
			continue
		}
		a := "n" + strconv.Itoa(len(alias))
		alias[n.ID] = a
		d.Nodes = append(d.Nodes, DiagramNode{Alias: a, ID: n.ID, Label: n.Label, Page: n.Page})
		d.Lines = append(d.Lines, Line{Text: "  " + a + "[\"" + escape(n.Label) + "\"]", Node: a})
	}
	es := append([]Edge(nil), edges...)
	sort.Slice(es, func(i, j int) bool {
		if es[i].From != es[j].From {
			return es[i].From < es[j].From
		}
		return es[i].To < es[j].To
	})
	seen := map[[2]string]bool{}
	for _, e := range es {
		from, ok1 := alias[e.From]
		to, ok2 := alias[e.To]
		if !ok1 || !ok2 || seen[[2]string{e.From, e.To}] {
			continue
		}
		seen[[2]string{e.From, e.To}] = true
		arrow := " --> "
		if e.Dotted {
			arrow = " -.-> "
		}
		d.Lines = append(d.Lines, Line{Text: "  " + from + arrow + to, From: from, To: to})
	}
	return d
}

// escape はラベルの中で Mermaid の構文になる文字を実体参照にする。
func escape(s string) string {
	return strings.NewReplacer(`"`, "#quot;", "\n", " ", "<", "#lt;", ">", "#gt;").Replace(s)
}

// Entity は ER 図のエンティティ。Attributes は「型 名前 [PK|FK]」の行。
type Entity struct {
	ID         string
	Label      string
	Attributes []Attribute
	Page       string
}

// Attribute は ER 図のエンティティの属性。Key は PK、FK、"PK, FK" のいずれかか空。
type Attribute struct {
	Type, Name, Key string
}

// Relation は ER 図の関係。From（参照する側）から To（参照される側）へ、多対一で描く。
type Relation struct {
	From, To string
	Label    string
	// Optional は参照する列が NULL を許すことを示す。Dotted は推定の関係を点線で描くことを示す。
	Optional, Dotted bool
}

// ERDiagram は ER 図を書き出す。エンティティは ID の順に e0、e1、… と振り、ラベルを別名として付ける。
// 両端のどちらかがエンティティにない関係は描かない。
func ERDiagram(entities []Entity, relations []Relation) string {
	return ERDiagramOf(entities, relations).Source()
}

// ERDiagramOf は ERDiagram の図の値を返す。一つのエンティティの定義の行は、すべてそのエンティティを持ち主にする。
func ERDiagramOf(entities []Entity, relations []Relation) Diagram {
	es := append([]Entity(nil), entities...)
	sort.Slice(es, func(i, j int) bool { return es[i].ID < es[j].ID })
	alias := map[string]string{}
	d := Diagram{Kind: KindER, Lines: []Line{{Text: "erDiagram"}}}
	for _, e := range es {
		if _, dup := alias[e.ID]; dup {
			continue
		}
		a := "e" + strconv.Itoa(len(alias))
		alias[e.ID] = a
		d.Nodes = append(d.Nodes, DiagramNode{Alias: a, ID: e.ID, Label: e.Label, Page: e.Page})
		head := "  " + a + "[\"" + escape(e.Label) + "\"]"
		if len(e.Attributes) == 0 {
			d.Lines = append(d.Lines, Line{Text: head, Node: a})
			continue
		}
		d.Lines = append(d.Lines, Line{Text: head + " {", Node: a})
		for _, at := range e.Attributes {
			t := "    " + erWord(at.Type) + " " + erWord(at.Name)
			if at.Key != "" {
				t += " " + at.Key
			}
			d.Lines = append(d.Lines, Line{Text: t, Node: a})
		}
		d.Lines = append(d.Lines, Line{Text: "  }", Node: a})
	}
	rs := append([]Relation(nil), relations...)
	sort.Slice(rs, func(i, j int) bool {
		if rs[i].From != rs[j].From {
			return rs[i].From < rs[j].From
		}
		if rs[i].To != rs[j].To {
			return rs[i].To < rs[j].To
		}
		return rs[i].Label < rs[j].Label
	})
	for _, r := range rs {
		from, ok1 := alias[r.From]
		to, ok2 := alias[r.To]
		if !ok1 || !ok2 {
			continue
		}
		line := "--"
		if r.Dotted {
			line = ".."
		}
		right := "||"
		if r.Optional {
			right = "o|"
		}
		d.Lines = append(d.Lines, Line{Text: "  " + from + " }o" + line + right + " " + to + " : \"" + escape(r.Label) + "\"", From: from, To: to})
	}
	return d
}

// erWord は ER 図の属性の型と名前に使えない文字を _ にする。
func erWord(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if r == '_' || r == '-' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			sb.WriteRune(r)
		} else {
			sb.WriteByte('_')
		}
	}
	out := strings.Trim(sb.String(), "_")
	if out == "" {
		return "_"
	}
	return out
}

// Group はフローチャートの枠（subgraph）。Parent は外側の枠の ID で、なければ空。
// 枠の ID は構造グラフのノード ID にしてよく、矢印の端にもなる。
type Group struct {
	ID, Label, Parent string
}

// GroupedNode は枠に入れるノード。Group が空なら枠の外に置く。
type GroupedNode struct {
	Node
	Group string
}

// NestedFlowchart は入れ子の枠を持つフローチャートを書き出す。
// 枠とノードはそれぞれ ID の順に g0、g1、…、n0、n1、… と振り、各枠の中は枠、ノードの順に ID の順で並べる。
// 親が枠の一覧にない枠とノードは、いちばん外に置く。両端のどちらかがない矢印は描かない。
func NestedFlowchart(dir string, groups []Group, nodes []GroupedNode, edges []Edge) string {
	return NestedFlowchartDiagram(dir, groups, nodes, edges).Source()
}

// NestedFlowchartDiagram は NestedFlowchart の図の値を返す。枠の開きと閉じの行は、同じ枠の名前を持つ。
func NestedFlowchartDiagram(dir string, groups []Group, nodes []GroupedNode, edges []Edge) Diagram {
	gs := append([]Group(nil), groups...)
	sort.Slice(gs, func(i, j int) bool { return gs[i].ID < gs[j].ID })
	ns := append([]GroupedNode(nil), nodes...)
	sort.Slice(ns, func(i, j int) bool { return ns[i].ID < ns[j].ID })
	alias := map[string]string{}
	known := map[string]bool{}
	ng := 0
	for _, g := range gs {
		if _, dup := alias[g.ID]; dup {
			continue
		}
		alias[g.ID] = "g" + strconv.Itoa(ng)
		known[g.ID] = true
		ng++
	}
	nn := 0
	for _, n := range ns {
		if _, dup := alias[n.ID]; dup {
			continue
		}
		alias[n.ID] = "n" + strconv.Itoa(nn)
		nn++
	}
	childGroups := map[string][]Group{}
	childNodes := map[string][]GroupedNode{}
	for _, g := range gs {
		p := g.Parent
		if !known[p] || p == g.ID {
			p = ""
		}
		childGroups[p] = append(childGroups[p], g)
	}
	seen := map[string]bool{}
	for _, n := range ns {
		if seen[n.ID] || known[n.ID] {
			continue
		}
		seen[n.ID] = true
		p := n.Group
		if !known[p] {
			p = ""
		}
		childNodes[p] = append(childNodes[p], n)
	}
	d := Diagram{Kind: KindFlowchart, Lines: []Line{{Text: "flowchart " + dir}}}
	visited := map[string]bool{}
	var write func(parent string, depth int)
	write = func(parent string, depth int) {
		indent := strings.Repeat("  ", depth)
		for _, g := range childGroups[parent] {
			if visited[g.ID] {
				continue
			}
			visited[g.ID] = true
			a := alias[g.ID]
			d.Groups = append(d.Groups, DiagramGroup{Alias: a, ID: g.ID, Label: g.Label, Parent: alias[parent]})
			d.Lines = append(d.Lines, Line{Text: indent + "subgraph " + a + "[\"" + escape(g.Label) + "\"]", Group: a, Mark: "open"})
			write(g.ID, depth+1)
			d.Lines = append(d.Lines, Line{Text: indent + "end", Group: a, Mark: "close"})
		}
		for _, n := range childNodes[parent] {
			a := alias[n.ID]
			d.Nodes = append(d.Nodes, DiagramNode{Alias: a, ID: n.ID, Label: n.Label, Page: n.Page, Group: alias[parent]})
			d.Lines = append(d.Lines, Line{Text: indent + a + "[\"" + escape(n.Label) + "\"]", Node: a})
		}
	}
	write("", 1)
	es := append([]Edge(nil), edges...)
	sort.Slice(es, func(i, j int) bool {
		if es[i].From != es[j].From {
			return es[i].From < es[j].From
		}
		return es[i].To < es[j].To
	})
	done := map[[2]string]bool{}
	for _, e := range es {
		from, ok1 := alias[e.From]
		to, ok2 := alias[e.To]
		if !ok1 || !ok2 || done[[2]string{e.From, e.To}] {
			continue
		}
		done[[2]string{e.From, e.To}] = true
		arrow := " --> "
		if e.Dotted {
			arrow = " -.-> "
		}
		d.Lines = append(d.Lines, Line{Text: "  " + from + arrow + to, From: from, To: to})
	}
	return d
}

// Class はクラス図のクラス。
type Class struct {
	ID    string
	Label string
	Page  string
}

// ClassRelation はクラス図の関係。Kind は field（関連）、embed（合成）、signature（依存）のいずれか。
type ClassRelation struct {
	From, To string
	Kind     string
	Label    string
}

// ClassDiagram はクラス図を書き出す。クラスは ID の順に c0、c1、… と振り、ラベルを表示名として付ける。
// 両端のどちらかがクラスにない関係は描かない。同じ二つのクラスの関係は、関連、合成、依存のうち先に来たもの一つにする。
func ClassDiagram(classes []Class, relations []ClassRelation) string {
	return ClassDiagramOf(classes, relations).Source()
}

// ClassDiagramOf は ClassDiagram の図の値を返す。
func ClassDiagramOf(classes []Class, relations []ClassRelation) Diagram {
	cs := append([]Class(nil), classes...)
	sort.Slice(cs, func(i, j int) bool { return cs[i].ID < cs[j].ID })
	alias := map[string]string{}
	d := Diagram{Kind: KindClass, Lines: []Line{{Text: "classDiagram"}}}
	for _, c := range cs {
		if _, dup := alias[c.ID]; dup {
			continue
		}
		a := "c" + strconv.Itoa(len(alias))
		alias[c.ID] = a
		d.Nodes = append(d.Nodes, DiagramNode{Alias: a, ID: c.ID, Label: c.Label, Page: c.Page})
		d.Lines = append(d.Lines, Line{Text: "  class " + a + "[\"" + escape(c.Label) + "\"]", Node: a})
	}
	rank := map[string]int{"embed": 0, "field": 1, "signature": 2}
	rs := append([]ClassRelation(nil), relations...)
	sort.SliceStable(rs, func(i, j int) bool {
		if rs[i].From != rs[j].From {
			return rs[i].From < rs[j].From
		}
		if rs[i].To != rs[j].To {
			return rs[i].To < rs[j].To
		}
		return rank[rs[i].Kind] < rank[rs[j].Kind]
	})
	seen := map[[2]string]bool{}
	for _, r := range rs {
		from, ok1 := alias[r.From]
		to, ok2 := alias[r.To]
		if !ok1 || !ok2 || seen[[2]string{r.From, r.To}] {
			continue
		}
		seen[[2]string{r.From, r.To}] = true
		arrow := " --> "
		switch r.Kind {
		case "embed":
			arrow = " *-- "
		case "signature":
			arrow = " ..> "
		}
		line := "  " + from + arrow + to
		if r.Label != "" {
			line += " : " + strings.NewReplacer(":", " ", "\n", " ").Replace(r.Label)
		}
		d.Lines = append(d.Lines, Line{Text: line, From: from, To: to})
	}
	return d
}

// Participant はシーケンス図の参加者。
type Participant struct {
	ID    string
	Label string
	Page  string
}

// Message はシーケンス図の一つの呼び出し。Dotted は点線で描くことを示す。Note を持つものは呼び出しではなく、From の上の注記として描く。
type Message struct {
	From, To string
	Label    string
	Dotted   bool
	Note     string
}

// SequenceDiagram はシーケンス図を書き出す。参加者は与えた順に p0、p1、… と振る（呼び出しの順に意味があるため並べ替えない）。
// 両端のどちらかが参加者にない呼び出しは描かない。
func SequenceDiagram(participants []Participant, messages []Message) string {
	return SequenceDiagramOf(participants, messages).Source()
}

// SequenceDiagramOf は SequenceDiagram の図の値を返す。参加者の行だけに持ち主を付け、呼び出しとメモの行には付けない。
func SequenceDiagramOf(participants []Participant, messages []Message) Diagram {
	alias := map[string]string{}
	d := Diagram{Kind: KindSequence, Lines: []Line{{Text: "sequenceDiagram"}}}
	for _, p := range participants {
		if _, dup := alias[p.ID]; dup {
			continue
		}
		a := "p" + strconv.Itoa(len(alias))
		alias[p.ID] = a
		d.Nodes = append(d.Nodes, DiagramNode{Alias: a, ID: p.ID, Label: p.Label, Page: p.Page})
		d.Lines = append(d.Lines, Line{Text: "  participant " + a + " as " + seqText(p.Label), Node: a})
	}
	for _, m := range messages {
		from, ok := alias[m.From]
		if !ok {
			continue
		}
		if m.Note != "" {
			d.Lines = append(d.Lines, Line{Text: "  Note over " + from + ": " + seqText(m.Note)})
			continue
		}
		to, ok := alias[m.To]
		if !ok {
			continue
		}
		arrow := "->>"
		if m.Dotted {
			arrow = "-->>"
		}
		d.Lines = append(d.Lines, Line{Text: "  " + from + arrow + to + ": " + seqText(m.Label)})
	}
	return d
}

// seqText はシーケンス図の文の中で構文になる文字を置き換える。
func seqText(s string) string {
	return strings.NewReplacer("\n", " ", ";", ",", "#", "", ":", " ").Replace(s)
}
