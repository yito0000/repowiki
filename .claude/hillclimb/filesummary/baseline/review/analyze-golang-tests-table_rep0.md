# analyze-golang-tests-table（1 回目）

ソース：[internal/analyze/golang/tests/table.go](../../../../../internal/analyze/golang/tests/table.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
This file detects table-driven tests. It finds test functions that range over a literal collection of structs and call t.Run in the loop body, and it records the case count and the source text of each case.
```

判定の理由：detectTable は構造体のコレクションのリテラルを range で回し本体で t.Run を呼ぶ関数を検出し、d.Cases と d.CaseLiterals を記録しており、記述と一致する。

## ブロック 2：正しい

```text
detectTable marks a function as table-driven when a range statement iterates a struct slice, array or map literal and its body calls Run. The literal may be written inline, assigned to a variable in the same function, or held in a package variable of the test files. Cases passed through helper functions are not detected, and the case count is never guessed.
```

判定の理由：インラインのリテラル、同じ関数内の代入、pkgVars の三通りを辿る処理がコードにあり、ヘルパー関数経由のケースを検出しない点も一致する。

## ブロック 3：正しい

```text
pkgTables scans the package's _test.go files for package-level var declarations initialised with composite literals. It returns a map from each variable object to its literal and file. This covers the standard-library style where the table is a package variable.
```

判定の理由：pkgTables は _test.go のファイルだけを対象に、複合リテラルで初期化されたパッケージ変数を集め、types.Object から tableLit(リテラルとファイル)へのマップを返す。

## ブロック 4：正しい

```text
isTableLit accepts a literal only if its type is a slice, array or map whose element is a struct or a pointer to a struct. callsRun walks a loop body and reports whether it contains a call to the testing Run method, using isTestingCall.
```

判定の理由：isTableLit は要素が構造体かそのポインタであるスライス、配列、マップだけを受け入れ、callsRun は isTestingCall で Run の呼び出しを探しており、記述どおりである。

## ブロック 5：正しい

```text
fileSource reads a file's contents through a mutex-guarded cache, so each file is read once. It skips files whose real path is outside the repository root, such as symlinks pointing out, and returns nil for them. Case literals longer than 400 bytes are truncated and end with an ellipsis.
```

判定の理由：fileSource は mutex で守られたキャッシュを使い、ルート外を指すリンクには nil を返すとコメントにあり、読み込みエラー時に nil を返すコードとも合う。400 バイトを超えるケースのリテラルを切り詰めて「…」を付ける点も一致する。

## ブロック 6：正しい

```text
objOf resolves an identifier to its type object by checking definitions first and then uses. detectTable uses it when tracking variables assigned a literal.
```

判定の理由：objOf は info.Defs を先に調べ、なければ info.Uses を返す。detectTable はリテラルを代入された変数の追跡にこれを使っている。

