# analyze-golang-tests-table（1 回目）

ソース：[internal/analyze/golang/tests/table.go](../../../../../internal/analyze/golang/tests/table.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 4 ブロック

## ブロック 1：正しい

```text
This file holds the table-driven test detection helpers. It recognizes tests that range over a slice, array, or map of structs and call t.Run in the loop body, and records the case count and each case's source literal.
```

判定の理由：detectTable、isTableLit、callsRun の処理と一致する。構造体のスライス・配列・マップを range で回し本体で t.Run を呼ぶテストを検出し、ケース数と各ケースのソースを記録している。

## ブロック 2：正しい

```text
detectTable collects literals assigned in the test function and the package-level test variables, then follows a range statement over a composite literal or identifier. A match requires a table-shaped literal and a t.Run call in the body. Helper functions that receive cases are deliberately not treated as tables, so the case count is not guessed.
```

判定の理由：関数内の代入と、引数 pkgVars で渡されるパッケージ変数のリテラルを使い、range の対象が複合リテラルか識別子の場合に辿る。isTableLit と callsRun の両方が条件で、ヘルパー関数に渡す書き方を対象外とする点もコメントとコードに合う。

## ブロック 3：正しい

```text
pkgTables gathers package-level variables initialized with composite literals from _test.go files, so tables declared as package variables can be followed. Each case's source text is truncated to 400 bytes with an ellipsis when longer.
```

判定の理由：pkgTables は _test.go のパッケージ変数のうち複合リテラルで初期化したものを集める。ケースのソースは detectTable で maxCaseLiteral(400 バイト)を超えると切り詰められ「…」が付く。

## ブロック 4：正しい

```text
fileSource reads a file's contents relative to the repository root and caches the result under a mutex so each file is read once. Files whose real path lies outside the root, such as symlinks pointing elsewhere, are not read and yield nil.
```

判定の理由：fileSource は root からの相対パスで repofs.ReadFile を呼び、成功した結果を srcMu の下で srcCache に保存する。ルート外を指すリンクを読まず nil を返す点は関数のコメントに明記され、エラー時に nil を返すコードとも整合する。

