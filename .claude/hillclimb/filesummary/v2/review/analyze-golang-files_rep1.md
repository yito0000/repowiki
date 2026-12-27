# analyze-golang-files（2 回目）

ソース：[internal/analyze/golang/files.go](../../../../../internal/analyze/golang/files.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
This file holds small helpers that turn a parsed Go source file into the file attributes stored in the graph. It records build constraints, go:generate directives, generated-file markers, and the list of imports.
```

判定の理由：fileData などの関数が、ビルド制約、go:generate、生成ファイルの情報、import 一覧を graph.FileData に記録しており、記述どおりである。

## ブロック 2：正しい

```text
fileData builds a FileData from a full syntax tree. It reads the //go:build line, the //go:generate directives, and the imports, de-duplicated in order, and it marks files as generated when ast.IsGenerated reports them.
```

判定の理由：fileData は //go:build と //go:generate を読み、import を appendUnique で出現順に重複なく追加し、ast.IsGenerated が真なら Generated を true にする。

## ブロック 3：正しい

```text
For generated files, the generator name and the source references are taken from the header comments above the package clause. The generator name comes from the "Code generated ... DO NOT EDIT." line, and each "source:" line adds a path to GeneratedFrom.
```

判定の理由：生成ファイルでは package 句より後のコメントで走査を打ち切り、generatedRe から生成ツール名を、sourceRe に一致した各行から GeneratedFrom を得ており、記述と一致する。

## ブロック 4：正しい

```text
generatorName extracts the tool name from the text inside a "Code generated ... DO NOT EDIT." comment. It keeps the word after "by", drops quotes and trailing punctuation, and strips any directory prefix, so a path like protoc-gen-go is reduced to its base name.
```

判定の理由：generatorName は "by " の後の最初の語を取り、引用符と末尾の句読点を除き、最後のスラッシュまたはバックスラッシュより前を削る。protoc-gen-go はパスの例として不自然だが、結果がベース名になる点は正しい。

## ブロック 5：正しい

```text
excludedFileData handles files that the build left out. It parses only the imports and the build constraint. A file that imports "C" is marked as cgo-excluded; any other excluded file is marked as excluded by build constraints. If parsing fails, the default build-constraint reason is kept.
```

判定の理由：ImportsOnly|ParseComments で解析し、"C" の import があれば ExcludedCgo、なければ ExcludedBuildConstraints とする。解析に失敗した場合も初期値の ExcludedBuildConstraints のまま返す。

## ブロック 6：正しい

```text
The generatedRe and sourceRe regular expressions match the standard generated-code header and the "source:" annotation. The pattern for go:generate directives is matched by a string prefix check instead of a regex.
```

判定の理由：generatedRe は標準の生成コードヘッダーに、sourceRe は source: の注記に一致する。go:generate は正規表現ではなく strings.CutPrefix による接頭辞の判定で検出している。

