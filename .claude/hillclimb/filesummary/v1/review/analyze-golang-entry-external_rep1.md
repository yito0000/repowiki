# analyze-golang-entry-external（2 回目）

ソース：[internal/analyze/golang/entry/external.go](../../../../../internal/analyze/golang/entry/external.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
This file handles information that comes from packages outside the repository. It records endpoints that external packages register on net/http's DefaultServeMux when imported, and it creates nodes for the external declarations that repository code references.
```

判定の理由：importRegistrations が外部パッケージの init による DefaultServeMux への登録をエンドポイントにし、externals が参照された外部宣言をノードにしており、記述と一致する。

## ブロック 2：正しい

```text
parseDep parses the source files of an external package, keeping comments. It returns nothing when the dependency is unknown or has no directory, and it silently skips files that fail to parse.
```

判定の理由：parseDep は ParseComments 付きで解析し、Dep が nil か Dir が空なら nil を返す。解析に失敗したファイルは報告せずに飛ばしており、記述どおりである。

## ブロック 3：正しい

```text
importRegistrations examines the external packages that repository packages import directly. It also examines net/http/pprof and expvar when they are reached only transitively. It follows imports breadth-first from the repository packages so that each resulting endpoint can carry the import chain that leads to its source package. It does nothing when no dependency information is available.
```

判定の理由：直接 import した外部パッケージと、到達可能な net/http/pprof と expvar を対象にする。幅優先で parent を記録して ImportChain を作り、Deps が nil なら何もせずに戻るため、記述と一致する。

## ブロック 4：正しい

```text
Only two-argument Handle or HandleFunc calls on the net/http import name, inside a top-level init function, count as registrations. A method prefix in the pattern becomes the endpoint method, and otherwise the method is ANY. The endpoint is marked as registered via import, and a handles edge is added when the handler argument is a plain identifier.
```

判定の理由：レシーバのない init 内で、net/http のローカル名に対する引数2個の Handle/HandleFunc だけを扱う。メソッドの既定値 ANY、ViaImport、識別子のハンドラへの handles エッジも、コードのとおりである。

## ブロック 5：正しい

```text
literalPattern takes the route pattern from a string literal, or from the right-hand literal of a concatenation such as the prefix plus path form in net/http/pprof. The variable part of the concatenation, which determines whether a method is present, is not followed.
```

判定の理由：literalPattern は文字列リテラル、または + 連結の右辺のリテラルを返し、左側の変数部分は辿らない。記述はコードとコメントに一致する。

## ブロック 6：正しい

```text
externals creates a node only for external functions and types that repository code actually uses, excluding unsafe. Each node carries the signature and doc comment. It also records either the module version or, for standard library packages, the Go version and a standard flag. IDs are sorted before nodes are added.
```

判定の理由：externals は Uses にある外部の Func と TypeName だけを対象にし、unsafe を除く。署名、doc、モジュールのバージョンまたは Go のバージョンと Standard を設定し、ID をソートしてから追加しており、記述と一致する。

## ブロック 7：正しい

```text
declDocs collects doc comments for functions, methods and types, keyed by name, with methods keyed as "Type.Name". A type declared alone in its declaration group falls back to the group's comment.
```

判定の理由：declDocs は関数、メソッド（"型.名前"）、型の doc を名前ごとに集める。Specs が1つだけで型自身の doc がないときは GenDecl の doc を使うため、記述どおりである。

