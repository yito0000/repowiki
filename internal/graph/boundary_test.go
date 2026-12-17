package graph

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// 要約、生成、検査は解析の結果を構造グラフを通してだけ受け取り、解析器の内部の型を直接見ない。
// こうしておけば、解析器を足すときに構造グラフへの変換だけを書けば済む。
// 型情報や構文木が要る抽出は解析器の側で済ませ、結果をノードと属性としてグラフに入れる。
//
// allowedAnalyzeImports は、この境界の例外として認めた import である。足すときは、グラフに入れられない理由を書く。
var allowedAnalyzeImports = map[string]string{
	"internal/output/render -> internal/analyze/sql":      "DB 設計の出典（sql.Source）を、ページの組み立てに渡す",
	"internal/generate/designdoc -> internal/analyze/sql": "DB 設計の出典（sql.Source）から、表の定義を分けるかを決める",
	"internal/generate/designdoc -> internal/analyze/ci":  "CI の run の行を、ビルドの手順のコマンドに分ける（ci.ParseCommands）",
}

func TestAnalyzerBoundary(t *testing.T) {
	const module = "github.com/yito0000/repowiki/"
	root := filepath.Join("..", "..")
	seen := map[string]bool{}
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
		if pkg == "internal/analyze" || strings.HasPrefix(pkg, "internal/analyze/") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			if !strings.HasPrefix(p, module+"internal/analyze") {
				continue
			}
			edge := pkg + " -> " + strings.TrimPrefix(p, module)
			if _, ok := allowedAnalyzeImports[edge]; ok {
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
	sort.Strings(violations)
	for _, v := range violations {
		t.Errorf("解析器の内部を直接 import している（構造グラフを通すか、allowedAnalyzeImports に理由を書く）: %s", v)
	}
	for edge := range allowedAnalyzeImports {
		if !seen[edge] {
			t.Errorf("allowedAnalyzeImports の例外がもう使われていない。消す: %s", edge)
		}
	}
}
