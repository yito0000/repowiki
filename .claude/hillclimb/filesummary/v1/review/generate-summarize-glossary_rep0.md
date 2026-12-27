# generate-summarize-glossary（1 回目）

ソース：[internal/generate/summarize/glossary.go](../../../../../internal/generate/summarize/glossary.go)、[internal/generate/summarize/infrastructure.go](../../../../../internal/generate/summarize/infrastructure.go)、[internal/generate/summarize/templates.go](../../../../../internal/generate/summarize/templates.go)、[internal/generate/summarize/testdesign.go](../../../../../internal/generate/summarize/testdesign.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 13 ブロック

## ブロック 1：正しい

対象：`internal/generate/summarize/glossary.go`

```text
The glossary is a list of display names for features, components, and domain types. It is passed to prompts for user-facing pages and design documents so they use the same names, and is not passed to file or package summaries.
```

判定の理由：Glossary 型のコメントと Entries の構成(feature、component、domain)のとおりで、ファイル要約とパッケージ要約に渡さないことも明記されている。

## ブロック 2：正しい

対象：`internal/generate/summarize/glossary.go`

```text
NewGlossary builds entries from feature and component units, keeping only the slug and title and no description. Add returns a copy with more entries of a given kind, so the original glossary is not modified.
```

判定の理由：NewGlossary は種類と slug と title だけを入れ、Add は Entries を新しいスライスに写してから足すので、元の用語集は変わらない。

## ブロック 3：正しい

対象：`internal/generate/summarize/glossary.go`

```text
Key derives a cache key part from the kind, slug, and title of every entry, so renaming a display name changes it. Text renders the prompt fragment that tells the model to use these names, and is empty when there are no entries.
```

判定の理由：Key は全項目の Kind、Slug、Title からキーを作り、Text は項目がなければ空文字列を返す。

## ブロック 4：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
DescribeInfrastructure writes the resource description column of the infrastructure page with a single LLM call, even when diagrams are split by environment, and caches the result.
```

判定の理由：全ノードを一つのプロンプトにまとめて Complete を一回だけ呼び、結果を Store に保存する。環境ごとに図を分けても一回であることはコメントにある。

## ブロック 5：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
The prompt includes each infrastructure resource and module call with its reference and selection edges, and asks the model to rely only on these definitions, not on live state. The cache key covers the template version, page model, common parts, node content hashes, and those edges. With no such nodes, no call is made.
```

判定の理由：プロンプトの指示、EdgeInfraRef と EdgeSelects の扱い、キーの部品、ノードがないときの早期 return はいずれもコードと一致する。

## ブロック 6：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
InfrastructureResult groups blocks by their target node ID, dropping untargeted ones, and records keys, cost, call counts, and failures. If the monitor has stopped, or the call fails because of a rate or credit limit after stopping, it is counted as left over instead of failed.
```

判定の理由：split は Target が空のブロックを捨て、Monitor の停止時と、停止後のレート制限またはクレジット不足のエラー時は Failed ではなく Left に数える。

## ブロック 7：正しい

対象：`internal/generate/summarize/templates.go`

```text
This file names the kinds of LLM calls and holds a prompt template version for each. A kind name starts the cache key and also names the golden prompt file.
```

判定の理由：種類の定数と templateVersions の表があり、種類名をキャッシュキーの先頭と golden の名前に使うことがコメントにある。

## ブロック 8：正しい

対象：`internal/generate/summarize/templates.go`

```text
Each version is the first 12 hex digits of the SHA-256 of that kind's golden prompt, checked by TestTemplateVersions. Changing a prompt therefore regenerates only summaries of that kind, while merely upgrading repowiki regenerates nothing.
```

判定の理由：templateVersions のコメントに、SHA-256 の先頭 12 桁であること、TestTemplateVersions の照合、書き換えた種類だけが作り直されることが書かれている。

## ブロック 9：正しい

対象：`internal/generate/summarize/templates.go`

```text
templateVersion panics for a kind that is not in the table, treating it as a programming error by the caller.
```

判定の理由：templateVersion は表にない種類で panic し、コメントも呼び出し側の誤りとしている。

## ブロック 10：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
This file asks the LLM to judge the design of table-driven tests by comparing their cases with the branches of the functions they call. It looks at boundary values, error and abnormal inputs, and branches that no case seems to reach.
```

判定の理由：TestDesignPrompt の指示文が、境界値、エラー経路と異常入力、どのケースも届かない分岐の判断を求めている。

## ブロック 11：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
Table-driven test functions are grouped by package, with external test packages merged into the package under test. TestDesignCalls returns the number of these groups as the maximum number of calls.
```

判定の理由：tableTestsByPackage は Table のテストだけを _test を除いたパッケージ名でまとめ、TestDesignCalls はその数を呼びうる回数として返す。

## ブロック 12：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
TestDesignPrompt includes each test's case literals and the source of the functions it tests. It returns the test IDs as targets, the tests and called functions as allowed evidence, and cache key parts. The prompt tells the model not to suggest new tests.
```

判定の理由：ケースのリテラルと EdgeTests の先の関数のソースをプロンプトに入れ、targets、allowed、keyParts を返す。新しいテストを提案しない指示もある。

## ブロック 13：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
JudgeTests makes one cached call per package. The cache key adds the content hashes of the test functions and called functions to the common parts, and coverage numbers are not included.
```

判定の理由：JudgeTests はパッケージごとに describeCached を一回呼び、キーには共通の部品とテスト関数、呼ばれる関数の内容ハッシュが入り、カバレッジの数値は入らない。

