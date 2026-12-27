# analyze-golang-tests-table（2 回目）

ソース：[internal/analyze/golang/tests/table.go](../../../../../internal/analyze/golang/tests/table.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
This file detects table-driven tests. For a test function, it records whether the function uses a table, how many cases the table has, and the source text of each case.
```

判定の理由：detectTable が d.Table、d.Cases、d.CaseLiterals を設定しており、記述どおりです。

## ブロック 2：正しい

```text
A test counts as table-driven when it ranges over a slice, array or map literal whose elements are structs or struct pointers, and the loop body calls t.Run. Only the first matching loop is used.
```

判定の理由：isTableLit と callsRun の条件に一致し、d.Table が真になった後は走査を打ち切るため、最初に一致したループだけが使われます。

## ブロック 3：正しい

```text
When the loop ranges over a variable, the literal is looked up first among assignments and declarations inside the same function. If none is found there, the initial values of package variables in test files are used.
```

判定の理由：まず関数内の代入と宣言から集めた assigned を引き、見つからない場合だけ _test.go のパッケージ変数 pkgVars を使うので、記述どおりです。

## ブロック 4：正しい

```text
Package variables are collected to follow a style common in the standard library, where the table is placed in a package-level variable.
```

判定の理由：pkgTables のコメントと実装が、パッケージ変数に置いたテーブルを辿るという目的を裏付けています。

## ブロック 5：正しい

```text
Tests that pass cases to a helper function are not found here and are not treated as table-driven, so the number of cases is never guessed.
```

判定の理由：関数本体の range と、その中の t.Run の呼び出しだけを調べるため、ケースをヘルパーに渡して回す書き方は検出されません。detectTable のコメントとも一致します。

## ブロック 6：正しい

```text
Each case's source text is cut at 400 bytes and marked with an ellipsis when it is longer.
```

判定の理由：maxCaseLiteral は 400 バイトで、超えた場合は s[:maxCaseLiteral] に「…」を付けており、記述どおりです。

## ブロック 7：正しい

```text
File contents are read once and kept in a mutex-protected cache keyed by file name. A file whose real location is outside the repository root, such as through a link pointing outward, is not read and yields nil.
```

判定の理由：fileSource は srcMu で保護した srcCache をファイル名で引き、読めた内容を保持します。ルート外を指すリンクを読まずに nil を返すことは、コメントと repofs.ReadFile のエラー時の処理から裏付けられます。

