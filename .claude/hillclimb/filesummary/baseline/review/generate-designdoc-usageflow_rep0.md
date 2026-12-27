# generate-designdoc-usageflow（1 回目）

ソース：[internal/generate/designdoc/usageflow.go](../../../../../internal/generate/designdoc/usageflow.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 5 ブロック

## ブロック 1：正しい

```text
This file builds the usage flows page of the design document. A usage flow is an ordered list of entry points that a user goes through to get one task done. The flows are written by an LLM, and this file turns them into a page.
```

判定の理由：UsageFlow のコメントと UsageFlowsPage の処理から、LLM が書いた流れをページに組み立てるファイルであることが確認できる。

## ブロック 2：正しい

```text
UsageFlow holds a title, a purpose, clue node IDs and ordered steps. Clues are test functions or document sections that show the order. If Clues is empty, the order was inferred from the entry descriptions. Each UsageStep points to an entry ID and carries a short text.
```

判定の理由：UsageFlow と UsageStep のフィールドおよびコメントの内容と一致する。

## ブロック 3：正しい

```text
UsageEntries returns the entry points that a flow can use, sorted by title. It includes all use cases. It also includes endpoints that are not use cases because no handler function can be determined, and it skips endpoints that come in through imports. Each entry records whether it has a section on the use cases page.
```

判定の理由：UsageEntries は全ユースケースと、それに含まれないエンドポイントを ViaImport を除いて加え、題の順に並べて返す。InUseCases の説明も一致する。

## ブロック 4：正しい

```text
UsageFlowsPage returns nil when there are no flows. Otherwise it writes a heading and an intro paragraph. The intro says the flows are LLM guesses that static analysis has not confirmed. For each flow it adds a heading, an LLM-written purpose paragraph, and a table of step number, entry and action text. If a flow has no clues, an extra note says the order was inferred from the entry descriptions. The purpose evidence is the clues, or the step entries when there are no clues.
```

判定の理由：流れが空なら nil を返すこと、見出し・導入文・目的の段落・表の構成、Clues が空のときの注記と根拠の切り替えは、いずれもコードどおりである。

## ブロック 5：正しい

```text
usageEntryCell builds the entry cell of a step. It links to the page where the entry is described in detail: the use case section by anchor, or the API page. It also links to the source location of the entry.
```

判定の理由：InUseCases ならユースケースのページのアンカー、そうでなければ API ページへリンクし、ソースの位置へのリンクも並べるため、コードと一致する。

