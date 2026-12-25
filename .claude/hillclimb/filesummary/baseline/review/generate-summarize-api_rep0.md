# generate-summarize-api（1 回目）

ソース：[internal/generate/summarize/api.go](../../../../../internal/generate/summarize/api.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 6 ブロック

## ブロック 6：細かい矛盾

```text
APIResult carries the cache keys, the blocks per endpoint, the cost, and the counts of calls made, calls left undone, and failures. APICalls gives the upper bound on calls by summing the endpoint count of each package divided by the chunk size, rounded up.
```

判定の理由：失敗の「件数」を持つという記述が誤りで、Failed は件数ではなくエラーメッセージの文字列スライスである。失敗が起きて Failed を参照するときに食い違うが、件数は長さから得られ、残りの記述と APICalls の説明は正しい。

```go
	Calls, Left int
	Failed      []string
```

## ブロック 1：正しい

```text
This file asks the LLM to describe the input and output of HTTP endpoints that no API definition covers. Each description is based on the source of the handler that serves the endpoint.
```

判定の理由：API 定義と結ばれていないエンドポイントの入出力を、ハンドラのソースを根拠に LLM に説明させており、記述はコードと一致する。

## ブロック 2：正しい

```text
UndefinedEndpoints selects the endpoints to describe and groups them by the package of the function that registered them. An endpoint is skipped if an API definition specifies it or if it was registered through an import judged not to be exposed. It is also skipped if its handler is not a declaration in the repository, because the code does not let the model guess the behavior of external handlers.
```

判定の理由：EdgeSpecifies の有無、ViaImport、repoHandlers が空かどうかで除外し、Registrar の # より前のパッケージごとにまとめており、記述どおりである。

## ブロック 3：正しい

```text
repoHandlers resolves an endpoint to its handler nodes. It returns nothing if any handler is missing from the graph or is not a declaration. When a type value was registered, it uses that type's ServeHTTP method in place of the type.
```

判定の理由：ハンドラがグラフにないか DeclData でなければ nil を返し、型の場合は ServeHTTP のメソッドに置き換えるので、記述どおりである。

## ブロック 4：正しい

```text
DescribeEndpoints processes the packages in sorted order and makes one call for every 20 endpoints. Each prompt gives the endpoint method and path and the handler source. The model may cite only the endpoint and handler IDs as evidence, and every handler of an endpoint is added to its block's evidence.
```

判定の理由：パッケージを整列し、20 件ごとのチャンクで呼び出す。Allowed はエンドポイントとハンドラの ID だけで、split が全ハンドラを根拠に補うため、記述どおりである。

## ブロック 5：正しい

```text
Results are cached under a key built from shared parts plus the content hash of each endpoint and handler. A cache hit skips the call. If the usage limit has stopped the run, the chunk is counted as left and not called. Other errors are recorded as failures.
```

判定の理由：キーの構成、キャッシュヒット時の省略、停止時の Left の加算、それ以外の呼び出しの失敗や保存の失敗の Failed への記録は、いずれもコードと一致する。

