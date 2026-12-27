# analyze-golang-files（1 回目）

ソース：[internal/analyze/golang/files.go](../../../../../internal/analyze/golang/files.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 5 ブロック

## ブロック 1：正しい

```text
This file turns Go source files into per-file attributes for the graph. It covers files that were built and files that the build excluded. The results are stored as graph file data.
```

判定の理由：fileData は構文木から、excludedFileData はビルド除外ファイルから、いずれも *graph.FileData を作って返しており、記述どおりです。

## ブロック 2：正しい

```text
fileData reads a parsed syntax tree and records the file path and whether it is a test file. It records the //go:build constraint when the line appears before the package clause. It also collects every //go:generate command with its line number, and the deduplicated import paths, skipping "C".
```

判定の理由：パスとテスト区分、package 句より前の //go:build、行番号付きの //go:generate、"C" を除いた重複なしの import の記録は、すべてコードと一致します。

## ブロック 3：正しい

```text
For generated files, detected with ast.IsGenerated, fileData scans only the comments before the package clause. It reads the generator name from the "Code generated ... DO NOT EDIT." line and collects "source:" annotations as the generated-from list. Only the first generator name found is kept.
```

判定の理由：ast.IsGenerated が真のとき package 句より後のコメントで走査を打ち切り、d.Generator が空の場合だけ生成器名を設定し、source: の値を GeneratedFrom に追加するため、記述どおりです。

## ブロック 4：正しい

```text
generatorName extracts the tool name from the text of a generated-code header. It drops a leading "by", strips quotes and trailing punctuation, takes the first word, and removes any directory prefix. For example, a stringer command gives stringer, and protoc-gen-go stays as is.
```

判定の理由："by " の除去、引用符と末尾の句読点の除去、先頭語の取得、ディレクトリ部分の除去はコードと一致し、stringer と protoc-gen-go の例も正しい結果です。

## ブロック 5：正しい

```text
excludedFileData handles files left out of the build. It parses only imports and comments. The file is marked as excluded by cgo if it imports "C", and by build constraints otherwise. It also records the build constraint. If parsing fails, it returns the default build-constraint exclusion.
```

判定の理由：ImportsOnly|ParseComments で解析し、"C" の import があれば cgo、それ以外と解析失敗時は ExcludedBuildConstraints とし、ビルド制約も記録するため、記述どおりです。

