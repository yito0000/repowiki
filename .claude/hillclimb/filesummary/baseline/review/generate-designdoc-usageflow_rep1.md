# generate-designdoc-usageflow（2 回目）

ソース：[internal/generate/designdoc/usageflow.go](../../../../../internal/generate/designdoc/usageflow.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：重い矛盾

```text
This file builds the design wiki's usage flows page. The page shows typical sequences of entry points (use cases and API endpoints) that a user goes through to finish one task. An LLM writes the flows, and this file validates them against the graph and renders them.
```

判定の理由：「this file validates them against the graph」が誤り。UsageFlowsPage は LLM の流れをそのまま描画するだけで、入口 ID や Clues の存在を確かめない。LLM が存在しない入口 ID を返した場合も、エラーや除外にはならず、entries[s.Entry] のゼロ値で空の題の行が出力される。

```go
		for i, s := range f.Steps {
			p.Blocks = append(p.Blocks, block.Block{Kind: block.Row, Basis: block.Judgment, Evidence: []string{s.Entry},
				Cells: []string{strconv.Itoa(i + 1), p.usageEntryCell(in, entries[s.Entry]), strings.Join(strings.Fields(s.Text), " ")}})
		}
```

## ブロック 2：正しい

```text
UsageEntries lists the entry points a flow can use, sorted by title. It includes every use case, plus endpoints that did not become use cases because no handler function was determined. Endpoints that come only through import are skipped.
```

判定の理由：UsageEntries は全ユースケースと、ユースケースにないエンドポイントを加えて題の順に並べ、ViaImport のエンドポイントを飛ばしており、記述どおりである。

## ブロック 3：正しい

```text
UsageFlow holds a title, a purpose, optional clues and an ordered list of UsageStep values. Clues are IDs of test functions or document sections that indicate the order. Each step refers to an entry by ID and carries a short description.
```

判定の理由：UsageFlow と UsageStep のフィールドおよびコメントと一致する。Clues は空でもよい。

## ブロック 4：正しい

```text
UsageFlowsPage returns nil when there are no flows. Otherwise it writes a heading and a note saying the order was inferred by an LLM and not verified by static analysis. Each flow then gets its own section with the purpose paragraph and a table of order, entry and action.
```

判定の理由：流れが空なら nil を返し、それ以外は見出し、注記、流れごとの節、目的の段落、順番・入口・することの表を出力しており、記述どおりである。

## ブロック 5：正しい

```text
The purpose paragraph is passed through the LLMBlock callback with judgment basis. Its evidence is the flow's clues, or the step entries when there are no clues. In the no-clue case the page adds a remark that the order comes from entry descriptions and not from tests or documents.
```

判定の理由：目的の段落は llm.Judgment で LLMBlock に渡され、根拠は Clues、空なら各段の入口になる。Clues が空のときだけ注記が加わる点もコードと一致する。

## ブロック 6：正しい

```text
The entry cell links to the use cases page at the entry's title anchor when the entry has a use case section. Otherwise it links to the API page. It also links to the source location of the entry's node.
```

判定の理由：usageEntryCell は InUseCases ならユースケースのページのアンカー、そうでなければ API のページにリンクし、さらにノードのソース位置へのリンクを並べており、記述どおりである。

