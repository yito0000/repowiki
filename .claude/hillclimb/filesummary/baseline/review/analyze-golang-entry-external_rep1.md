# analyze-golang-entry-external（2 回目）

ソース：[internal/analyze/golang/entry/external.go](../../../../../internal/analyze/golang/entry/external.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 2・確かめられない 0・全 6 ブロック

## ブロック 3：細かい矛盾

```text
importRegistrations walks the import graph breadth-first from the repository packages. It selects the external packages imported directly, plus net/http/pprof and expvar when they are imported transitively. It scans each selected package's init functions for Handle and HandleFunc calls on net/http, using the local import name. Each call becomes an endpoint node marked as registered via import. The node records the import chain and exposure, and it gets a handles edge to the handler when the handler is a plain identifier.
```

判定の理由：「Each call becomes an endpoint node」が誤り。パターンが文字列リテラル(または右辺がリテラルの連結)でない場合、たとえば定数や変数で渡された場合は、literalPattern が false を返し、その呼び出しはノードにならず飛ばされる。通常のリテラルのパターンでは記述どおりである。

```go
					pattern, ok := literalPattern(call.Args[0])
					if !ok {
						return true
					}
```

## ブロック 6：細かい矛盾

```text
declDocs maps declaration names in parsed files to their doc comments. Methods are keyed as "Type.Name". A type declared alone in a group uses the group's doc comment.
```

判定の理由：「単独で宣言された型はグループの doc コメントを使う」は、型自身に doc コメントがない場合にだけ正しい。括弧付きの type 宣言の中に型が1つだけあり、その型に自身の doc が付いている場合は、グループではなく型自身の doc が使われる。

```go
					doc := ts.Doc
					if doc == nil && len(dd.Specs) == 1 {
						doc = dd.Doc
					}
```

## ブロック 1：正しい

```text
This file handles dependencies outside the repository. It turns referenced external functions and types into external nodes, and it finds HTTP endpoints that external packages register on the default mux through their init functions.
```

判定の理由：externals が参照された外部の関数と型をノードにし、importRegistrations が外部パッケージの init による DefaultServeMux への登録をエンドポイントにしており、記述はコードと一致する。

## ブロック 2：正しい

```text
parseDep parses the Go source files of one external package, keeping comments. It looks the package up in the input's dependency map. It returns nothing if the package is unknown or has no directory, and it skips files that fail to parse.
```

判定の理由：x.in.Deps を引き、nil または Dir が空なら nil を返し、コメント付きで解析して、エラーになったファイルは飛ばすので、記述どおりである。

## ブロック 4：正しい

```text
literalPattern extracts the string literal used as a route pattern. For a concatenation it uses only the right-hand literal, as in the pprof prefix plus path case. A method prefix such as "GET /x" is split off in the caller, and the method defaults to ANY.
```

判定の理由：連結では右辺 be.Y のリテラルだけを使い、メソッドの分離と既定値 ANY は呼び出し元の importRegistrations が行うので、記述どおりである。

## ブロック 5：正しい

```text
externals collects the functions and type names from other packages that the repository's code uses, ignoring unsafe and packages inside the repository. It creates one external node per declaration, with its signature and doc comment. It sets a version for third-party modules. For standard library packages it uses the Go version and marks them as standard.
```

判定の理由：Uses から Func と TypeName だけを集め、unsafe とリポジトリ内を除外し、署名と doc を付ける。標準でない依存には dep.Version、標準ライブラリには GoVersion と Standard=true を設定しており、記述と一致する。

