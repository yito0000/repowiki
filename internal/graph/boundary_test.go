package graph

import (
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// layers は internal/ の直下のディレクトリ（層）と、それぞれの層が import してよいほかの層である。同じ層の中の import は許す。
// 上から pipeline、output、generate、analyze、graph、platform と並び、上の層から下の層へだけ依存する。
// pipeline は generate と check の手順で、工程を順に呼ぶので、ほかのすべての層を使う。
// platform は外部との接続で、どの層からも使ってよく、platform 自身はほかの層に依存しない。
//
// analyze と generate は互いに依存しない。要約、生成、出力は解析の結果を構造グラフを通してだけ受け取り、解析器の内部の型を直接見ない。
// こうしておけば、解析器を足すときに構造グラフへの変換だけを書けば済む。
// 型情報や構文木が要る抽出は解析器の側で済ませ、結果をノードと属性としてグラフに入れる。
var layers = map[string][]string{
	"pipeline": {"output", "generate", "analyze", "graph", "platform"},
	"output":   {"generate", "graph", "platform"},
	"generate": {"graph", "platform"},
	"analyze":  {"graph", "platform"},
	"graph":    {"platform"},
	"platform": {},
}

// allowedImports は、層の規則の例外として認めた import である。足すときは、規則のとおりに書けない理由を書く。
var allowedImports = map[string]string{
	"internal/output/render -> internal/analyze/sql":      "DB 設計の出典（sql.Source）を、ページの組み立てに渡す",
	"internal/generate/designdoc -> internal/analyze/sql": "DB 設計の出典（sql.Source）から、表の定義を分けるかを決める",
	"internal/generate/designdoc -> internal/analyze/ci":  "CI の run の行を、ビルドの手順のコマンドに分ける（ci.ParseCommands）",
}

func TestLayerBoundary(t *testing.T) {
	const module = "github.com/yito0000/repowiki/"
	root := filepath.Join("..", "..")
	seen := map[string]bool{}
	unknown := map[string]bool{}
	var violations []string
	err := filepath.WalkDir(filepath.Join(root, "internal"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, filepath.Dir(path))
		pkg := filepath.ToSlash(rel)
		from := layerOf(pkg)
		allowed, ok := layers[from]
		if !ok {
			unknown[from] = true
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			if !strings.HasPrefix(p, module+"internal/") {
				continue
			}
			p = strings.TrimPrefix(p, module)
			to := layerOf(p)
			if to == from || slices.Contains(allowed, to) {
				continue
			}
			edge := pkg + " -> " + p
			if _, ok := allowedImports[edge]; ok {
				seen[edge] = true
				continue
			}
			violations = append(violations, filepath.ToSlash(path)+": "+edge)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range slices.Sorted(maps.Keys(unknown)) {
		t.Errorf("internal/%s は層の表にない（layers に足し、import してよい層を書く）", l)
	}
	sort.Strings(violations)
	for _, v := range violations {
		t.Errorf("層の規則に反する import がある（下の層へ移すか、allowedImports に理由を書く）: %s", v)
	}
	for edge := range allowedImports {
		if !seen[edge] {
			t.Errorf("allowedImports の例外がもう使われていない。消す: %s", edge)
		}
	}
}

// layerOf は、internal/ の下のパッケージのパスから層を返す。
func layerOf(pkg string) string {
	layer, _, _ := strings.Cut(strings.TrimPrefix(pkg, "internal/"), "/")
	return layer
}
