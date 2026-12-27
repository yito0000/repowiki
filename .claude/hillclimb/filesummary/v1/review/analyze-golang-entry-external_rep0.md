# analyze-golang-entry-external（1 回目）

ソース：[internal/analyze/golang/entry/external.go](../../../../../internal/analyze/golang/entry/external.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 8 ブロック

## ブロック 1：正しい

```text
This file handles dependencies outside the repository in two ways. It records endpoints that imported packages register on net/http's DefaultServeMux from their init functions, and it creates nodes for the external functions and types that repository code references.
```

判定の理由：importRegistrations が init での DefaultServeMux への登録をエンドポイントにし、externals が参照された外部の関数と型をノードにしており、記述と一致する。

## ブロック 2：正しい

```text
parseDep parses the Go files of an external package with comments, using the directory and file list held in the dependency information. It returns nothing when the package is unknown or has no directory, and it silently skips files that fail to parse.
```

判定の理由：parseDep は Deps の Dir と GoFiles を使ってコメント付きで解析し、d が nil か Dir が空なら nil を返し、解析エラーのファイルは黙って除外する。

## ブロック 3：正しい

```text
importRegistrations turns DefaultServeMux registrations made in the init of directly imported external packages, and of transitively imported net/http/pprof and expvar, into endpoints marked as registered via import.
```

判定の理由：対象は直接 import した外部パッケージと、推移的に到達した net/http/pprof と expvar で、ViaImport: true のエンドポイントが作られる。

## ブロック 4：正しい

```text
It walks imports breadth-first from the repository packages, visiting each dependency's imports in sorted order. The parent links recorded along the way give each endpoint the import chain that led to its source package. Nothing happens if no dependency information is supplied.
```

判定の理由：リポジトリのパッケージを起点に、ソートした import を幅優先で辿り、parent から ImportChain を作る。Deps が nil なら何もせずに戻る。

## ブロック 5：正しい

```text
Detection is syntactic. Only two-argument Handle or HandleFunc calls on the file's net/http import name inside a top-level init are matched. A leading method in the pattern is split off, otherwise the method is ANY. A handles edge is added only when the handler argument is a plain identifier.
```

判定の理由：引数が 2 個の Handle/HandleFunc、net/http のローカル名、レシーバのない init という条件、メソッドの分離と既定値 ANY、識別子のときだけの handles エッジは、いずれもコードどおり。

## ブロック 6：正しい

```text
literalPattern returns the literal part of a route pattern, taken either from a string literal or from the right side of a concatenation such as net/http/pprof's prefix+"/debug/pprof/". The variable part, which may carry the method, is not followed.
```

判定の理由：literalPattern は加算式なら右辺 (be.Y) を取り、文字列リテラルを Unquote して返す。左辺の変数は辿らない。

## ブロック 7：正しい

```text
externals creates nodes only for external declarations that repository code actually references, limited to functions and types and excluding unsafe. Each node carries the signature and doc comment, plus a version: the module version for non-standard dependencies, or the Go version with a standard flag for the standard library.
```

判定の理由：TypesInfo.Uses のうち外部の Func と TypeName だけを対象とし、unsafe を除外する。シグネチャと doc を持たせ、非標準ならモジュールの版、標準なら GoVersion と Standard を設定する。

## ブロック 8：正しい

```text
declDocs collects the doc comments of functions, methods (keyed as Type.Name) and types. For a type declaration with a single spec, the comment on the enclosing declaration is used when the spec has none.
```

判定の理由：関数、メソッド（型.名前）、型の doc を集め、spec が 1 つで spec 自身の doc がない場合は GenDecl の doc を使う。

