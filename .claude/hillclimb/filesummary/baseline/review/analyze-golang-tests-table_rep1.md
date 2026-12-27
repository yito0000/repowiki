# analyze-golang-tests-table（2 回目）

ソース：[internal/analyze/golang/tests/table.go](../../../../../internal/analyze/golang/tests/table.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 5 ブロック

## ブロック 1：正しい

```text
This file detects table-driven tests. It finds test functions that range over a literal of structs and call t.Run in the loop body. For each one it records the case count and the source text of every case.
```

判定の理由：detectTable は構造体のリテラルを range で回し、本体で t.Run を呼ぶ関数を検出し、d.Cases と d.CaseLiterals にケース数と各ケースのソースを入れるため、記述は正しい(長いケースの切り詰めは省略されているだけ)。

## ブロック 2：正しい

```text
detectTable treats a function as table-driven when a range statement iterates a slice, array or map literal of structs and its body calls t.Run. The literal may be written inline, assigned to a variable in the same function, or held in a package-level variable of the test files. Tables passed to helper functions are not detected, so the case count is never guessed.
```

判定の理由：インラインのリテラル、同じ関数内の代入、pkgVars のパッケージ変数を辿る処理と、isTableLit と callsRun の条件がコードと一致する。ヘルパー関数に渡すテーブルは検出されない。

## ブロック 3：正しい

```text
pkgTables scans only _test.go files for package-level var declarations initialised with composite literals. It maps each variable's object to the literal and its file. This supports the common standard-library style of keeping the table in a package variable.
```

判定の理由：pkgTables は _test.go 以外を飛ばし、var 宣言のうち複合リテラルで初期化された変数のオブジェクトを、リテラルとファイルの組に対応付けており、記述どおりである。

## ブロック 4：正しい

```text
isTableLit uses type information to accept only slices, arrays or maps whose element is a struct or a pointer to a struct. callsRun walks a loop body looking for a testing Run call through isTestingCall. objOf resolves an identifier to its definition or, failing that, its use.
```

判定の理由：isTableLit の要素型の判定(構造体またはそのポインタ)、callsRun による isTestingCall の利用、objOf の Defs から Uses への順序は、いずれもコードと一致する。

## ブロック 5：正しい

```text
fileSource reads a file's contents through a mutex-guarded cache so each file is read once. Files whose real path lies outside the repository root, such as links pointing outward, are not read and yield nil. Each case literal stored is truncated to 400 bytes with an ellipsis.
```

判定の理由：fileSource は mutex で守られたキャッシュを使い、読めないファイルやルート外のファイルには nil を返す。ケースのリテラルは 400 バイトを上限とし、超えた分を切って「…」を付けるため、記述は上限の説明として正しい。

