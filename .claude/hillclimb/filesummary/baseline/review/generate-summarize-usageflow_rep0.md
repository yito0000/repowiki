# generate-summarize-usageflow（1 回目）

ソース：[internal/generate/summarize/usageflow.go](../../../../../internal/generate/summarize/usageflow.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
This file produces the usage flows of the application: typical orders in which a user calls several entry points (commands, endpoints, gRPC methods) to get one thing done. It makes one LLM call for all entry points and caches the result.
```

判定の理由：DescribeUsageFlows は全入口を一つのプロンプトにまとめて Complete を一回だけ呼び、結果を Store に保存しており、記述と一致する。

## ブロック 2：正しい

```text
DescribeUsageFlows returns early when there are fewer than two entries, because a single entry has no order. UsageFlowCalls reports this as zero or one possible call. The cache key combines the kind, template version, page model, common parts and the full prompt, so any input change causes regeneration.
```

判定の理由：UsageFlowCalls は入口が二つ未満なら 0、それ以外は 1 を返し、0 なら早期に戻る。キーは種別、テンプレート版、Page モデル、Common、プロンプト全文から作られ、記述どおりである。

## ブロック 3：正しい

```text
On a cache hit the stored response is decoded and returned without a call. If the monitor has stopped, the work is counted as left. A rate-limit or credits error after a stop is also counted as left, and other errors go to Failed. A valid response is stored with its cost, and the result records the call count and cost.
```

判定の理由：キャッシュの復号、停止時の Left 加算、停止後のレート制限・クレジットエラーの Left 扱い、その他のエラーの Failed 追加、応答と費用の保存は、いずれもコードと一致する。

## ブロック 4：正しい

```text
decodeUsageFlows validates the response. It drops clues and steps that were not offered, and steps with empty text. It drops flows that lack a title or purpose or have fewer than two steps, and keeps at most five flows. A text longer than llm.MaxTextLen makes the whole response invalid.
```

判定の理由：渡していない手掛かりと入口、空の段、題や目的のない流れ、二段未満の流れを捨て、最大五つを残す。MaxTextLen を超える文があれば全体をエラーにしており、記述どおりである。

## ブロック 5：正しい

```text
usageFlowSchema builds the JSON schema for the response: up to five flows, each with a title, purpose, clue IDs and steps made of an entry ID and text. IDs become enums when their count is within the enum limit.
```

判定の理由：スキーマは maxItems が 5 の flows で、各流れは title、purpose、clues、steps(entry と text)を持つ。ID は数が EnumLimit 以下のとき enum になり、記述と一致する。

## ブロック 6：正しい

```text
usageFlowPrompt lists every entry point with a one-line description, then adds clue tests and documents, then the use-case descriptions of each entry, as far as the input token budget allows. It never omits entries, notes how many clues or descriptions were left out, and returns the IDs of the clues it included.
```

判定の理由：入口はすべて載せ(説明があれば一行で添える)、手掛かり、ユースケースの説明の順に予算に収まる分だけ足す。省いた数を書き、載せた手掛かりの ID を返す点も一致する。

## ブロック 7：正しい

```text
entryDescription takes the one-line description written by the entry's author: a command's short text, an OpenAPI operation's summary or description, or the comment of a .proto RPC method. blocksText joins block texts without evidence IDs so that the model cannot use them.
```

判定の理由：entryDescription は CommandData の Short、OpenAPI 操作の Summary か Description、RPC メソッドの Comment を使う。blocksText は本文だけを連結し根拠の ID を含めないので、記述どおりである。

