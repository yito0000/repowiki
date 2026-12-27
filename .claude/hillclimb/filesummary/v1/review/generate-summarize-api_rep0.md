# generate-summarize-api（1 回目）

ソース：[internal/generate/summarize/api.go](../../../../../internal/generate/summarize/api.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
This file has the LLM describe the input and output of HTTP endpoints that are not tied to an API definition, using the handler source as evidence. It selects the eligible endpoints, batches and caches the calls, and reports an upper bound on the number of calls.
```

判定の理由：API 定義と結ばれていないエンドポイントの選別、20 件ごとの呼び出しとキャッシュ、APICalls による上限の算出は、いずれもコードと一致する。

## ブロック 2：正しい

```text
`UndefinedEndpoints` groups target endpoints by the package of the function that registered them. An endpoint qualifies only if no API definition specifies it, it is not a registration through an import judged as not exposed, and its handler is a declaration in the repository. External handlers are excluded so that their behavior is not guessed.
```

判定の理由：Registrar の # より前の部分でグループ化し、EdgeSpecifies・ViaImport・repoHandlers の結果で除外する処理と一致する。外部ハンドラを除く理由もコメントにある。

## ブロック 3：正しい

```text
`repoHandlers` returns nothing for an endpoint if any of its handlers is missing from the graph or has no declaration data. When a type value was registered as the handler, its `ServeHTTP` method is used in place of the type declaration if that method exists, because the method determines the input and output.
```

判定の理由：ハンドラが一つでもグラフにないか DeclData を持たなければ nil を返し、型のハンドラは ServeHTTP があればそれに置き換えるので、記述どおりである。

## ブロック 4：正しい

```text
`DescribeEndpoints` processes packages in sorted order and makes one call for every chunk of up to 20 endpoints. The prompt asks for one short block per endpoint covering the request parameters and body, the response and its main status codes, based only on the handler source. The handler IDs are added to each targeted block's evidence if the model left them out, and blocks without a target are dropped.
```

判定の理由：パッケージのソート、20 件ごとのチャンク、プロンプトの内容、根拠へのハンドラの追加、Target が空のブロックの破棄は、いずれもコードと一致する。

## ブロック 5：正しい

```text
The cache key combines the common parts, such as the template version, page model and shared options, with the content hashes of the endpoint nodes and their handlers. A cached entry is reused without a call. All keys are recorded in the result, and according to the field comment they feed the product overview's cache key.
```

判定の理由：キーはテンプレート版、ページ用モデル、opts.Common と、エンドポイントとハンドラの内容ハッシュから作られる。キャッシュの再利用、Keys への記録、フィールドコメントの内容も一致する。

## ブロック 6：正しい

```text
Once the monitor reports a stop, uncached chunks are counted in `Left` instead of being called. A rate-limit or credits-required error during a stop is counted the same way. Other call errors, and failures to store a result, are recorded in `Failed` per package without aborting the run; blocks from a response that could not be stored are still used.
```

判定の理由：停止後の未キャッシュのチャンクと、停止中の ErrRateLimited・ErrCreditsRequired は Left に数えられる。その他のエラーと保存の失敗は Failed に記録されて処理が続き、保存に失敗しても split でブロックが使われる。

## ブロック 7：正しい

```text
`APICalls` sums, over the packages, the number of 20-endpoint chunks. It is an upper bound on the calls `DescribeEndpoints` can make, since cached chunks need no call.
```

判定の理由：APICalls はパッケージごとに 20 件単位で切り上げたチャンク数を合計する。キャッシュ済みのチャンクは呼び出されないので、上限であるという説明も正しい。

