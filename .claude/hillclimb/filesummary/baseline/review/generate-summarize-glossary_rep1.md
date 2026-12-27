# generate-summarize-glossary（2 回目）

ソース：[internal/generate/summarize/glossary.go](../../../../../internal/generate/summarize/glossary.go)、[internal/generate/summarize/infrastructure.go](../../../../../internal/generate/summarize/infrastructure.go)、[internal/generate/summarize/templates.go](../../../../../internal/generate/summarize/templates.go)、[internal/generate/summarize/testdesign.go](../../../../../internal/generate/summarize/testdesign.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 14 ブロック

## ブロック 1：正しい

対象：`internal/generate/summarize/glossary.go`

```text
This file defines the Glossary, a list of display names for features, components, and domain types. It is passed to the prompts for user-facing pages and design documents so that they use the same names. It is not passed to file or package summaries.
```

判定の理由：Glossary の型とコメントの記述(使う人向けのページと設計書のプロンプトに渡し、ファイル要約とパッケージ要約には渡さない)と一致する。

## ブロック 2：正しい

対象：`internal/generate/summarize/glossary.go`

```text
NewGlossary builds a glossary from feature and component units. It keeps only the slug and title of each unit and leaves out descriptions. Add returns a copy with more entries of a given kind, so the original is not changed.
```

判定の理由：NewGlossary は種類のほかに Slug と Title だけを入れ、Add は Entries を新しいスライスに写してから足すので、元の用語集は変わらない。

## ブロック 3：正しい

対象：`internal/generate/summarize/glossary.go`

```text
Key returns a cache-key part that changes when any entry's kind, slug, or title changes. Text renders the glossary as prompt text, telling the model to use the display names rather than package or type names. It returns an empty string when there are no entries.
```

判定の理由：Key は全項目の Kind、Slug、Title からキーを作り、Text は項目がなければ空文字列を返す。表示名を使うよう求める文も一致する。

## ブロック 4：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
This file produces the descriptions of infrastructure-as-code resources and module calls for the infrastructure page. All resources are described in one LLM call, and the result is cached.
```

判定の理由：KindInfraResource と KindInfraModuleCall の全ノードを一つのプロンプトにまとめ、Complete を一回だけ呼び、結果を Store に保存している。

## ブロック 5：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
The prompt asks for the role of each resource, based only on the definitions and references given. It treats them as the intended configuration, not the live state. Each resource's JSON and its outgoing infra-reference and selects edges are included as repository input. The call stays single even when diagrams are split by environment.
```

判定の理由：プロンプトの文面、ノードの JSON と EdgeInfraRef・EdgeSelects の出力辺を repoInput で入れる処理、環境ごとに図を分けても一回とするコメントに一致する。

## ブロック 6：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
The cache key is built from the common parts, the template version, the page model, and each node's content hash and edges. The result exposes this key so it can feed the product overview key. It also reports cost, the number of calls, the number left undone because of usage limits, and any failures.
```

判定の理由：keyParts はテンプレートの版、Page モデル、共通の部品、ノードの内容ハッシュと辺からなり、結果の Keys、Cost、Calls、Left、Failed も記述どおりである。

## ブロック 7：正しい

対象：`internal/generate/summarize/infrastructure.go`

```text
On a cache hit the call is skipped. If the monitor has stopped, the work is counted as left. A rate-limit or credits-required error after a stop is also counted as left rather than as a failure. Other errors, and cache write errors, are recorded as failures.
```

判定の理由：キャッシュヒット時は呼ばずに返し、停止時と停止後の ErrRateLimited・ErrCreditsRequired は Left に数え、ほかの呼び出しエラーと Put のエラーは Failed に入れる。

## ブロック 8：正しい

対象：`internal/generate/summarize/templates.go`

```text
This file lists the kinds of LLM call and the version of each kind's prompt template. The kind names are used at the start of cache keys and as golden file names under testdata/prompts.
```

判定の理由：種類の定数と templateVersions の表があり、キャッシュキーの先頭と golden の名前に使うことがコメントに書かれている。

## ブロック 9：正しい

対象：`internal/generate/summarize/templates.go`

```text
Each version is the first 12 hex digits of the SHA-256 of that kind's prompt golden file, with line endings normalized to LF. TestTemplateVersions checks this. After changing a prompt and regenerating the golden with go test -update, the value must be updated by hand. Only summaries of the changed kind are then rebuilt, and a repowiki version bump alone does not rebuild them.
```

判定の理由：templateVersions のコメントにある、SHA-256 の先頭 12 桁、LF への正規化、TestTemplateVersions の照合、手での書き換え、作り直しの範囲の説明と一致する。

## ブロック 10：正しい

対象：`internal/generate/summarize/templates.go`

```text
templateVersion returns the version for a kind. It panics for a kind that is not in the table, because that is a caller mistake.
```

判定の理由：templateVersion は表の値を返し、表にない種類では panic する。理由もコメントと一致する。

## ブロック 11：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
This file judges the quality of table-driven tests. For each package that has such tests, it asks the LLM to compare the test cases with the conditional branches of the functions under test. The judgment covers boundary values, error paths, and branches no case seems to reach. The model is told not to suggest new tests.
```

判定の理由：プロンプトは境界値、エラー経路と異常な入力、届いていない分岐の判断を求め、新しいテストを提案しないよう指示している。

## ブロック 12：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
tableTestsByPackage groups table-driven test functions by package. External test packages with the _test suffix are merged into the package they test. TestDesignCalls returns the number of such packages, which is the most calls JudgeTests can make.
```

判定の理由：Table が真のテスト関数だけを、_test を除いたパッケージ名でまとめ、TestDesignCalls はその数を返す。JudgeTests はパッケージごとに最大一回呼ぶ。

## ブロック 13：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
TestDesignPrompt builds the prompt for one package. It includes each test's case literals and the sources of the functions the test calls, found through test edges. It returns the prompt, the target IDs, the IDs allowed as evidence (the tests and the called functions), and the cache-key parts, which include content hashes.
```

判定の理由：CaseLiterals と EdgeTests でたどった関数の Source をプロンプトに入れ、プロンプト、targets、allowed、内容ハッシュを含む keyParts を返している。

## ブロック 14：正しい

対象：`internal/generate/summarize/testdesign.go`

```text
JudgeTests runs over the packages in sorted order and makes one cached call per package, through describeCached with the summary model. The cache key uses the common parts and content hashes of the tests and the called functions. Coverage numbers are not part of the key.
```

判定の理由：パッケージ名を整列してから一つずつ describeCached を Models.Summary で呼ぶ。キーは共通の部品と内容ハッシュを含み、カバレッジの数値は入れていない。

