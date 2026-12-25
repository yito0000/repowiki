# generate-summarize-glossary（1 回目）

ソース：[internal/generate/summarize/glossary.go](../../../../../internal/generate/summarize/glossary.go)、[internal/generate/summarize/infrastructure.go](../../../../../internal/generate/summarize/infrastructure.go)、[internal/generate/summarize/templates.go](../../../../../internal/generate/summarize/templates.go)、[internal/generate/summarize/testdesign.go](../../../../../internal/generate/summarize/testdesign.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 13 ブロック

## ブロック 1：正しい

対象：`internal/generate/summarize/glossary.go`

```text
This file defines the glossary, a list of display names for features, components, and domain types. It is passed to the pages for readers and to the design-document prompts so they all use the same names. It is not passed to file or package summaries.
```

判定の理由：Glossary の型と項目の Kind、および渡す先と渡さない先についてのコメントの記述と一致する。

## ブロック 2：正しい

対象：`internal/generate/summarize/glossary.go`

```text
NewGlossary builds a glossary from feature and component units. Each entry holds only a kind, a slug, and a title, with no description text. Add returns a copy with more entries of a given kind, so the original is left unchanged.
```

判定の理由：NewGlossary は Kind、Slug、Title だけを入れ、Add は Entries を新しいスライスに写してから足すので元は変わらない。

## ブロック 3：正しい

対象：`internal/generate/summarize/glossary.go`

```text
Key returns a cache-key part that changes whenever any display name changes. Text renders the glossary as prompt text that tells the model to use display names instead of package or type names, and it returns an empty string when there are no entries.
```

判定の理由：Key は全項目の Kind、Slug、Title からキーを作り、Text は項目がなければ空文字列を返し、あれば表示名を使う指示を書く。

## ブロック 4：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
This file produces the role descriptions for infrastructure-as-code resources and module calls shown on the infrastructure page. All resources are described in a single LLM call, even when the diagrams are split by environment.
```

判定の理由：リソースとモジュール呼び出しのノードを一つのプロンプトにまとめ、Complete を一回だけ呼ぶ。環境別の図でも一回とするコメントとも一致する。

## ブロック 5：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
The prompt lists each resource's marshaled node together with its infra-reference and selects edges. It tells the model to describe only the intended configuration, not the live state, and to skip trivial resources. The cache key combines the common parts with each node's content hash and its references.
```

判定の理由：プロンプトには Marshal したノードと EdgeInfraRef、EdgeSelects の参照が入り、キーには Common、内容ハッシュ、参照が入る。指示文の内容も一致する。

## ブロック 6：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
A cache hit returns the stored blocks without an LLM call. If the usage monitor has stopped, the call is skipped and counted as left. If a rate-limit or credits error occurs after a stop, it is also counted as left instead of failed. Other errors are recorded in Failed. Blocks are grouped by their target node ID, and the result carries the cache keys, cost, and call counts.
```

判定の理由：キャッシュヒット時の復帰、停止時の Left の加算、停止後のレート制限とクレジットのエラーの扱い、その他の呼び出しエラーの Failed への記録がコードどおりである。

## ブロック 7：正しい

対象：`internal/generate/summarize/templates.go`

```text
This file holds the constants for the kinds of LLM calls and the version of each prompt template. The kind is used as the start of the cache key and as the name of the prompt golden file.
```

判定の理由：種類の定数と templateVersions の表があり、用途もコメントの記述と一致する。

## ブロック 8：正しい

対象：`internal/generate/summarize/templates.go`

```text
Each version is the first 12 hex digits of the SHA-256 of that kind's golden prompt file, and a test checks it. After a prompt changes, the version must be updated by hand. Only summaries of the changed kind are regenerated, and a new repowiki release alone does not invalidate them.
```

判定の理由：版は golden の SHA-256 の先頭 12 桁で TestTemplateVersions が照合し、手で書き換えるというコメントと一致する。

## ブロック 9：正しい

対象：`internal/generate/summarize/templates.go`

```text
templateVersion panics when it is given a kind that is not in the table. This is treated as a programming error by the caller.
```

判定の理由：templateVersion は表にない種類で panic し、コメントでも呼び出し側の誤りとしている。

## ブロック 10：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
This file asks the model to judge how well table-driven tests cover their targets. It compares each test's case literals with the conditional branches of the functions the test calls. It looks at boundary values, error paths and abnormal inputs, and branches that no case seems to reach. It does not suggest new tests.
```

判定の理由：TestDesignPrompt の指示文が、境界値、エラー経路と異常入力、未到達の分岐の判断を求め、新しいテストの提案を禁じている。

## ブロック 11：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
Table-driven test functions are grouped by package, and external test packages ending in _test are merged into their main package. TestDesignCalls returns the number of such packages, which is the largest number of calls JudgeTests can make.
```

判定の理由：tableTestsByPackage は _test の接尾辞を除いてパッケージごとにまとめ、TestDesignCalls はその数を返す。

## ブロック 12：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
TestDesignPrompt builds the prompt for one package. It returns the prompt, the target IDs, the IDs allowed as evidence, and the cache-key parts. The targets are the test functions. The allowed IDs also include the called functions, whose sources are in the prompt.
```

判定の理由：戻り値はプロンプト、targets、allowed、keyParts の順で、allowed にはテスト関数に加えてソースを載せた呼び出し先の関数が入る。

## ブロック 13：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
JudgeTests makes one cached call per package, in sorted package order, through describeCached. The cache key uses the common parts plus the content hashes of the test functions and the functions they call. Coverage numbers are not included in the key.
```

判定の理由：パッケージ名を整列してから一つずつ describeCached を呼び、キーは共通の部品とテスト関数および呼ばれる関数の内容ハッシュを含む。カバレッジの数値は入らない。

