# analyze-golang-tests-table（1 回目）

ソース：[internal/analyze/golang/tests/table.go](../../../../../internal/analyze/golang/tests/table.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
This file detects table-driven tests. It looks for a test function that ranges over a slice, array or map literal of structs (or struct pointers) and calls t.Run in the loop body. It then records the number of cases and the source text of each case.
```

判定の理由：detectTable は、構造体(またはそのポインタ)のスライス・配列・マップのリテラルを range で回し本体で Run を呼ぶ関数を検出し、Cases と CaseLiterals を記録しており、記述と一致する。

## ブロック 2：正しい

```text
The ranged expression may be a literal written directly in the range statement, or an identifier. For an identifier, a literal assigned or declared within the same function is used first. Otherwise the initial value of a package variable from a test file is used.
```

判定の理由：range の対象は CompositeLit か Ident で、Ident では関数内の assigned を先に使い、なければ pkgVars を使うため、記述どおりである。

## ブロック 3：正しい

```text
The package variable lookup collects variables in _test.go files that are initialized with a composite literal, together with the file each literal is written in. It exists to follow the style, common in the standard library, of keeping the table in a package variable.
```

判定の理由：pkgTables は _test.go のファイルの var 宣言のうち複合リテラルで初期化したものを、リテラルとファイルの組で集めており、目的の説明もコメントと一致する。

## ブロック 4：正しい

```text
Tests that pass cases to a helper function are not found by this detection and are not treated as table-driven, so the number of cases is never guessed.
```

判定の理由：range の本体に t.Run の呼び出しがなければ検出されず、ヘルパー関数の中は辿らないため、記述はコードとコメントに一致する。

## ブロック 5：正しい

```text
Only the first qualifying range loop in a function is recorded. Each case's source is cut at 400 bytes and marked with an ellipsis. The cut is made by byte position, so it may split a multi-byte character.
```

判定の理由：d.Table が真になると以後の走査を止めるので最初の該当ループだけが記録される。ケースのソースは s[:maxCaseLiteral] によりバイト位置 400 で切られ「…」が付く。

## ブロック 6：正しい

```text
File contents are read once and kept in a package-level cache guarded by a mutex. A file whose real location is outside the repository root, such as a link pointing outward, is not read and yields nil.
```

判定の理由：fileSource は srcMu で守られた srcCache に読んだ内容を保持し、読み込みに失敗すれば nil を返す。ルート外の実体を読まない点も関数のコメントと repofs.ReadFile の利用に沿っている。

