# generate-testdesign-section（1 回目）

ソース：[internal/generate/testdesign/section.go](../../../../../internal/generate/testdesign/section.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 11 ブロック

## ブロック 10：細かい矛盾

```text
fakeItem describes one test double with a source link, the file that defines or generated it when the file node is found, and the interfaces it implements. Interface names are qualified by package base name where declaration data is available, then sorted and deduplicated.
```

判定の理由：「生成したファイルを示す」という点が不正確。代替実装が生成コードのファイルにある場合、表示されるのはファイル名ではなく FileData の Generator（生成元の名前）で、ファイル名が出るのは生成コードでない場合だけである。

```go
		if fd, _ := graph.Data[*graph.FileData](fn); fd != nil && fd.Generated {
			text = lang.F("%s（%s の生成コード）", text, fd.Generator)
		} else {
```

## ブロック 1：正しい

```text
This file builds the test design section of a package page. It also provides the helpers that collect a package's test functions and test doubles from the code graph.
```

判定の理由：Section がテスト設計の節を組み立て、TestFuncs と Fakes がグラフからテスト関数と代替実装を集めており、記述どおり。

## ブロック 2：正しい

```text
According to the package comment, the package assembles both the test design section of package pages and the test design document (design/testing.md). Test structure is written as fact, and only the matching of cases against branches is left to LLM judgment. Policy and development methods are written only when documents state them, citing those sections as sources.
```

判定の理由：パッケージコメントの内容（節と design/testing.md の組み立て、事実と LLM の判断の区分、方針の出典）と一致する。

## ブロック 3：正しい

```text
The Links interface supplies relative links to other pages and to source locations, plus the language for fixed wording. Its comment says that render provides the implementation.
```

判定の理由：Links は Page、Source、Lang を持ち、コメントに render が実装を渡すとある。

## ブロック 4：正しい

```text
Coverage holds statement-level coverage for one package as total and covered statement counts. Percent returns the ratio as a percentage, and returns 0 when there are no statements, which avoids dividing by zero.
```

判定の理由：Coverage は Statements と Covered を持ち、Percent は Statements が 0 なら 0 を返す。

## ブロック 5：正しい

```text
SectionInput carries the graph, the links, the page and heading level, and the package node, along with optional LLM judgments and coverage. Per its comments, test functions of the external _test package count as part of the package, nil judgments (--no-llm) are omitted, and nil coverage is omitted.
```

判定の理由：SectionInput のフィールドとコメントの内容に一致する。

## ブロック 6：正しい

```text
TestFuncs and Fakes select test function nodes and test double type nodes respectively. Both treat a declaration from the package or its external _test package as belonging to the package.
```

判定の理由：どちらの関数も d.Package から _test を除いて pkg と比べており、外部テストパッケージの宣言も含める。

## ブロック 7：正しい

```text
Section returns nil when the package has no test functions, and uses heading level 2 when none is given. Otherwise it emits a heading, a count of test functions by kind, the coverage sentence if measured, and one table row per test function.
```

判定の理由：テスト関数がなければ nil を返し、Level が 0 なら 2 とし、見出し、種類ごとの数、カバレッジ、表の行を順に出す。

## ブロック 8：正しい

```text
Each table row links the test function and the production functions it tests, and shows its kind, the case count for table-driven tests, whether it runs in parallel, and its testdata. The test function and the tested functions are recorded as the row's evidence.
```

判定の理由：行のセルの内容と、テスト関数と EdgeTests の先の ID を根拠にする処理が記述と一致する。

## ブロック 9：正しい

```text
After the table, Section adds a subsection for test doubles if any exist. It adds a cases-and-branches subsection only when judgments and a block converter are both supplied and at least one block results.
```

判定の理由：代替実装があるときだけその小節を加え、Judgments と LLMBlock がともに非 nil で judged が空でないときだけケースと分岐の小節を加える。

## ブロック 11：正しい

```text
Small helpers handle formatting: code wraps text in backticks, using a double-backtick form if the text already contains one, and fact marks a block as fact-based with its evidence. ids extracts node IDs, which serve as evidence for the summary of test function counts.
```

判定の理由：code、fact、ids の動作は記述どおりで、ids(funcs) はテスト関数の数の段落の根拠に使われている。

