# analyze-golang-entry-external（1 回目）

ソース：[internal/analyze/golang/entry/external.go](../../../../../internal/analyze/golang/entry/external.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
external.go finds HTTP endpoints that are registered outside the repository's own code. It looks at packages the repository imports directly, plus net/http/pprof and expvar when they are reached transitively, and records their DefaultServeMux registrations. It also creates nodes for the external functions and types the repository uses.
```

判定の理由：importRegistrations が直接 import の外部パッケージと推移的な net/http/pprof・expvar の登録を記録し、externals が参照された外部の関数と型をノードにしており、記述どおりである。

## ブロック 2：正しい

```text
importRegistrations walks the import graph breadth-first from the repository packages. It collects the directly imported external packages and the transitive net/http/pprof and expvar packages, then scans their init functions for Handle and HandleFunc calls on net/http. Each literal pattern becomes an endpoint node with ViaImport set, and a handles edge goes to the named handler when one is given.
```

判定の理由：幅優先の探索、対象パッケージの収集、init 内の Handle/HandleFunc の走査、ViaImport: true の設定、識別子のハンドラへの handles エッジの追加は、いずれもコードと一致する。

## ブロック 3：正しい

```text
The transitive registrars net/http/pprof and expvar are listed in a package variable. They are included only when they appear in the import graph, because their init functions register handlers on the default mux as a side effect of being imported.
```

判定の理由：transitiveRegistrars はパッケージ変数で、parent に存在する(import グラフに現れる)場合だけ targets に加えられる。

## ブロック 4：正しい

```text
literalPattern accepts a plain string literal, or a concatenation whose right operand is a literal such as prefix+"/debug/pprof/". It returns only the literal part and does not try to resolve the variable part, such as the method prefix.
```

判定の理由：literalPattern は文字列リテラル、または + の右オペランドがリテラルの連結を受け付け、リテラル部分だけを返す。変数部分は辿らない。

## ブロック 5：正しい

```text
externals gathers the functions and type names that repository code uses from packages outside the repository. Each one becomes an external node with its package, name, doc comment, signature, and version. Standard-library packages are marked as standard and take the Go toolchain version.
```

判定の理由：externals はリポジトリ外の *types.Func と *types.TypeName を集め、パッケージ・名前・doc・シグネチャ・バージョンを設定する。標準ライブラリには GoVersion と Standard=true を設定する。

## ブロック 6：正しい

```text
declDocs maps each function or type declared in a dependency's files to its doc comment. Methods are keyed as receiver type plus method name, which is how externals looks up the documentation for each external object.
```

判定の理由：declDocs は関数と型の doc コメントを名前ごとに返し、メソッドは「型.名前」をキーにする。externals は docs[pkg][name] で同じ形の名前を引く。

## ブロック 7：正しい

```text
parseDep parses the Go files of a dependency with comments kept. It returns nothing when the dependency is unknown or has no source directory, and it skips any file that fails to parse.
```

判定の理由：parseDep は ParseComments 付きで解析し、依存が nil または Dir が空なら nil を返し、解析に失敗したファイルは結果に加えない。

