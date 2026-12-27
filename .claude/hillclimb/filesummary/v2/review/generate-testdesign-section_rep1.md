# generate-testdesign-section（2 回目）

ソース：[internal/generate/testdesign/section.go](../../../../../internal/generate/testdesign/section.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 8 ブロック

## ブロック 1：正しい

```text
This file builds the test design section for a package page. The package comment says the test structure is stated as fact, and only matching test cases and branches is left to LLM judgment.
```

判定の理由：Section がパッケージのページのテスト設計の節を組み立て、パッケージコメントにも構造は事実、ケースと分岐の照合だけが LLM の判断と書かれている。

## ブロック 2：正しい

```text
Section is the entry point. It returns nothing when a package has no test functions. Otherwise it emits a heading, a summary of test function kinds, a table of test functions, a subsection for fakes, and a subsection for judged cases.
```

判定の理由：テスト関数がなければ nil を返し、あれば見出し、種類の集計、表、代替実装の小節、判断の小節の順に出力する。後ろの二つは該当する内容がある場合だけだが、その条件の省略は簡略化の範囲である。

## ブロック 3：正しい

```text
TestFuncs and Fakes select graph nodes by package. An external test package (the _test suffix) is treated as the same package as the one it tests. Results are returned in ID order.
```

判定の理由：TestFuncs と Fakes は d.Package から _test を除いて pkg と比較しており、コメントにも ID の順に返すとある。

## ブロック 4：正しい

```text
Each test function row shows its kind, the functions it calls through test edges, the case count for table tests, a t.Parallel marker, and its testdata files.
```

判定の理由：行のセルは種類、EdgeTests でたどった関数、d.Table のときのケース数、t.Parallel、testdata であり、記述と一致する。

## ブロック 5：正しい

```text
Each fake is rendered by fakeItem. The item names the interfaces it implements, sorted and without duplicates, with the package base name. It notes whether the fake comes from generated code or from a named source file.
```

判定の理由：fakeItem はインターフェース名をパッケージのベース名付きで作り、ソートと重複除去をして、生成コードか定義ファイル名かを書き添える。

## ブロック 6：正しい

```text
Coverage holds statement and covered counts. Percent returns 0 when there are no statements. The coverage line is added only when a Coverage value is provided, which the --with-coverage option sets.
```

判定の理由：Percent は Statements が 0 なら 0 を返し、カバレッジの行は in.Coverage が nil でないときだけ追加される。--with-coverage との関係もコメントにある。

## ブロック 7：正しい

```text
Judged cases are added under a cases heading for each test function, but only when judgments and a block builder are both present. A nil judgment map means the --no-llm mode, and the cases subsection is left out.
```

判定の理由：Judgments と LLMBlock がともに nil でないときだけ、テスト関数ごとの判断を「ケースと分岐」の見出しの下に追加する。nil が --no-llm を表すこともコメントにある。

## ブロック 8：正しい

```text
The Links interface keeps rendering separate from link building. The caller supplies page-relative links to source and to other pages, along with the language for fixed text. Small helpers format inline code and Markdown links.
```

判定の理由：Links は Page、Source、Lang を持ち、実装は呼び出し側の render が渡すとコメントにある。code と mdLink がインラインコードとリンクを整形する。

