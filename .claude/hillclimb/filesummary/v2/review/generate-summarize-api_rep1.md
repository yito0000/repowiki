# generate-summarize-api（2 回目）

ソース：[internal/generate/summarize/api.go](../../../../../internal/generate/summarize/api.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 6 ブロック

## ブロック 6：細かい矛盾

```text
For a handler that is a type value, the file uses the type's ServeHTTP method as the handler source, because that method defines the input and output. Endpoints with handlers outside the structural graph are left out.
```

判定の理由：型の値のハンドラには ServeHTTP メソッドを使うという記述は、「型の ID.ServeHTTP」のノードがグラフにある場合にだけ成り立つ。埋め込みで ServeHTTP を得た型など、そのノードがない場合は型の宣言自体のソースが使われる。

```go
		if h.Kind == graph.KindType {
			if m, ok := g.Node(h.ID + ".ServeHTTP"); ok {
				h = m
			}
		}
		out = append(out, h)
```

## ブロック 1：正しい

```text
This file generates input and output descriptions for HTTP endpoints that are not tied to an API definition. An LLM reads each handler's source and writes what the request carries and what the response returns.
```

判定の理由：API 定義と結ばれていないエンドポイントについて、ハンドラのソースをプロンプトに入れ、リクエストとレスポンスの内容を LLM に説明させており、記述どおりである。

## ブロック 2：正しい

```text
UndefinedEndpoints selects endpoints that have a repository handler and no API definition, skipping endpoints registered via imports. It groups them by the package that registered them. External handlers are excluded, because their behavior cannot be read from the repository.
```

判定の理由：ViaImport のもの、EdgeSpecifies の入力辺があるもの、リポジトリのハンドラがないものを除き、Registrar のパッケージごとにまとめている。外部ハンドラを除く理由もコメントと合う。

## ブロック 3：正しい

```text
DescribeEndpoints sends up to 20 endpoints per LLM call, grouped by registering package, and stores each result in the cache. It includes the endpoints' and handlers' content hashes in the cache key, so changed source triggers a new call. When the usage monitor has stopped, it skips the call and counts it as left over.
```

判定の理由：apiChunk は 20 で、パッケージごとに分割して呼び、成功した結果を Store.Put で保存する。キーにはエンドポイントとハンドラの ContentHash が入り、Monitor.Stopped() なら呼ばずに Left を増やす。

## ブロック 4：正しい

```text
Each returned block is attached to its endpoint, and the handler IDs are added to its evidence. The result records call count, cost, rate-limited skips, and failures per package, so the caller can report them.
```

判定の理由：split がブロックを Target のエンドポイントに結び付け、ハンドラの ID を Evidence に補う。APIResult は Calls、Cost、Left と、パッケージ名付きの Failed を記録する。

## ブロック 5：正しい

```text
APICalls gives an upper bound on the number of LLM calls DescribeEndpoints may make, computed as the endpoint count per package divided by 20, rounded up. Callers can use it to estimate cost before running.
```

判定の理由：APICalls はパッケージごとのエンドポイント数を 20 で割って切り上げた値を合計しており、キャッシュを考慮しない呼び出し回数の上限になる。

