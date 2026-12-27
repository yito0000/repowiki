# generate-summarize-usageflow（1 回目）

ソース：[internal/generate/summarize/usageflow.go](../../../../../internal/generate/summarize/usageflow.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 10 ブロック

## ブロック 1：正しい

```text
This file produces usage flows: the typical orders in which a user calls several entry points to get one thing done. It makes a single LLM call, caches the result, and validates the response before returning the flows.
```

判定の理由：DescribeUsageFlows は Complete を一回だけ呼び、結果をキャッシュし、decodeUsageFlows で検証してから返すので、記述どおりである。

## ブロック 2：正しい

```text
UsageFlowResult holds the flows, cost, number of calls made and left, and failure messages. Its Keys field records the cache key of the call that produced the result, which serves as material for the product overview key.
```

判定の理由：UsageFlowResult のフィールドと、Keys がプロダクト概要のキーの材料になるというコメントに一致する。

## ブロック 3：正しい

```text
UsageFlowCalls returns how many calls DescribeUsageFlows may make. It is zero with fewer than two entry points, because a single entry point has no order to describe, and one otherwise.
```

判定の理由：entries が 2 未満なら 0、それ以外は 1 を返すコードと、入口が一つでは順がないというコメントに一致する。

## ブロック 4：正しい

```text
DescribeUsageFlows builds the cache key from the usage-flow kind, template version, page model, common parts and the full prompt, so a change in any of these regenerates the result. A cached response is reused only if it still decodes. Otherwise the client is called with a response schema and a check function, and the response is stored.
```

判定の理由：キーは種類、テンプレートの版、Page モデル、Common、プロンプト全文から作られ、キャッシュは復号できるときだけ使われる。Schema と Check を付けた呼び出しと Put による保存も記述どおりである。

## ブロック 5：正しい

```text
If the monitor has already stopped, no call is made and the work is counted as left. A rate-limit or credits error while stopped is also counted as left rather than failed. Other call, decode or store errors are recorded in Failed.
```

判定の理由：停止済みなら呼ばずに Left を増やし、停止中のレート制限とクレジットのエラーも Left に数える。それ以外の呼び出し、復号、保存の失敗は fail で Failed に入る。

## ブロック 6：正しい

```text
decodeUsageFlows removes clue IDs that were not supplied, and steps that have no text or name an unknown entry point. It drops any flow that lacks a title or purpose or keeps fewer than two steps, and retains at most five flows. A text longer than the maximum length rejects the whole response.
```

判定の理由：未知の手掛かりと、文のない段や未知の入口の段の除去、題・目的・二段以上の条件、上限 5、長すぎる文で応答全体を誤りにする処理のすべてがコードと一致する。

## ブロック 7：正しい

```text
usageFlowSchema defines the expected JSON: at most five flows, each with a title, purpose, clues and steps. Entry and clue IDs are restricted to an enumeration only when the list is non-empty and within the enumeration limit, so decoding filters unknown IDs as well.
```

判定の理由：maxItems は 5 で、enum は ID が空でなく EnumLimit 以下のときだけ付く。復号側でも未知の ID を除いている。

## ブロック 8：正しい

```text
usageFlowPrompt always includes every entry point. It then adds clues from tests and documents, followed by use-case descriptions, as far as the token budget allows, and states how many of each were omitted. It returns the IDs of the clues actually included.
```

判定の理由：入口は必ず全部載せ、手掛かり、流れの説明の順に予算に収まるだけ足し、それぞれ省いた数を書く。返すのは実際に載せた手掛かりの ID である。

## ブロック 9：正しい

```text
entryDescription returns a one-line, author-written description of an entry point. It uses a command's short text, an OpenAPI operation's summary or description, or the .proto comment of the RPC that a gRPC service method implements.
```

判定の理由：CommandData の Short、API 操作の Summary(空なら Description)、対応する RPC の Comment を使い、空白を詰めて一行で返すので一致する。

## ブロック 10：正しい

```text
blocksText joins only the body text of blocks, one per line with whitespace collapsed. It is used for input where evidence IDs should not be exposed.
```

判定の理由：各ブロックの Text だけを空白を詰めて改行でつなぐ。根拠の ID を使わせない入力に使うというコメントとも一致する。

