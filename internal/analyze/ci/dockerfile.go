package ci

import (
	"path"
	"strconv"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
)

// isDockerfile は Dockerfile とみなすファイル名かを返す（Dockerfile、Dockerfile.<名前>、<名前>.Dockerfile）。
// dockerfile.go のようなソースは除くため、Dockerfile.<名前> は大文字の D で始まるものだけにし、ソースや文書の拡張子は除く。
func isDockerfile(name string) bool {
	l := strings.ToLower(name)
	switch path.Ext(l) {
	case ".go", ".md", ".txt", ".json", ".yaml", ".yml", ".sh", ".bak", ".orig":
		return false
	}
	return l == "dockerfile" || strings.HasPrefix(name, "Dockerfile.") || strings.HasSuffix(l, ".dockerfile")
}

// dockerfile は一つの Dockerfile から読んだステージ。
type dockerfile struct {
	rel    string
	stages []graph.Node
	edges  []graph.Edge
	// byName はステージの名前（名前のないステージは番号）からノード ID を引く。
	byName map[string]string
	// final は最後のステージのノード ID。
	final string
}

// parseDockerfile は Dockerfile を行単位で読み、FROM、COPY --from、ENTRYPOINT、CMD、EXPOSE を取り出す。
// ARG の展開とビルドの実行はしない。
func parseDockerfile(rel string, data []byte) *dockerfile {
	df := &dockerfile{rel: rel, byName: map[string]string{}}
	type stage struct {
		node graph.Node
		data *graph.DockerStageData
	}
	var stages []*stage
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		start := i + 1
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		for strings.HasSuffix(line, `\`) && i+1 < len(lines) {
			i++
			next := strings.TrimSpace(lines[i])
			if strings.HasPrefix(next, "#") {
				continue
			}
			line = strings.TrimSuffix(line, `\`) + " " + next
		}
		instr, args, _ := strings.Cut(line, " ")
		args = strings.TrimSpace(args)
		var cur *stage
		if len(stages) > 0 {
			cur = stages[len(stages)-1]
		}
		switch strings.ToUpper(instr) {
		case "FROM":
			f := dropFlags(strings.Fields(args))
			if len(f) == 0 {
				continue
			}
			d := &graph.DockerStageData{File: rel, Index: len(stages), Base: f[0]}
			if len(f) >= 3 && strings.EqualFold(f[1], "AS") {
				d.Name = f[2]
			}
			key := d.Name
			if key == "" {
				key = strconv.Itoa(d.Index)
			}
			name := key
			id := graph.DockerStageID(rel, key)
			stages = append(stages, &stage{node: graph.Node{ID: id, Kind: graph.KindDockerStage, Name: name, Location: graph.Location{File: rel, StartLine: start, EndLine: i + 1}, Data: d}, data: d})
			df.byName[key] = id
			if d.Name != "" {
				// 番号でも参照できる（COPY --from=0）
				df.byName[strconv.Itoa(d.Index)] = id
			}
		case "COPY", "ADD":
			if cur == nil {
				continue
			}
			f := strings.Fields(args)
			from := ""
			var rest []string
			for _, a := range f {
				if v, ok := strings.CutPrefix(a, "--from="); ok {
					from = v
					continue
				}
				if strings.HasPrefix(a, "--") {
					continue
				}
				rest = append(rest, a)
			}
			if from != "" {
				cur.data.CopyFrom = append(cur.data.CopyFrom, from)
				if len(rest) >= 2 {
					cur.data.Artifacts = append(cur.data.Artifacts, artifactPath(rest))
				}
			}
		case "ENTRYPOINT":
			if cur != nil {
				cur.data.Entrypoint = args
			}
		case "CMD":
			if cur != nil {
				cur.data.Cmd = args
			}
		case "EXPOSE":
			if cur != nil {
				cur.data.Expose = append(cur.data.Expose, strings.Fields(args)...)
			}
		}
		if cur != nil && strings.ToUpper(instr) != "FROM" {
			cur.node.Location.EndLine = i + 1
		}
	}
	for i, s := range stages {
		s.data.Final = i == len(stages)-1
		df.stages = append(df.stages, s.node)
	}
	if len(stages) > 0 {
		df.final = stages[len(stages)-1].node.ID
	}
	// 別のステージを土台にするか、別のステージから取り込む辺
	for _, s := range stages {
		var refs []string
		refs = append(refs, s.data.Base)
		refs = append(refs, s.data.CopyFrom...)
		for _, r := range refs {
			if to, ok := df.byName[r]; ok && to != s.node.ID {
				df.edges = append(df.edges, graph.Edge{From: s.node.ID, To: to, Kind: graph.EdgeBuilds})
			}
		}
	}
	return df
}

// dropFlags は FROM の --platform などのフラグを除く。
func dropFlags(f []string) []string {
	var out []string
	for _, a := range f {
		if strings.HasPrefix(a, "--") {
			continue
		}
		out = append(out, a)
	}
	return out
}

// artifactPath は COPY の取り込み先のパスを返す。取り込み先がディレクトリ（/ で終わる）で元が一つなら、元のファイル名をつなぐ。
func artifactPath(args []string) string {
	dst := args[len(args)-1]
	if strings.HasSuffix(dst, "/") && len(args) == 2 {
		return dst + path.Base(args[0])
	}
	return dst
}
