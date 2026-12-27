# generate-summarize-glossary（1 回目）

ソース：[internal/generate/summarize/glossary.go](../../../../../internal/generate/summarize/glossary.go)、[internal/generate/summarize/infrastructure.go](../../../../../internal/generate/summarize/infrastructure.go)、[internal/generate/summarize/templates.go](../../../../../internal/generate/summarize/templates.go)、[internal/generate/summarize/testdesign.go](../../../../../internal/generate/summarize/testdesign.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 12 ブロック

## ブロック 1：正しい

対象：`internal/generate/summarize/glossary.go`

```text
Glossary holds the display names of features, components, and domain types. It is passed to the user-facing pages and design-document prompts so they use the same names. It is not passed to file or package summaries.
```

判定の理由：Glossary の型コメントのとおりで、使う人向けのページと設計書のプロンプトに渡し、ファイル要約とパッケージ要約には渡さないと書かれている。

## ブロック 2：正しい

対象：`internal/generate/summarize/glossary.go`

```text
NewGlossary builds the glossary from feature and component units, keeping only kind, slug, and title per entry. Add returns a copied glossary with extra units appended, leaving the original unchanged.
```

判定の理由：NewGlossary は Kind、Slug、Title だけを入れ、Add は Entries を新しいスライスに写してから追加するので元は変わらない。

## ブロック 3：正しい

対象：`internal/generate/summarize/glossary.go`

```text
Key produces a cache key part from every entry's kind, slug, and title, so changing one display name invalidates the cached results that depend on the glossary. Text renders the glossary as a prompt section, or an empty string when there are no entries.
```

判定の理由：Key は全項目の Kind、Slug、Title から cache.Key を作り、Text は項目がなければ空文字列を返す。

## ブロック 4：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
DescribeInfrastructure writes the role of each infrastructure resource and module call in one LLM request, not one per environment diagram. Results are cached, and the returned blocks are split by target node ID.
```

判定の理由：リソースとモジュール呼び出しの全ノードを一つのプロンプトにまとめて一回だけ呼び、結果をキャッシュし、split で Target ごとに分けている。

## ブロック 5：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
The cache key combines the shared key parts with each node's content hash and its outgoing reference and selection edges, so a change in any resource or its references produces a new request. The prompt asks for a short block only for resources with a visible role and states that the input is intended configuration, not live state.
```

判定の理由：keyParts に opts.Common、各ノードの内容ハッシュ、EdgeInfraRef と EdgeSelects の辺が入り、プロンプトの文言も記述と一致する。

## ブロック 6：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
When the monitor has stopped, or the call fails with a rate-limit or credits error after stopping, the work is counted as left and not retried. Other failures are recorded in the result's failure list. The result also tracks call count and cost.
```

判定の理由：停止中、または停止後のレート制限・クレジットのエラーでは Left を増やして戻り、それ以外の呼び出しの失敗と保存の失敗は Failed に入る。Calls と Cost も記録される。

## ブロック 7：正しい

対象：`internal/generate/summarize/templates.go`

```text
templates.go defines the call kinds used for cache keys and prompt golden file names, and a per-kind template version. Changing a prompt only invalidates the summaries of that kind.
```

判定の理由：種類の定数はキャッシュキーと golden の名前に使われ、版は種類ごとにあり、書き換えた種類の要約だけが作り直されるとコメントにある。

## ブロック 8：正しい

対象：`internal/generate/summarize/templates.go`

```text
The template versions are the first 12 hex digits of the SHA-256 of each kind's golden prompt file, with line endings normalized to LF. A test named TestTemplateVersions checks them. The version is part of every cache key for that kind, so bumping the repowiki version alone does not rebuild summaries.
```

判定の理由：版は LF にそろえた golden の SHA-256 の先頭 12 桁で、TestTemplateVersions が照合し、repowiki の版を上げただけでは作り直されないというコメントと一致する。

## ブロック 9：正しい

対象：`internal/generate/summarize/templates.go`

```text
templateVersion panics for an unknown kind, treating it as a programming error in the caller. The file defines constants for the call kinds such as file, package, api, database, usecase, and overview.
```

判定の理由：templateVersion は表にない種類で panic し、挙げられた種類の定数はすべてこのファイルに定義されている。

## ブロック 10：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
JudgeTests asks the LLM, once per package that has table-driven tests, to compare each test's cases with the branches of the functions it calls. It reports boundary coverage, error-path coverage, and branches that no case seems to reach. It does not suggest new tests.
```

判定の理由：JudgeTests はテーブル駆動テストを持つパッケージごとに一回の要求を作り、プロンプトは境界値、エラー経路、未到達の分岐の判断を求め、新しいテストの提案を禁じている。

## ブロック 11：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
tableTestsByPackage groups table-driven test functions by package, merging external test packages into the package under test. TestDesignCalls returns the number of such packages, which bounds the number of calls.
```

判定の理由：tableTestsByPackage は Table が真のテストだけを "_test" を除いたパッケージ名でまとめ、TestDesignCalls はその件数を返す。

## ブロック 12：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
TestDesignPrompt builds the prompt from each test's case literals and the sources of the functions it calls, and returns the target and allowed IDs and the cache key parts. The cache key uses content hashes of the tests and called functions, not coverage numbers, and each package's result is cached by describeCached.
```

判定の理由：TestDesignPrompt はケースのリテラルと呼ばれる関数のソースからプロンプトを作り、targets、allowed、keyParts を返す。キーは内容ハッシュを使い、JudgeTests がパッケージごとに describeCached を呼ぶ。

