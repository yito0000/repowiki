# generate-summarize-usageflow（2 回目）

ソース：[internal/generate/summarize/usageflow.go](../../../../../internal/generate/summarize/usageflow.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 11 ブロック

## ブロック 6：細かい矛盾

```text
The JSON schema limits the output: step entries and clues are restricted to the known entry-point and clue IDs when the list is short enough, text is capped in length, and extra properties are rejected. The number of flows is capped at the flow limit.
```

判定の理由：一覧が十分短ければ ID が制限されるとあるが、手掛かりが一つもない（空の一覧の）ときは enum が付かず、スキーマ上は任意の文字列が許される。その場合も decodeUsageFlows が未知の手掛かりを捨てるので、影響は細部にとどまる。

```go
		if len(ids) > 0 && len(ids) <= llm.EnumLimit {
			s["enum"] = ids
		}
```

## ブロック 1：正しい

```text
This file asks the model, in a single call, to describe the typical orders in which a user combines several entry points to get one thing done, such as listing items, creating one, and opening its page. The result is cached.
```

判定の理由：DescribeUsageFlows は一回の Complete 呼び出しで複数の入口を使う順を書かせ、結果を Store に保存する。例もプロンプトの内容と一致する。

## ブロック 2：正しい

```text
No call is made when there are fewer than two entry points, because a single entry point has no order to describe. The call count is therefore either zero or one.
```

判定の理由：UsageFlowCalls は入口が 2 未満なら 0、それ以外は 1 を返し、0 のとき DescribeUsageFlows は呼び出さずに戻る。

## ブロック 3：正しい

```text
The prompt is built from the list of entry points, the tests and documents that may show an order (usage clues), and the use-case descriptions written for each entry point. Entry points are never dropped, even when the input budget is exceeded.
```

判定の理由：プロンプトには入口の一覧、usageClues の手掛かり、useCases の説明が入り、入口の一覧は予算の判定を通さず必ず書かれる。

## ブロック 4：正しい

```text
When the budget is tight, the prompt adds clues first and then use-case descriptions, as many as fit, and states in the prompt how many items were omitted.
```

判定の理由：fits で手掛かり、ユースケースの説明の順に収まるものだけを足し、それぞれ省いた数をプロンプトに書いている。

## ブロック 5：正しい

```text
The cache key combines the content kind, template version, page model, shared parts and the full prompt text. Any change in the inputs therefore produces a new key and a fresh call.
```

判定の理由：キーは KindUsageFlow、テンプレートの版、Models.Page、opts.Common、プロンプト全文から作られ、これらが変わればキーも変わる。

## ブロック 7：正しい

```text
The decoder discards clues that were not offered in the prompt, steps that point to unknown entry points or have empty text, and flows without a title or purpose or with fewer than two steps. At most the flow limit is kept.
```

判定の理由：decodeUsageFlows は渡していない手掛かり、未知の入口や空の文の段、題か目的のない流れ、二段未満の流れを捨て、usageFlowLimit 件までを残す。

## ブロック 8：正しい

```text
If any title, purpose or step text is longer than the maximum text length, the whole response is treated as invalid, as with block responses. The same check is applied when a cached response is read back.
```

判定の理由：題、目的、段の文のどれかが llm.MaxTextLen を超えると全体を誤りとし、キャッシュから読むときも同じ decodeUsageFlows を通す。

## ブロック 9：正しい

```text
An entry point's one-line description is taken from the command's short help, the summary or description of its OpenAPI operation, or the comment on the gRPC method, with whitespace collapsed.
```

判定の理由：entryDescription は CommandData.Short、OpenAPI 操作の Summary か Description、RPC の Comment から取り、strings.Fields で空白をまとめる。

## ブロック 10：正しい

```text
Use-case blocks are flattened to plain text without their evidence IDs before being placed in the prompt, so the model cannot cite them in the output.
```

判定の理由：blocksText は各ブロックの Text だけを並べ、根拠の ID を含めない。コメントにも根拠の ID を使わせない入力に使うとある。

## ブロック 11：正しい

```text
The result records the cache keys, the flows that were accepted, the cost, the number of calls and of calls left unrun because the monitor stopped, and any failure messages.
```

判定の理由：UsageFlowResult は Keys、Flows、Cost、Calls、Left、Failed を持ち、Left は Monitor が止まっているときに増える。

