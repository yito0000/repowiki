# generate-summarize-usageflow（2 回目）

ソース：[internal/generate/summarize/usageflow.go](../../../../../internal/generate/summarize/usageflow.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
This file produces usage flows: the typical orders in which a user goes through several entry points of the application to get one thing done. It builds one prompt, asks the LLM once, validates the answer, and caches the result.
```

判定の理由：DescribeUsageFlows はプロンプトを一つ作り、Complete を一回呼び、decodeUsageFlows で検証してから Store.Put で保存しており、記述どおりである。

## ブロック 2：正しい

```text
`UsageFlowCalls` reports at most one call, and none when there are fewer than two entry points, because a single entry point has no order to describe. `DescribeUsageFlows` returns an empty result in that case.
```

判定の理由：UsageFlowCalls は入口が 2 未満なら 0、それ以外は 1 を返し、0 のとき DescribeUsageFlows は空の結果を返す。

## ブロック 3：正しい

```text
The cache key covers the usage-flow kind, its template version, the page model, the common parts and the full prompt, so a change to any of these inputs regenerates the flows. A cached entry is used only if it still decodes against the current entry points and clues.
```

判定の理由：キーは KindUsageFlow、テンプレートの版、Models.Page、Common、プロンプト全文から作られ、キャッシュは decodeUsageFlows が成功したときだけ使われる。

## ブロック 4：正しい

```text
If the monitor has already stopped, or the call fails with a rate-limit or credits error while the monitor is stopped, the work is counted in `Left` rather than as a failure. Other call, decode or cache-write errors are recorded in `Failed`.
```

判定の理由：停止済みの場合と、停止中のレート制限・クレジット不足のエラーは Left に数えられ、その他の呼び出し、デコード、保存のエラーは fail で Failed に入る。

## ブロック 5：正しい

```text
`decodeUsageFlows` drops unknown clue IDs and any step that has no text or names an entry point that was not supplied. It keeps only flows with a title, a purpose and at least two steps, up to five of them. A title, purpose or step text longer than `llm.MaxTextLen` makes the whole response invalid.
```

判定の理由：未知の手掛かりと不正な段の除去、題・目的・二段以上の条件、上限 5 件、長すぎる文で全体を誤りにする処理は、いずれもコードと一致する。

## ブロック 6：正しい

```text
`usageFlowSchema` limits the response to five flows with a fixed set of fields. It restricts entry and clue IDs to an enumeration only when the list is non-empty and within `llm.EnumLimit`.
```

判定の理由：maxItems は usageFlowLimit(5)、additionalProperties は false で、enum は ID が 1 件以上かつ EnumLimit 以下のときだけ付く。

## ブロック 7：正しい

```text
`usageFlowPrompt` always lists every entry point, even past the input budget. It then adds clues from tests and documents, followed by the use case descriptions of the entry points, only while they fit, and states how many of each were omitted. It returns the IDs of the clues it included.
```

判定の理由：入口は予算を確認せずにすべて書かれ、手掛かり、ユースケースの説明の順に fits で収まるものだけが足される。省いた数も書かれ、載せた手掛かりの ID が返る。

## ブロック 8：正しい

```text
`entryDescription` gets a one-line, human-written description of an entry point: a command's short text, the summary or description of an OpenAPI operation, or the `.proto` comment of the RPC that a gRPC service method implements.
```

判定の理由：CommandData の Short、APIOperationData の Summary か Description、RPCMethodData の Comment から取り、空白をまとめて一行にしており、記述どおりである。

## ブロック 9：正しい

```text
`blocksText` joins only the text of blocks, with whitespace normalized. It is meant for input where evidence IDs must not be used.
```

判定の理由：各ブロックの Text だけを空白を正規化して改行でつないでおり、用途もコメントの記述と一致する。

