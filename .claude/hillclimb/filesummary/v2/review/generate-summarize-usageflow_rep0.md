# generate-summarize-usageflow（1 回目）

ソース：[internal/generate/summarize/usageflow.go](../../../../../internal/generate/summarize/usageflow.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 4 ブロック

## ブロック 1：正しい

```text
This file builds the usage-flow part of the design wiki. It asks the LLM once for a few typical orders in which someone uses several entry points to finish one task, and caches the result.
```

判定の理由：DescribeUsageFlows は Client.Complete を一回だけ呼び、複数の入口を使う代表的な順を書かせ、結果を Store.Put でキャッシュしており、記述と一致する。

## ブロック 2：正しい

```text
DescribeUsageFlows returns early when there are fewer than two entry points, since a single entry point has no order. Otherwise it keys the cache on the prompt text and shared inputs, so any change to the inputs produces a new result.
```

判定の理由：入口が二つ未満なら UsageFlowCalls が 0 を返して早期に戻る。キーは種別、テンプレートの版、モデル、opts.Common、プロンプト全文から作るので、LLM に渡す入力が変わればキーも変わる。

## ブロック 3：正しい

```text
The response is decoded and filtered: steps that reference unknown entry points or have empty text are dropped, clues not in the supplied list are removed, and flows without a title, purpose, or at least two steps are discarded. The number of flows is capped at five.
```

判定の理由：decodeUsageFlows は未知の入口や空文の段、渡していない手掛かりを除き、題・目的がない流れや二段未満の流れを捨て、usageFlowLimit = 5 で数を制限しており、記述どおりである。

## ブロック 4：正しい

```text
The prompt lists the entry points with their descriptions, then adds usage clues (tests and documents that mention them) and per-entry-point use-case text while they fit within the input token budget. It states how many items were omitted, so the model knows the input was truncated.
```

判定の理由：usageFlowPrompt は入口を説明付きで全て載せ、手掛かり、ユースケースの説明の順に usageFlowBudget に収まるものだけを足し、それぞれ省いた数をプロンプトに書いており、記述と一致する。

