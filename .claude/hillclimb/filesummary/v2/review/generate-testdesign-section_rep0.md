# generate-testdesign-section（1 回目）

ソース：[internal/generate/testdesign/section.go](../../../../../internal/generate/testdesign/section.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 10 ブロック

## ブロック 2：重い矛盾

```text
Section returns nothing when a package has no test functions. Otherwise it emits a heading, a summary line of test kinds and counts, a table of test functions, a subsection for test doubles, and optionally a subsection for LLM case and branch judgments.
```

判定の理由：代替実装の小節を、任意とされた LLM の小節と対比して常に出力するかのように述べているが、実際は Fakes が 1 件以上返したときだけ出力される。代替実装の型を持たないパッケージという普通の条件で、この主張は成り立たない。

```go
	if fakes := Fakes(g, in.Package.ID); len(fakes) > 0 {
		out = append(out, block.Block{Kind: block.Heading, Level: level + 1, Text: lang.T("テスト用の代替実装")})
```

## ブロック 1：正しい

```text
This file builds the test design section for a package page and supports the design document on testing. The test structure is written as fact, and only the matching of cases and branches is left to LLM judgment.
```

判定の理由：パッケージコメントと Section の実装のとおり、構造は fact として書かれ、ケースと分岐の判断だけが LLM のブロックとして渡される。

## ブロック 3：正しい

```text
TestFuncs and Fakes collect the test function nodes and test double type nodes of a package from the graph, sorted by ID. An external test package whose name ends in _test is treated as belonging to the same package.
```

判定の理由：両関数はグラフのノードを種類とパッケージで絞り込み、_test の接尾辞を除いて比較する。ID 順であることは関数のコメントに書かれている。

## ブロック 4：正しい

```text
Each row of the test table shows the test name linked to its source, its kind, the body functions it calls through test edges, the case count for table tests, whether it calls t.Parallel, and its testdata entries.
```

判定の理由：表の行は、ソースへのリンク付きの名前、種類、EdgeTests の先の関数、d.Table のときのケース数、t.Parallel、testdata からなり、記述と一致する。

## ブロック 5：正しい

```text
Coverage holds statement and covered counts. Percent returns zero when there are no statements. The section adds a coverage line only when coverage was measured with the coverage option.
```

判定の理由：Percent は Statements が 0 なら 0 を返し、カバレッジの段落は in.Coverage が nil でないときだけ追加される。nil でないのは --with-coverage で測った場合とコメントにある。

## ブロック 6：正しい

```text
SectionInput carries the graph, the link helper, the target page and heading level, and the package node. Judgments are keyed by test function ID; when they are nil, as with the no-LLM option, no judgment subsection is written.
```

判定の理由：SectionInput のフィールドとコメントのとおりで、Judgments が nil ならケースと分岐の小節は出力されない。

## ブロック 7：正しい

```text
Each test double is written as one item. It links to the type's source and notes either that it is generated code, with its generator, or the file that defines it. The interfaces it implements are listed sorted and without duplicates.
```

判定の理由：fakeItem は型のソースへのリンクを持つ Item を 1 つ返し、生成コードなら生成元を、そうでなければ定義ファイル名を添える。インターフェースは sort.Strings と slices.Compact で整列と重複除去をしている。

## ブロック 8：正しい

```text
Small helpers format the output: code wraps text in inline code, mdLink builds a Markdown link, codes and kindCounts join lists with the language's separator, and ids extracts node IDs for evidence.
```

判定の理由：code、mdLink、codes、kindCounts、ids の実装はいずれも記述のとおりで、codes と kindCounts は lang.Join で連結する。

## ブロック 9：正しい

```text
The fact helper marks a block as a fact and attaches its evidence IDs, so that structural statements can be traced to graph nodes.
```

判定の理由：fact は Basis に block.Fact を、Evidence に渡された ID を設定しており、記述と一致する。

## ブロック 10：正しい

```text
The Links interface is implemented by the renderer. It supplies relative links between pages, links to source lines, and the language for fixed text, so this package does not depend on the page layout.
```

判定の理由：Links は Page、Source、Lang を持ち、render が実装を渡すとコメントにある。リンクの生成をこのインターフェースに任せている点も記述と一致する。

