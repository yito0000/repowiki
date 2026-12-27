# generate-designdoc-usageflow（1 回目）

ソース：[internal/generate/designdoc/usageflow.go](../../../../../internal/generate/designdoc/usageflow.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
This file builds the "usage flows" design page at design/usage-flows.md. The page shows representative orders in which a user calls several entry points to accomplish one task. The flows themselves are written by an LLM and passed in as input.
```

判定の理由：UsageFlowsPath の値、ページの趣旨、Flows が LLM の書いた入力であることは、いずれもコードと一致する。

## ブロック 2：正しい

```text
A UsageFlow has a title, a purpose, a list of steps and a list of clues. Clues are node IDs of test functions or document sections that show the order; when there are none, the order was guessed from the descriptions of the entry points. Each UsageStep names a UsageEntry by ID and says what is done there.
```

判定の理由：UsageFlow と UsageStep のフィールドおよび Clues の説明は、型の定義とコメントのとおりである。

## ブロック 3：正しい

```text
UsageEntries returns the entry points available to flows, sorted by title. Besides the use cases, it includes endpoints that did not become use cases because their handling function could not be determined, since knowing the caller's order does not require knowing what the handler does.
```

判定の理由：UsageEntries は ucs に加えてユースケースにないエンドポイントを含め、Title の順に安定ソートして返す。理由もコメントと一致する。

## ブロック 4：正しい

```text
Those extra endpoints are titled by HTTP method and path. Endpoints with no endpoint data, those marked as coming via an import, and those already listed as use cases are skipped.
```

判定の理由：題は d.Method + " " + d.Path で、d == nil、d.ViaImport、seen のいずれかに当たるものは飛ばされる。

## ブロック 5：正しい

```text
UsageFlowsPage returns nil when there are no flows. Otherwise it opens with a note that the orders were inferred by an LLM and not verified by static analysis. Each flow then gets a heading, its purpose as an LLM-authored paragraph, and a table of step number, entry and action.
```

判定の理由：Flows が空なら nil を返し、そうでなければ冒頭の注記、流れごとの見出し、目的の段落、順番・入口・することの表を出力する。

## ブロック 6：正しい

```text
The purpose paragraph cites the flow's clues as evidence, falling back to the step entries when there are none. In that case the page also states that the order was guessed from the entry point descriptions rather than from tests or documents.
```

判定の理由：ev は f.Clues で、空なら steps になる。その場合は入口の説明から推測したという段落も追加される。

## ブロック 7：正しい

```text
Each entry cell links to a detail page and to the source location of the entry's node. The detail link points to the matching section of the use cases page for use-case entries, and to the API page for other entries.
```

判定の理由：usageEntryCell は InUseCases ならユースケースのページのアンカーへ、そうでなければ API のページへリンクし、ノードのソース位置へのリンクも並べる。

