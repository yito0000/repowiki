# generate-testdesign-section（1 回目）

ソース：[internal/generate/testdesign/section.go](../../../../../internal/generate/testdesign/section.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
This file builds the test design section of a package page. It lists the package's test functions, their targets, table-driven case counts, parallelism, testdata use and test doubles. It can also add an LLM-judged list of cases and branches.
```

判定の理由：Section がテスト関数、対象、表のケース数、並列、testdata、代替実装を出力し、判断があればケースと分岐も加えるため、記述どおり。

## ブロック 2：正しい

```text
The package comment says test structure is written as fact. Only the matching of cases to branches is left to the LLM's judgment.
```

判定の理由：パッケージコメントに、テストの構造は事実として書き、ケースと分岐の照合だけを LLM の判断にするとある。

## ブロック 3：正しい

```text
Section returns nil when the package has no test functions. Otherwise it emits a heading, with the level defaulting to 2, then a paragraph with counts per test kind. If coverage is supplied it adds a coverage paragraph, then a table with one row per test function.
```

判定の理由：テスト関数がなければ nil を返し、Level が 0 なら 2 とし、見出し、種類ごとの数、カバレッジ、表の順に出力するコードと一致する。

## ブロック 4：正しい

```text
Each table row links the test function to its source. It also shows its kind, the body functions it tests (found through tests edges), the case count (only for table tests), a t.Parallel marker and the testdata files. Rows are recorded as facts, with evidence naming the test and its targets.
```

判定の理由：行のセルの内容、EdgeTests による対象の取得、d.Table のときだけのケース数、テストと対象の ID を根拠にする点がコードと一致する。

## ブロック 5：正しい

```text
TestFuncs and Fakes select nodes of the package, and external test packages with a _test suffix count as the same package. TestFuncs returns test functions. Fakes returns types flagged as test doubles.
```

判定の理由：両関数とも _test 接尾辞を除いてパッケージを比較し、TestFuncs はテスト関数、Fakes は TestDouble が真の型を返す。

## ブロック 6：正しい

```text
Each test double becomes a list item. It links the type to its source and notes whether it is generated code (with the generator) or defined in a named file. It also lists the interfaces it implements, sorted and deduplicated, with package-qualified names.
```

判定の理由：fakeItem はソースへのリンク、生成コードか定義ファイルかの注記、整列と重複除去をしたパッケージ名付きのインターフェースを出力する。

## ブロック 7：正しい

```text
Judgments are appended under a cases-and-branches heading only when both the judgments map and the LLMBlock converter are set. The doc comment says a nil map (--no-llm) omits them. Coverage is likewise omitted when nil, and is measured with --with-coverage.
```

判定の理由：Judgments と LLMBlock がともに nil でないことが追加の条件であり、nil の判断やカバレッジを載せない点もコードとコメントに一致する。

## ブロック 8：正しい

```text
The Links interface builds relative links to pages and source lines, and supplies the language for fixed text. The renderer implements it. Coverage holds statement counts, and Percent returns 0 when there are no statements.
```

判定の理由：Links のメソッドと、render が実装を渡すというコメント、文の数が 0 のとき 0 を返す Percent の動作に一致する。

## ブロック 9：正しい

```text
The small helpers code, mdLink, fact and ids format inline code (using double backticks when the text contains a backtick), build Markdown links, mark a block as fact with evidence, and collect node IDs.
```

判定の理由：code、mdLink、fact、ids の各実装は記述どおりの動作をする。

