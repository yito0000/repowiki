# generate-designdoc-usageflow（2 回目）

ソース：[internal/generate/designdoc/usageflow.go](../../../../../internal/generate/designdoc/usageflow.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
This file builds the "usage flows" page of the design wiki, at design/usage-flows.md. The page shows representative orders in which a user calls several entry points to get one task done. The flows themselves are written by an LLM.
```

判定の理由：パス定数 UsageFlowsPath、ページの導入文、UsageFlow のコメントと一致する。

## ブロック 2：正しい

```text
A UsageFlow has a title, a purpose, ordered steps and optional clues. Clues are node IDs of test functions or document sections that show the order; when there are none, the order was guessed from the entry descriptions. Each UsageStep names a UsageEntry by ID and says what is done there.
```

判定の理由：UsageFlow と UsageStep のフィールドおよびコメントの内容と一致する。

## ブロック 3：正しい

```text
UsageEntries returns the entry points that flows may use, sorted by title. Besides the use cases, it includes endpoints that did not become use cases because their handling function could not be determined, since knowing the call order does not require knowing what they do inside.
```

判定の理由：UsageEntries はユースケースに加えて残りのエンドポイントを含め、題の順に安定ソートして返しており、理由もコメントのとおりである。

## ブロック 4：正しい

```text
Endpoints added this way are titled with their method and path. Endpoints without endpoint data, those marked as coming via import, and those already listed as use cases are skipped.
```

判定の理由：題は Method と Path から作られ、d == nil、ViaImport、seen のいずれかに当たるものは飛ばされるので、記述どおりである。

## ブロック 5：正しい

```text
UsageFlowsPage returns nil when there are no flows. Otherwise it opens with a note that the flows are LLM guesses from tests, documents and entry descriptions, not verified by static analysis. Each flow then gets a heading, its purpose and a table of order, entry and action.
```

判定の理由：流れが空なら nil を返し、それ以外は導入文の後に流れごとの見出し、目的、順番・入口・することの表を出すので、記述どおりである。

## ブロック 6：正しい

```text
The purpose paragraph and the table rows are marked as judgment. The purpose cites the flow's clues as evidence; a flow without clues cites its step entries instead and adds a sentence saying the order was guessed from the entry descriptions.
```

判定の理由：目的の段落と表の行は Judgment であり、Clues が空のときは steps を根拠にして推測した旨の段落を加えるので、記述どおりである。

## ブロック 7：正しい

```text
Each entry cell in the table links to the page that describes the entry and to the source that registers or defines it. Use cases link to their section on the use cases page, while other endpoints link to the API page.
```

判定の理由：usageEntryCell は InUseCases ならユースケースのページの節へ、それ以外は API のページへリンクし、ソースへのリンクも並べるので、記述どおりである。

