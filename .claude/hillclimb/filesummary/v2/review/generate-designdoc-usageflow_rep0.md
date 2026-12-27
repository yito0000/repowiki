# generate-designdoc-usageflow（1 回目）

ソース：[internal/generate/designdoc/usageflow.go](../../../../../internal/generate/designdoc/usageflow.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 4 ブロック

## ブロック 1：正しい

```text
This file builds the design wiki page for usage flows, which shows the order in which a user calls several entry points to finish one task. The flows are written by an LLM, so the page presents them as likely sequences rather than statically verified ones.
```

判定の理由：UsageFlowsPage は LLM が書いた流れからページを組み立て、冒頭の段落で、LLM の推測であり静的解析では確かめていないと明記しているため、記述どおりである。

## ブロック 2：正しい

```text
The entry list combines use cases with endpoints that were not turned into use cases, because the order of calls matters even when the handler's internals are unknown. Entries are sorted by title, and endpoints imported from elsewhere are skipped.
```

判定の理由：UsageEntries はユースケースに、ユースケースにならなかったエンドポイントを加え、ViaImport のものを飛ばし、Title の順に並べて返すため、記述どおりである。

## ブロック 3：正しい

```text
Each flow is a title, a purpose, optional clue node IDs from tests or docs, and an ordered list of steps that reference entry IDs. When no clues exist, the page marks the order as inferred from entry descriptions.
```

判定の理由：UsageFlow と UsageStep のフィールドは記述と一致し、Clues が空のときは入口の説明から推測した順である旨の段落が加わる。

## ブロック 4：正しい

```text
Each entry cell links to the detailed page for that entry, either the use cases page anchor or the API page, and to its source location. If there are no flows, no page is produced.
```

判定の理由：usageEntryCell は InUseCases に応じてユースケースのページのアンカーか API のページへのリンクと、ソースへのリンクを並べ、Flows が空なら UsageFlowsPage は nil を返す。

