// Package mermaid は構造グラフの部分集合から Mermaid の図の記述を書き出す。
// 図の記述は解析の順に左右されないよう、ノードと辺を ID の順に並べる。
package mermaid

import (
	"sort"
	"strconv"
	"strings"
)

// Node は図のノード。ID は構造グラフのノード ID。
type Node struct {
	ID    string
	Label string
}

// Edge は図の矢印。From から To へ描く。
type Edge struct {
	From, To string
	// Dotted は点線で描くことを示す。
	Dotted bool
}

// Flowchart はフローチャートを書き出す。dir は LR や TD。
// 図の中の名前は ID の順に n0、n1、… と振るので、入力の順序によらず同じ記述になる。
// 両端のどちらかがノードにない矢印は描かない。
func Flowchart(dir string, nodes []Node, edges []Edge) string {
	ns := append([]Node(nil), nodes...)
	sort.Slice(ns, func(i, j int) bool { return ns[i].ID < ns[j].ID })
	alias := map[string]string{}
	var sb strings.Builder
	sb.WriteString("flowchart " + dir + "\n")
	for _, n := range ns {
		if _, dup := alias[n.ID]; dup {
			continue
		}
		a := "n" + strconv.Itoa(len(alias))
		alias[n.ID] = a
		sb.WriteString("  " + a + "[\"" + escape(n.Label) + "\"]\n")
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
		sb.WriteString("  " + from + arrow + to + "\n")
	}
	return sb.String()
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
	es := append([]Entity(nil), entities...)
	sort.Slice(es, func(i, j int) bool { return es[i].ID < es[j].ID })
	alias := map[string]string{}
	var sb strings.Builder
	sb.WriteString("erDiagram\n")
	for _, e := range es {
		if _, dup := alias[e.ID]; dup {
			continue
		}
		a := "e" + strconv.Itoa(len(alias))
		alias[e.ID] = a
		sb.WriteString("  " + a + "[\"" + escape(e.Label) + "\"]")
		if len(e.Attributes) > 0 {
			sb.WriteString(" {\n")
			for _, at := range e.Attributes {
				sb.WriteString("    " + erWord(at.Type) + " " + erWord(at.Name))
				if at.Key != "" {
					sb.WriteString(" " + at.Key)
				}
				sb.WriteString("\n")
			}
			sb.WriteString("  }")
		}
		sb.WriteString("\n")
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
		sb.WriteString("  " + from + " }o" + line + right + " " + to + " : \"" + escape(r.Label) + "\"\n")
	}
	return sb.String()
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
	var sb strings.Builder
	sb.WriteString("flowchart " + dir + "\n")
	visited := map[string]bool{}
	var write func(parent string, depth int)
	write = func(parent string, depth int) {
		indent := strings.Repeat("  ", depth)
		for _, g := range childGroups[parent] {
			if visited[g.ID] {
				continue
			}
			visited[g.ID] = true
			sb.WriteString(indent + "subgraph " + alias[g.ID] + "[\"" + escape(g.Label) + "\"]\n")
			write(g.ID, depth+1)
			sb.WriteString(indent + "end\n")
		}
		for _, n := range childNodes[parent] {
			sb.WriteString(indent + alias[n.ID] + "[\"" + escape(n.Label) + "\"]\n")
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
		sb.WriteString("  " + from + arrow + to + "\n")
	}
	return sb.String()
}
