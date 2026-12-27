# analyze-golang-entry-external（2 回目）

ソース：[internal/analyze/golang/entry/external.go](../../../../../internal/analyze/golang/entry/external.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
external.go records what the repository depends on outside its own packages. It adds external function and type nodes, and endpoints that external packages register on http.DefaultServeMux through import side effects.
```

判定の理由：externals が外部の関数・型のノードを、importRegistrations が import の init による DefaultServeMux への登録のエンドポイントを追加しており、記述どおりである。

## ブロック 2：正しい

```text
externals collects the functions and type names that repository code uses from packages outside the repository. It deduplicates them by ID, attaches the doc comment and signature from the dependency source, and records the version, or marks the package as standard library.
```

判定の理由：リポジトリ外の *types.Func と *types.TypeName を ID で重複排除し、doc、シグネチャ、バージョンまたは標準ライブラリの印を付けている。シグネチャは型情報から作られるが、依存パッケージの宣言を表すものであり、誤りとは言えない。

## ブロック 3：正しい

```text
importRegistrations walks the import graph breadth-first from the repository packages. It targets the directly imported external packages, plus net/http/pprof and expvar when they are reachable transitively. It then scans their init functions for literal http.Handle and HandleFunc calls and creates endpoint nodes that record the import chain.
```

判定の理由：幅優先の import 探索、直接 import と推移的な pprof・expvar の対象化、init 内の Handle/HandleFunc の走査、ImportChain の記録は、いずれもコードと一致する。

## ブロック 4：正しい

```text
literalPattern takes the route pattern from a string literal, or from the right operand of a concatenation such as a prefix variable plus a literal. The variable part is not resolved, so a method prefix in that variable is not recovered.
```

判定の理由：文字列リテラル、または + の右辺のリテラルだけをパターンとして返し、左辺の変数は辿らないため、記述どおりである。

## ブロック 5：正しい

```text
parseDep parses a dependency's Go source files with comments, using the directory recorded for that package. It returns nothing when the package has no directory, and skips files that fail to parse.
```

判定の理由：d が nil か Dir が空なら nil を返し、ParseComments 付きで解析してエラーのファイルは結果に加えないため、記述どおりである。

## ブロック 6：正しい

```text
declDocs maps each function, method, and type declaration to its doc comment. Methods are keyed as receiver type and method name, and a single-spec type declaration may take its doc from the declaration group.
```

判定の理由：関数・メソッド・型の doc を名前ごとに返し、メソッドのキーは「型.名前」で、spec が1つの型宣言では GenDecl の doc を使うため、記述どおりである。

