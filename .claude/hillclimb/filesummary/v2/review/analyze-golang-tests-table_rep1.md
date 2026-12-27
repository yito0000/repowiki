# analyze-golang-tests-table（2 回目）

ソース：[internal/analyze/golang/tests/table.go](../../../../../internal/analyze/golang/tests/table.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 5 ブロック

## ブロック 1：重い矛盾

```text
This file holds the table-driven test detection helpers. It finds struct, array, or map literals that a test function ranges over and calls t.Run on, and records the case count and case source for each such test.
```

判定の理由：「struct, array, or map literals」を range の対象として見つけるという記述が誤り。isTableLit が受け付けるのは構造体（かそのポインタ）を要素に持つスライス、配列、マップのリテラルで、構造体リテラル自体は default で false になる。最も一般的なスライスのテーブル（[]struct{...}）という通常の場合で、記述と実際の対象が食い違う。

```go
	switch u := t.Underlying().(type) {
	case *types.Slice:
		elem = u.Elem()
	case *types.Array:
		elem = u.Elem()
	case *types.Map:
		elem = u.Elem()
	default:
		return false
	}
```

## ブロック 2：正しい

```text
detectTable first collects literals assigned to local variables in the test function, then inspects each range statement. When the ranged value is a table literal and the loop body calls t.Run, it marks the test as a table test and stores the element count and each element's source text.
```

判定の理由：detectTable は最初の ast.Inspect でローカル変数に代入されたリテラルを集め、次の走査で range 文を調べ、isTableLit と callsRun を満たせば Table、Cases、CaseLiterals を設定しており、記述どおり。

## ブロック 3：正しい

```text
Table literals can also be package-level variables in _test.go files. pkgTables gathers these, and detectTable falls back to them when a ranged identifier is not assigned locally. This covers the common standard-library style of declaring a test table as a package variable.
```

判定の理由：pkgTables は _test.go のパッケージ変数のうちリテラルで初期化したものを集め、detectTable は assigned に見つからない場合に pkgVars を使う。標準ライブラリに多い書き方という点もコメントと一致する。

## ブロック 4：正しい

```text
Cases passed to helper functions are not detected, so the number of cases is never guessed for such tests. Each case literal is cut to a fixed maximum length, with an ellipsis appended when truncated, to keep stored data bounded.
```

判定の理由：ヘルパー関数にケースを渡す書き方は検出されずケース数を推測しない。各ケースのソースは maxCaseLiteral（400 バイト）を超えると切り詰められ「…」が付くので、記述どおり。

## ブロック 5：正しい

```text
fileSource reads a source file relative to the repository root and caches the bytes under a mutex, so each file is read once. Files whose real path lies outside the root, such as symbolic links pointing elsewhere, are not read and yield nil.
```

判定の理由：fileSource は root からの相対パスで repofs.ReadFile を呼び、読めた内容を mutex の下でキャッシュする。ルートの外に実体があるファイルを読まず nil を返す点も、コメントとエラー時に nil を返すコードに沿っている。

