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
