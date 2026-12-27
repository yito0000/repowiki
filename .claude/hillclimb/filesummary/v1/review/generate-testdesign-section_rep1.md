# generate-testdesign-section（2 回目）

ソース：[internal/generate/testdesign/section.go](../../../../../internal/generate/testdesign/section.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 10 ブロック

## ブロック 1：正しい

```text
This file builds the test design section of a package page. It gathers the package's test functions and test doubles from the code graph and renders them as wiki blocks.
```

判定の理由：Section が TestFuncs と Fakes でグラフからテスト関数と代替実装を集め、block.Block の列にして返すため、記述は正しい。

## ブロック 2：正しい

```text
According to the package comment, the package assembles the test design section of package pages and the test design document (design/testing.md). Test structure is written as fact and only the matching of cases to branches is left to LLM judgment. Policy and development methodology are written only when documents state them, citing that section as the source.
```

判定の理由：パッケージコメントの内容をそのまま述べており、一致している。

## ブロック 3：正しい

```text
`SectionInput` carries the graph, the link builder, the page path and heading level, and the package node. It also carries optional LLM judgments keyed by test function node ID, an `LLMBlock` converter, and optional coverage. Judgments are nil with --no-llm, and coverage is set only when measured with --with-coverage.
```

判定の理由：SectionInput のフィールドとコメント(--no-llm では nil、--with-coverage で測ったカバレッジ)に一致する。

## ブロック 4：正しい

```text
`Links` is the interface through which the section gets relative links to sources and other pages, plus the language of the fixed wording. The renderer supplies the implementation.
```

判定の理由：Links の Page・Source・Lang の各メソッドと、render が実装を渡すというコメントに一致する。

## ブロック 5：正しい

```text
`TestFuncs` and `Fakes` select test function nodes and types marked as test doubles for a package. Both strip the `_test` suffix, so declarations in the external test package count toward the main package.
```

判定の理由：両関数とも strings.TrimSuffix(d.Package, "_test") で比較し、Fakes は TestDouble の型だけを選ぶため、記述は正しい。

## ブロック 6：正しい

```text
`Section` returns nil when the package has no test functions, and a heading level of 0 defaults to 2. It emits counts per test kind, an optional statement coverage sentence, and a table with one row per test function. Each row shows the kind, the called production functions, the case count for table-driven tests, parallel use, and testdata.
```

判定の理由：テスト関数がなければ nil を返し、Level 0 は 2 になり、種類ごとの数・任意のカバレッジ・表の各列もコードどおりである。

## ブロック 7：正しい

```text
After the table, `Section` adds a test doubles subsection if any exist. It adds a cases-and-branches subsection only when judgments and `LLMBlock` are both provided and at least one judged block results.
```

判定の理由：表の後に Fakes があれば小節を加え、Judgments と LLMBlock がともに非 nil で judged が 1 件以上のときだけケースと分岐の小節を加えるため、正しい。

## ブロック 8：正しい

```text
`fakeItem` describes one test double with a source link, the file that defines it or the generator that produced it, and the interfaces it implements. Interface names are qualified by package base name, sorted and deduplicated.
```

判定の理由：fakeItem はソースへのリンク、定義ファイルまたは生成器、実装するインターフェースを書き、名前は path.Base で修飾して整列・重複除去しているため、正しい。

## ブロック 9：正しい

```text
The `fact` helper marks a block as fact-based and attaches the node IDs that support it. The paragraphs, function rows and test double items are built through it, so these structural statements are traceable to the graph.
```

判定の理由：fact は Basis を Fact にして Evidence に ID を付け、段落・テスト関数の行・代替実装の項目はいずれも fact を通して作られるため、正しい。

## ブロック 10：正しい

```text
`Coverage` holds statement-level coverage for one package as total and covered counts. `Percent` returns 0 when there are no statements, which avoids dividing by zero.
```

判定の理由：Coverage は Statements と Covered を持ち、Percent は Statements が 0 のとき 0 を返すため、正しい。

