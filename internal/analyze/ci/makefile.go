package ci

import (
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
)

// isMakefile は make が既定で読むファイル名かを返す。
func isMakefile(name string) bool {
	return name == "Makefile" || name == "makefile" || name == "GNUmakefile"
}

// makefile は一つの Makefile から読んだターゲット。
type makefile struct {
	rel     string
	targets []graph.Node
	edges   []graph.Edge
	// names はターゲットの名前の集合。ステップから呼ぶターゲットを引くのに使う。
	names map[string]bool
}

// parseMakefile は Makefile を行単位で読み、ターゲット、前提、レシピの行を取り出す。
// 変数の展開、include、条件分岐は評価しない。変数やパターンで組み立てたターゲット名はノードにしない。
func parseMakefile(rel string, data []byte) *makefile {
	mf := &makefile{rel: rel, names: map[string]bool{}}
	type rule struct {
		targets []string
		prereqs []string
		recipe  []string
		start   int
		end     int
	}
	var rules []*rule
	var cur *rule
	phony := map[string]bool{}

	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		lineNo := i + 1
		raw := lines[i]
		// レシピの行：直前に規則があり、タブで始まる
		if strings.HasPrefix(raw, "\t") {
			if cur != nil {
				text := strings.TrimPrefix(raw, "\t")
				for strings.HasSuffix(text, `\`) && i+1 < len(lines) {
					i++
					text += "\n" + strings.TrimPrefix(lines[i], "\t")
				}
				if strings.TrimSpace(text) != "" && !strings.HasPrefix(strings.TrimSpace(text), "#") {
					cur.recipe = append(cur.recipe, text)
				}
				cur.end = i + 1
			}
			continue
		}
		// 継続行をつなぐ
		line := raw
		for strings.HasSuffix(line, `\`) && i+1 < len(lines) {
			i++
			line = strings.TrimSuffix(line, `\`) + " " + lines[i]
		}
		if c := strings.Index(line, "#"); c >= 0 {
			line = line[:c]
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		cur = nil
		head, rest, ok := splitRule(trimmed)
		if !ok {
			continue // 変数の代入、include、条件分岐など
		}
		targets := strings.Fields(head)
		if len(targets) == 0 {
			continue
		}
		var inline string
		if before, after, found := strings.Cut(rest, ";"); found {
			rest, inline = before, strings.TrimSpace(after)
		}
		if strings.Contains(rest, "=") {
			continue // ターゲットごとの変数の代入（target: VAR = x）
		}
		// 順序だけの前提（| の後ろ）も前提として持つ
		rest = strings.Replace(rest, "|", " ", 1)
		if targets[0] == ".PHONY" {
			for _, t := range strings.Fields(rest) {
				phony[t] = true
			}
			continue
		}
		r := &rule{prereqs: strings.Fields(rest), start: lineNo, end: i + 1}
		for _, t := range targets {
			if strings.HasPrefix(t, ".") || !literalName(t) {
				continue // .SUFFIXES などの特別なターゲット、変数やパターンで組み立てた名前
			}
			r.targets = append(r.targets, t)
		}
		if inline != "" {
			r.recipe = append(r.recipe, inline)
		}
		rules = append(rules, r)
		cur = r
	}

	// 同じターゲットが複数の規則に現れたら、前提とレシピを一つのノードにまとめる
	type acc struct {
		node    graph.Node
		data    *graph.MakeTargetData
		prereqs []string
	}
	byName := map[string]*acc{}
	var order []string
	for _, r := range rules {
		for _, t := range r.targets {
			a, ok := byName[t]
			if !ok {
				d := &graph.MakeTargetData{File: rel, Target: t}
				a = &acc{node: graph.Node{ID: graph.MakeTargetID(rel, t), Kind: graph.KindMakeTarget, Name: t, Location: graph.Location{File: rel, StartLine: r.start, EndLine: r.end}, Data: d}, data: d}
				byName[t] = a
				order = append(order, t)
			}
			for _, p := range r.prereqs {
				if literalName(p) && !contains(a.data.Prerequisites, p) {
					a.data.Prerequisites = append(a.data.Prerequisites, p)
				}
			}
			a.data.Recipe = append(a.data.Recipe, r.recipe...)
		}
	}
	for i, t := range order {
		a := byName[t]
		a.data.Phony = phony[t]
		a.data.Default = i == 0
		mf.names[t] = true
		mf.targets = append(mf.targets, a.node)
	}
	for _, t := range order {
		for _, p := range byName[t].data.Prerequisites {
			if mf.names[p] {
				mf.edges = append(mf.edges, graph.Edge{From: graph.MakeTargetID(rel, t), To: graph.MakeTargetID(rel, p), Kind: graph.EdgeNeeds})
			}
		}
	}
	return mf
}

// splitRule は規則の行をターゲットと前提に分ける。代入（=、:=、::=、?=、+=、!=）の行は規則ではない。
func splitRule(line string) (string, string, bool) {
	if f := strings.Fields(line); len(f) > 0 && directives[strings.TrimSuffix(f[0], ":")] && !strings.HasPrefix(strings.TrimPrefix(line, f[0]), ":") {
		return "", "", false
	}
	c := strings.Index(line, ":")
	if c < 0 {
		return "", "", false
	}
	if e := strings.Index(line, "="); e >= 0 && e < c {
		return "", "", false
	}
	rest := line[c+1:]
	switch {
	case strings.HasPrefix(rest, "="), strings.HasPrefix(rest, ":="), strings.HasPrefix(rest, ":::="):
		return "", "", false
	case strings.HasPrefix(rest, ":"):
		rest = rest[1:] // 二重コロンの規則
	}
	return line[:c], rest, true
}

// directives は行の先頭に来る make の指示。規則として読まない。
var directives = map[string]bool{
	"include": true, "-include": true, "sinclude": true, "ifeq": true, "ifneq": true, "ifdef": true, "ifndef": true,
	"else": true, "endif": true, "define": true, "endef": true, "export": true, "unexport": true, "override": true, "vpath": true,
}

// literalName は変数の参照もパターンも含まない名前かを返す。
func literalName(s string) bool {
	return s != "" && !strings.ContainsAny(s, "$%(){}")
}

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}
