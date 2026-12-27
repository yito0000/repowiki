# generate-designdoc-usageflow（2 回目）

ソース：[internal/generate/designdoc/usageflow.go](../../../../../internal/generate/designdoc/usageflow.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 4 ブロック

## ブロック 1：正しい

```text
This file builds the usage-flows page, which shows how a user chains several entry points (use cases or endpoints) to finish one task. The flows are written by an LLM and are not verified by static analysis.
```

判定の理由：UsageFlowsPage は LLM が書いた Flows からページを組み立て、本文でも順序を静的解析で確かめていないと明記しており、記述と一致する。

## ブロック 2：正しい

```text
UsageEntries lists the possible entry points in title order. It starts from the use cases and adds endpoints that are not already use cases, so callers can see the order of calls without needing to know what each handler does.
```

判定の理由：UsageEntries は ucs を先に入れ、seen にないエンドポイントを加えて Title 順に並べる。ViaImport などの除外に触れていないのは省略であり、誤りではない。

## ブロック 3：正しい

```text
UsageFlowsPage returns nil when there are no flows. Otherwise it writes one section per flow with a table of numbered steps, and each step links to the entry's page and source. If a flow has no clues from tests or docs, the page says the order was guessed from the entry descriptions.
```

判定の理由：Flows が空なら nil を返し、流れごとに見出しと番号付きの表を書き、Clues が空なら入口の説明から推測した順だと記す。各段の入口欄にはページとソースへのリンクが付く。

## ブロック 4：正しい

```text
usageEntryCell builds the entry cell of each step. It links to the use-case section when the entry has one, otherwise to the API page, and adds a link to the source line where the endpoint is registered or defined.
```

判定の理由：InUseCases が真ならユースケースのページの節へ、そうでなければ APIPath へリンクし、ノードのファイルと開始行へのソースリンクを添えており、コードと一致する。

