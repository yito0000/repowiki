# analyze-golang-entry-external（1 回目）

ソース：[internal/analyze/golang/entry/external.go](../../../../../internal/analyze/golang/entry/external.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 6 ブロック

## ブロック 3：細かい矛盾

```text
parseDep parses the Go files of an external package from its directory, with comments and without object resolution. It returns nothing when the dependency or its directory is unknown. declDocs then maps each function, method (as type.name) and type declaration to its trimmed doc comment. For a single-spec type declaration it uses the declaration's own doc.
```

判定の理由：単一 spec の型宣言では宣言自体の doc を使うとありますが、コードはまず TypeSpec の doc を使い、それが nil のときだけ GenDecl の doc を使います。括弧付きの type ( ... ) に型が1つだけあり、その型に直接 doc が付いている場合に、この主張は成り立ちません。

```go
					doc := ts.Doc
					if doc == nil && len(dd.Specs) == 1 {
						doc = dd.Doc
					}
```

## ブロック 1：正しい

```text
This file handles dependencies outside the repository. It turns the external functions and types the repository code references into external nodes, and it detects HTTP endpoints that external packages register on the default mux through init functions.
```

判定の理由：externals が参照された外部の関数と型をノードにし、importRegistrations が外部パッケージの init での http.Handle/HandleFunc 登録を検出しており、記述どおりです。

## ブロック 2：正しい

```text
externals scans the type-use information of each repository package. It collects functions and type names whose package is not in the repository and is not unsafe, and it deduplicates them by object ID. For each one it creates an external node with the package, name, signature and doc comment. Version information comes from the dependency list: a non-standard dependency gets its module version, and a standard-library package gets the Go version and a standard flag.
```

判定の理由：TypesInfo.Uses から Func と TypeName を集め、リポジトリ内と unsafe を除いて objID で重複を除いています。バージョンと標準フラグの設定も記述どおりです。

## ブロック 4：正しい

```text
importRegistrations walks the import graph breadth first from the repository packages, visiting imports in sorted order so results are deterministic. It records a parent for each package so it can rebuild the import chain. The target packages are the external packages imported directly, plus the transitively imported net/http/pprof and expvar. The doc comment says these are the packages whose registration on DefaultServeMux is checked.
```

判定の理由：import をソートした幅優先探索、parent の記録による連鎖の復元、直接 import と推移的な net/http/pprof・expvar という対象は、いずれもコードとコメントに一致します。

## ブロック 5：正しい

```text
For each target package, the file's init functions are scanned for Handle or HandleFunc calls on the local net/http import name. Each match becomes an endpoint node marked as registered via import. It records the method (ANY unless the pattern has a method prefix), the path, the import chain and the exposure. If the handler argument is an identifier, a handles edge links the endpoint to that declaration.
```

判定の理由：init 内で net/http のローカル名に対する Handle/HandleFunc を探し、ViaImport、メソッド、パス、ImportChain、Exposure を記録しています。ハンドラが識別子なら handles エッジを張る点も一致します。

## ブロック 6：正しい

```text
literalPattern extracts a route pattern from a string literal. For a concatenation, as in net/http/pprof's prefix plus a literal, it uses only the right-hand literal and does not follow the variable part.
```

判定の理由：連結の場合は右辺 be.Y だけを文字列リテラルとして取り出し、変数の部分は辿らないため、記述どおりです。

