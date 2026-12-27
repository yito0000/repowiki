# generate-summarize-glossary（2 回目）

ソース：[internal/generate/summarize/glossary.go](../../../../../internal/generate/summarize/glossary.go)、[internal/generate/summarize/infrastructure.go](../../../../../internal/generate/summarize/infrastructure.go)、[internal/generate/summarize/templates.go](../../../../../internal/generate/summarize/templates.go)、[internal/generate/summarize/testdesign.go](../../../../../internal/generate/summarize/testdesign.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 18 ブロック

## ブロック 1：正しい

対象：`internal/generate/summarize/glossary.go`

```text
Glossary is the list of display names for features, components, and domain types. It is passed to the user-facing pages and the design document prompts so that they use the same names. File and package summaries do not receive it.
```

判定の理由：Glossary の型とコメントの記述(表示名の一覧、渡す先、ファイル要約とパッケージ要約には渡さないこと)と一致する。

## ブロック 2：正しい

対象：`internal/generate/summarize/glossary.go`

```text
NewGlossary builds the entries from feature and component units, keeping only the kind, slug, and title of each. Descriptions are left out.
```

判定の理由：NewGlossary は feature と component の単位から Kind、Slug、Title だけを入れており、説明文は入れない。

## ブロック 3：正しい

対象：`internal/generate/summarize/glossary.go`

```text
Add returns a copy of the glossary with the given units appended, so the receiver is not modified.
```

判定の理由：Add は Entries を新しいスライスに写してから追加するので、レシーバーは変更されない。

## ブロック 4：正しい

対象：`internal/generate/summarize/glossary.go`

```text
Key produces a cache key part from every entry's kind, slug, and title, so changing one display name changes the key and invalidates dependent summaries.
```

判定の理由：Key は全項目の Kind、Slug、Title を cache.Key に渡すので、表示名を変えるとキーが変わる。

## ブロック 5：正しい

対象：`internal/generate/summarize/glossary.go`

```text
Text renders the glossary as a block of prompt text that lists each display name with its slug, asking the model to use these names instead of package or type names. It returns an empty string when there are no entries.
```

判定の理由：Text は表示名と slug を並べ、パッケージ名や型名の代わりに使うよう指示する。項目がなければ空文字列を返す。

## ブロック 6：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
DescribeInfrastructure asks the model once, in a single call, to describe the roles of the infrastructure resources and module calls, and caches the result. The infrastructure page uses these descriptions even when it draws several environment diagrams.
```

判定の理由：リソースとモジュール呼び出しを一回の Complete で説明させてキャッシュしており、環境ごとに図を分けても一回とするコメントとも一致する。

## ブロック 7：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
The cache key combines the shared key parts with each node's ID and content hash and its outgoing reference and selection edges. A change to any resource or its references therefore produces a new key.
```

判定の理由：キーには共通の部品、ノードの ID と内容ハッシュ、EdgeInfraRef と EdgeSelects の出る辺が入る。

## ブロック 8：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
The prompt asks for at most one short block per resource that plays a visible role, keyed by resource ID. It limits the descriptions to the infrastructure-as-code definitions and their references, which describe the intended configuration rather than the live state.
```

判定の理由：プロンプトの文面(目立つ役割のリソースごとに最大一つの短いブロック、target は ID、定義と参照だけに基づく、意図した構成であり実際の状態ではない)と一致する。

## ブロック 9：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
If the monitor has stopped, or the call fails with a rate-limit or credits error after stopping, the work is counted as left undone instead of failed. Other errors are recorded in the Failed list. Returned blocks are split into a map keyed by resource ID.
```

判定の理由：停止中、または停止後のレート制限・クレジットのエラーは Left に数え、それ以外の呼び出しエラーは Failed に入れる。ブロックは Target ごとの map に分ける。

## ブロック 10：正しい

対象：`internal/generate/summarize/templates.go`

```text
templates.go defines the call kinds used as the prefix of cache keys and as the names of the prompt golden files. It also records a template version for each kind, which is part of the cache key.
```

判定の理由：種類の定数のコメントと templateVersions の定義に一致する。

## ブロック 11：正しい

対象：`internal/generate/summarize/templates.go`

```text
Each template version is a 12-character prefix of the SHA-256 of that kind's prompt golden file, with line endings normalized to LF. A test checks these values. After a prompt changes and its golden file is regenerated, the matching version must be updated, which rebuilds only that kind's summaries.
```

判定の理由：templateVersions のコメント(LF にそろえた golden の SHA-256 の先頭 12 桁、テストで照合、変えた種類だけ作り直し)と一致する。

## ブロック 12：正しい

対象：`internal/generate/summarize/templates.go`

```text
templateVersion returns the version for a kind and panics when the kind is missing from the table, since a missing kind means the caller is wrong.
```

判定の理由：templateVersion は表にない種類で panic し、コメントも呼び出し側の誤りとしている。

## ブロック 13：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
testdesign.go judges the test design of table-driven tests. For each package it compares the test cases with the conditional branches of the functions the tests call, and it makes one model call per package with results cached.
```

判定の理由：JudgeTests はテーブル駆動テストを持つパッケージごとに一回、ケースと呼び出す関数の分岐を照合させ、結果をキャッシュする。

## ブロック 14：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
tableTestsByPackage groups table-driven test functions by package. External test packages are merged into the package they test, by trimming the _test suffix.
```

判定の理由：tableTestsByPackage は Table のテストだけを集め、TrimSuffix で _test を除いて本体のパッケージにまとめる。

## ブロック 15：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
TestDesignPrompt builds the prompt for one package from each test's case literals and the sources of the functions it calls. The target IDs are the tests, and the allowed IDs add the called functions, so the model can cite both as evidence.
```

判定の理由：ケースのリテラルと呼ばれる関数のソースを入れ、targets はテスト、allowed はテストと呼ばれる関数になる。

## ブロック 16：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
The prompt asks the model to check for boundary-value cases, error paths and abnormal inputs, and branches that no case reaches. It limits the judgment to the given literals and sources and tells the model not to suggest new tests.
```

判定の理由：プロンプトの文面(境界値、エラー経路と異常入力、未到達の分岐、与えた情報だけに基づく、新しいテストを提案しない)と一致する。

## ブロック 17：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
JudgeTests processes packages in sorted order. Its cache key is built from the content hashes of the test functions and the functions they call, and it does not include coverage numbers.
```

判定の理由：パッケージ名を sort.Strings で並べて処理し、キーにはテスト関数と呼ばれる関数の内容ハッシュが入り、カバレッジの数値は入らない。

## ブロック 18：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
TestDesignCalls returns the number of table-driven test packages, which is the maximum number of calls JudgeTests can make.
```

判定の理由：TestDesignCalls は tableTestsByPackage の件数を返し、JudgeTests はパッケージごとに最大一回呼ぶ。

