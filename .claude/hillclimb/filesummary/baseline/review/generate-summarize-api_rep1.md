# generate-summarize-api（2 回目）

ソース：[internal/generate/summarize/api.go](../../../../../internal/generate/summarize/api.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
This file asks the LLM to describe the inputs and outputs of HTTP endpoints that no API definition covers. Each description is based only on the source of the handler that the repository itself declares.
```

判定の理由：UndefinedEndpoints が API 定義と結ばれたエンドポイントを除き、プロンプトにはリポジトリで宣言されたハンドラのソースだけを根拠にするよう書かれており、記述と一致する。

## ブロック 2：正しい

```text
UndefinedEndpoints selects the endpoints to describe and groups them by the package of the registering function. An endpoint is skipped if an API definition specifies it, if it was registered through an import, or if it has no handler declared in the repository. Handlers from outside the repository are left out so the model does not have to guess their behavior.
```

判定の理由：ViaImport、EdgeSpecifies の有無、repoHandlers が空かどうかで除外し、Registrar の # より前のパッケージでまとめており、記述どおりである。

## ブロック 3：正しい

```text
repoHandlers returns the handler nodes of an endpoint. It returns nothing if any handler is missing from the graph or is not a declaration. When a type value was registered as the handler, it uses that type's ServeHTTP method, because the method determines the input and output.
```

判定の理由：グラフにないハンドラや DeclData でないハンドラが一つでもあれば nil を返し、型のハンドラは ServeHTTP のメソッドに置き換えるので、記述と一致する。メソッドのノードがない場合に型のまま残る点は省略にとどまる。

## ブロック 4：正しい

```text
DescribeEndpoints processes packages in sorted order and sends at most 20 endpoints per call. Each prompt includes the endpoint method and path plus the handler sources. Every block returned for an endpoint has its handlers added to the evidence.
```

判定の理由：パッケージを sort.Strings で並べ、apiChunk=20 ごとに呼び出し、method、path、ハンドラのソースをプロンプトに入れ、split で各ブロックの根拠にハンドラを加えており、記述どおりである。

## ブロック 5：正しい

```text
Results are cached under a key built from the template version, the page model, the common parts, and the content hashes of the endpoints and handlers. A cache hit skips the LLM call. If the usage monitor has stopped, the call is counted as left instead of being made. Failures are collected in Failed, except rate-limit and credit errors after a stop, which count as left.
```

判定の理由：キーの材料、キャッシュヒット時の continue、Monitor.Stopped() のときの Left の加算、停止後のレート制限とクレジットのエラーを Left に数える処理が、いずれもコードと一致する。

## ブロック 6：正しい

```text
APIResult holds the cache keys, the blocks per endpoint, the total cost, the number of calls made and left, and the failure messages. The keys are used as input to the product overview key. APICalls gives the upper bound on calls by summing the number of 20-endpoint chunks across packages.
```

判定の理由：APIResult のフィールドと APICalls の切り上げ計算は記述どおりで、キーをプロダクト概要のキーの材料にすることも Keys のコメントに書かれている。

