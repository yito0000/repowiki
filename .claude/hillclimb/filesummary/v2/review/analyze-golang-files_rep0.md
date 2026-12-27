# analyze-golang-files（1 回目）

ソース：[internal/analyze/golang/files.go](../../../../../internal/analyze/golang/files.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 6 ブロック

## ブロック 4：細かい矛盾

```text
generatorName extracts a tool name from the text after 'Code generated'. It skips a leading 'by ', trims quotes and punctuation, and keeps only the last path segment, so values like protoc-gen-go or stringer come out clean.
```

判定の理由：「先頭の 'by ' を読み飛ばす」という主張が不正確で、実際は strings.Index で文字列中の最初の "by " を探し、そこまでをすべて捨てる。通常の "by X" 形式では正しいが、"automatically by foo" のように "by " が先頭にない形では成り立たない。

```go
	if i := strings.Index(text, "by "); i >= 0 {
		text = text[i+3:]
	}
```

## ブロック 1：正しい

```text
This file builds the per-file facts that the Go analyzer stores in the graph. It parses a Go source file's syntax tree and records its build constraint, go:generate directives, generated-code status, and imports.
```

判定の理由：fileData と excludedFileData が、ビルド制約、go:generate、生成コードの情報、import を graph.FileData に記録しており、記述どおりである。

## ブロック 2：正しい

```text
fileData takes an already-parsed AST and fills a graph FileData record. It collects the //go:build line, //go:generate commands with their line numbers, and the import paths, skipping the pseudo-import "C".
```

判定の理由：fileData は解析済みの *ast.File を受け取り、//go:build 行、行番号付きの //go:generate コマンド、"C" を除く import パスを集めており、記述と一致する。

## ブロック 3：正しい

```text
For files that ast.IsGenerated reports as generated, fileData scans header comments before the package clause. It takes the generator tool name from a 'Code generated ... DO NOT EDIT.' line and the origin from 'source:' lines.
```

判定の理由：ast.IsGenerated が真のときだけ package 句より前のコメントを走査し、generatedRe でツール名を、sourceRe で生成元を取り出しており、記述どおりである。

## ブロック 5：正しい

```text
excludedFileData handles files left out of the build. It parses only imports and comments: a file importing "C" is marked as cgo-excluded, and any other file is marked as excluded by build constraints. It still records the build constraint line.
```

判定の理由：ImportsOnly|ParseComments で解析し、"C" を import していれば ExcludedCgo、それ以外は ExcludedBuildConstraints とし、//go:build 行も記録しており、記述どおりである。

## ブロック 6：正しい

```text
If parsing fails in excludedFileData, the function returns the default build-constraint exclusion without further detail. appendUnique is a small helper that appends a string only when it is not already present, which keeps import lists free of duplicates.
```

判定の理由：解析エラー時は ExcludedBuildConstraints を設定済みの d をそのまま返す。appendUnique は値が未登録のときだけ追加し、import 一覧の重複を防いでいる。

