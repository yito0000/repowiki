# generate-summarize-usageflow（2 回目）

ソース：[internal/generate/summarize/usageflow.go](../../../../../internal/generate/summarize/usageflow.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
This file produces the application's typical usage flows: orders in which a user calls several entry points one after another to get one thing done. It asks the LLM once per run, and the result is cached.
```

判定の理由：DescribeUsageFlows は複数の入口を使う順を一回の LLM 呼び出しで書かせ、結果を Store に保存しており、記述はコードと一致する。

## ブロック 2：正しい

```text
DescribeUsageFlows builds the prompt and computes a cache key from the template version, the page model, the common parts and the full prompt. A cache hit that still decodes is returned directly. If the monitor has stopped, the work is counted as left. Otherwise it makes one LLM call with a schema and a check function, decodes the response, and stores it. Failures are recorded in the result.
```

判定の理由：キーの材料、復号できるキャッシュの返却、停止時の Left の加算、Schema と Check 付きの一回の呼び出し、復号と保存、Failed への記録は、いずれもコードどおりである。

## ブロック 3：正しい

```text
UsageFlowCalls returns 0 when there are fewer than two entry points, because a single entry point has no order, and returns 1 otherwise.
```

判定の理由：len(entries) < 2 なら 0、それ以外は 1 を返し、理由もコメントと一致する。

## ブロック 4：正しい

```text
decodeUsageFlows cleans up the response. It drops clues and entries that were not given to the model, and steps with no text. It drops flows that lack a title or purpose or have fewer than two steps, and it keeps at most five flows. A text longer than the maximum length makes the whole response invalid.
```

判定の理由：渡していない手掛かりと入口、文のない段、題か目的がない流れ、二段未満の流れを捨て、最大 5 件を残す。長すぎる文があれば応答全体をエラーにする点も正しい。

## ブロック 5：正しい

```text
usageFlowSchema builds the JSON schema for the response: an array of flows, each with a title, a purpose, clue IDs and steps made of an entry ID and a text. IDs are restricted to enums when the list is small enough, and the number of flows is capped.
```

判定の理由：スキーマの構造、EnumLimit 以下のときの enum による制限、maxItems による流れの数の上限は、コードと一致する。

## ブロック 6：正しい

```text
usageFlowPrompt writes the instructions, the glossary and the entry list with short descriptions. It then adds test and document clues, followed by the use-case descriptions, as far as the input budget allows. Entry points are never omitted. The number of omitted items is stated in the prompt, and the IDs of the clues that were included are returned.
```

判定の理由：指示、用語集、入口の一覧を必ず書き、手掛かり、ユースケースの説明の順に予算に収まるだけ足す。省いた数を書き、載せた手掛かりの ID を返す点も正しい。

## ブロック 7：正しい

```text
entryDescription takes a one-line description written by the entry's author: a command's short text, an OpenAPI operation's summary or description, or the comment on a gRPC method in the .proto file. blocksText joins only the block bodies, so the model is not given evidence IDs.
```

判定の理由：entryDescription はコマンドの Short、OpenAPI の Summary か Description、RPC の Comment を返し、blocksText は各ブロックの Text だけを連結するので、記述どおりである。

