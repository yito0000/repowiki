# generate-summarize-api（1 回目）

ソース：[internal/generate/summarize/api.go](../../../../../internal/generate/summarize/api.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
This file describes the input and output of HTTP endpoints that have no API definition. It asks the LLM to read each endpoint's handler source and explain what the request carries and what the response returns.
```

判定の理由：API 定義と結ばれていないエンドポイントについて、ハンドラのソースを渡してリクエストとレスポンスを LLM に説明させており、記述どおりである。

## ブロック 2：正しい

```text
UndefinedEndpoints selects the endpoints to describe. It skips endpoints that are linked by an API definition, endpoints registered only via import, and endpoints whose handlers are not declared in the repository, because external handlers would require guessing their behavior.
```

判定の理由：UndefinedEndpoints は EdgeSpecifies の入る辺があるもの、ViaImport のもの、repoHandlers が空になるもの(外部ハンドラ)を除外しており、理由もコメントと一致する。

## ブロック 3：正しい

```text
repoHandlers resolves each handler of an endpoint to a repository declaration. When a handler is a type value, its ServeHTTP method is used instead, since that method determines the input and output.
```

判定の理由：repoHandlers は EdgeHandles の先を宣言ノードに解決し、型の場合は ServeHTTP メソッドのノードに置き換えており、記述と一致する。

## ブロック 4：正しい

```text
DescribeEndpoints groups endpoints by the package that registers them and sends them in chunks of up to 20 per LLM call. Each cache key combines the shared prompt parts, the endpoint IDs, and the content hashes of the endpoints and handlers.
```

判定の理由：登録した関数のパッケージごとにまとめ、apiChunk=20 ごとに呼び出している。キーには opts.Common、エンドポイント ID、エンドポイントとハンドラの内容ハッシュが含まれる。

## ブロック 5：正しい

```text
Before calling the LLM, each chunk checks the cache and reuses stored blocks when present. If the monitor has stopped, the chunk is counted as left and skipped. Rate-limit or credit errors after a stop are also counted as left, and other errors are recorded as failures.
```

判定の理由：キャッシュ確認、Monitor.Stopped の確認、LLM 呼び出しの順で処理される。停止後の ErrRateLimited と ErrCreditsRequired は Left に、それ以外のエラーは Failed に入る。

## ブロック 6：正しい

```text
Returned blocks are assigned to their endpoint targets, and each block's evidence is extended with the handler IDs of that endpoint so every description points back to its source.
```

判定の理由：split は Target ごとに res.Endpoints へブロックを追加し、handlersOf のハンドラ ID が根拠になければ補っており、記述どおりである。

## ブロック 7：正しい

```text
APICalls gives an upper bound on the number of LLM calls DescribeEndpoints may make. It is the sum over packages of the endpoint count divided by 20, rounded up.
```

判定の理由：APICalls はパッケージごとに (len(eps)+apiChunk-1)/apiChunk を合計しており、20 で割って切り上げた値の和という上限の説明と一致する。

