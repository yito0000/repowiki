# generate-summarize-glossary（2 回目）

ソース：[internal/generate/summarize/glossary.go](../../../../../internal/generate/summarize/glossary.go)、[internal/generate/summarize/infrastructure.go](../../../../../internal/generate/summarize/infrastructure.go)、[internal/generate/summarize/templates.go](../../../../../internal/generate/summarize/templates.go)、[internal/generate/summarize/testdesign.go](../../../../../internal/generate/summarize/testdesign.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 14 ブロック

## ブロック 1：正しい

対象：`internal/generate/summarize/glossary.go`

```text
This file defines the glossary: the list of display names for features, components, and domain types. It is passed to the prompts for user-facing pages and design documents so they use the same names. It is not passed to file or package summaries.
```

判定の理由：用語集の対象と渡す先・渡さない先の説明は、Glossary の宣言とコメントに一致する。

## ブロック 2：正しい

対象：`internal/generate/summarize/glossary.go`

```text
NewGlossary builds entries from feature and component units, keeping only the slug and title without descriptions. Glossary.Add appends units of a given kind to a copy, so the original glossary is not modified.
```

判定の理由：NewGlossary は slug と title だけを入れ、Add は Entries を複製してから足すので元の値は変わらない。

## ブロック 3：正しい

対象：`internal/generate/summarize/glossary.go`

```text
Glossary.Key derives a cache key part from the kind, slug, and title of every entry, so renaming one display name changes it. Glossary.Text renders the list as a prompt fragment that asks the model to use these names, and returns an empty string when there are no entries.
```

判定の理由：Key は全項目の Kind、Slug、Title から作られ、Text は項目がなければ空文字列を返す。

## ブロック 4：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
This file generates the role descriptions of infrastructure resources and module calls for the infrastructure page. DescribeInfrastructure writes them all with a single LLM call, even when diagrams are split by environment, and caches the result.
```

判定の理由：リソースとモジュール呼び出しの全ノードを一つのプロンプトにまとめて Complete を一回だけ呼び、結果を Store に保存する。

## ブロック 5：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
The prompt includes each node's serialized definition and its outgoing reference and selection edges. It asks the model to rely only on these, treating them as intended configuration rather than live state, and to skip trivial resources. If there are no infrastructure nodes, the function returns an empty result without calling the model.
```

判定の理由：ノードの直列化した内容と EdgeInfraRef、EdgeSelects の辺がプロンプトに入り、指示文も記述どおりで、ノードがなければ空の結果を返す。

## ブロック 6：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
The cache key combines the call kind, template version, page model, common parts, each node's ID and content hash, and the related edges. A cache hit returns without calling the model. When the usage monitor has stopped, the call is skipped or its rate-limit or credit error is counted in Left; other errors are recorded in Failed.
```

判定の理由：キーの部品、キャッシュヒット時の早期リターン、停止時の Left の加算、それ以外の呼び出しエラーの Failed への記録は、いずれもコードと一致する。

## ブロック 7：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
InfrastructureResult holds description blocks grouped by target node ID, along with cost, call counts, and failures. It also keeps the cache keys used, which feed into the key of the product overview.
```

判定の理由：Resources、Cost、Calls、Left、Failed、Keys の各フィールドとコメントに一致する。

## ブロック 8：正しい

対象：`internal/generate/summarize/templates.go`

```text
This file names the kinds of LLM calls and records the prompt template version of each. A kind is used as the start of a cache key and as the name of its golden prompt file.
```

判定の理由：種類の定数と版の表があり、種類をキャッシュキーの先頭と golden の名前に使うことはコメントに書かれている。

## ブロック 9：正しい

対象：`internal/generate/summarize/templates.go`

```text
Each version is the first 12 hex digits of the SHA-256 of that kind's golden prompt with LF line endings, checked by TestTemplateVersions. Because the version is part of the cache key, only summaries of a kind whose prompt changed are regenerated; upgrading repowiki alone does not regenerate them.
```

判定の理由：版の算出方法、TestTemplateVersions による照合、作り直しの範囲は templateVersions のコメントに一致する。

## ブロック 10：正しい

対象：`internal/generate/summarize/templates.go`

```text
templateVersion panics for a kind that is not in the table, since that indicates a mistake by the caller.
```

判定の理由：templateVersion は表にない種類で panic し、呼び出し側の誤りとする理由もコメントにある。

## ブロック 11：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
This file asks the model to judge table-driven tests by comparing their cases with the conditional branches of the functions they call. It looks at boundary values, error paths and abnormal inputs, and branches that no case appears to reach.
```

判定の理由：TestDesignPrompt の指示文が、境界値、エラー経路と異常入力、未到達の分岐の判断を求めている。

## ブロック 12：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
tableTestsByPackage collects the table-driven test functions per package, folding external test packages into the package under test. TestDesignCalls returns the number of such packages, which is the maximum number of calls JudgeTests can make.
```

判定の理由：Table が真のテストだけを集め、パッケージ名の _test を除いてまとめる。TestDesignCalls はそのパッケージ数を返す。

## ブロック 13：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
TestDesignPrompt includes each test's case literals and the source of the functions it calls. It returns the prompt, the test IDs as targets, the test and function IDs allowed as evidence, and the cache key parts. The prompt restricts the judgment to this material and tells the model not to suggest new tests.
```

判定の理由：ケースのリテラルと呼び出す関数のソースを入れ、プロンプト、targets、allowed、keyParts を返す。指示文の制限も記述どおりである。

## ブロック 14：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
JudgeTests makes one cached call per package, in sorted package order, using the summary model. The cache key covers the content hashes of the tests and the called functions, and does not include coverage figures.
```

判定の理由：パッケージ名を整列した順に一回ずつ describeCached を Models.Summary で呼び、キーにはテストと関数の内容ハッシュが入り、カバレッジは入らない。

