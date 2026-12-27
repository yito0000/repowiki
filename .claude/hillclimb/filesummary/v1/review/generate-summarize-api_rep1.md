# generate-summarize-api（2 回目）

ソース：[internal/generate/summarize/api.go](../../../../../internal/generate/summarize/api.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 8 ブロック

## ブロック 1：正しい

```text
This file has the LLM describe the input and output of HTTP endpoints that are not linked to an API definition, using the handler source code as the grounds for each description. It also reports which endpoints qualify and how many calls the work may take.
```

判定の理由：DescribeEndpoints、UndefinedEndpoints、APICalls の役割と一致し、ハンドラのソースだけを根拠に説明させる点もプロンプトのとおり。

## ブロック 2：正しい

```text
UndefinedEndpoints selects endpoints that have no specifying API definition, are not registered through an import judged as not exposed, and have handlers declared in the repository. It groups them by the package of the registering function. External handlers are left out so that their behavior is not guessed.
```

判定の理由：ViaImport と EdgeSpecifies による除外、ハンドラがない場合の除外、Registrar の「#」より前のパッケージでのまとめ方がコードと一致する。

## ブロック 3：正しい

```text
repoHandlers returns nothing for an endpoint if any of its handlers is missing from the graph or is not a repository declaration. When a type value is registered as a handler and the type has a ServeHTTP method, that method is used in place of the type declaration.
```

判定の理由：repoHandlers はノードがない場合や DeclData でない場合に nil を返し、型の場合は ServeHTTP メソッドがあれば置き換えるので正しい。

## ブロック 4：正しい

```text
DescribeEndpoints processes packages in sorted order and makes one call for up to 20 endpoints of a package. The prompt asks for what each request carries and what each response returns, including the main status codes, based only on the given handler source. That source is passed as repository input.
```

判定の理由：パッケージを sort.Strings で並べ、apiChunk=20 ごとに一回呼び、ソースを repoInput で渡しており、プロンプトの内容も記述と一致する。

## ブロック 5：正しい

```text
Results are cached per chunk. The cache key combines the common parts, such as the template version and page model, with the content hashes of the endpoint nodes and their handlers. A cache hit is used without calling the LLM.
```

判定の理由：キーはチャンクごとに templateVersion、Models.Page、Common とエンドポイントおよびハンドラの ContentHash から作られ、ヒット時は LLM を呼ばずに continue する。

## ブロック 6：正しい

```text
Blocks without a target are dropped, and each remaining block always gets the endpoint's handlers added to its evidence. Chunks skipped or cut off by a usage limit are counted as left over, while other errors are recorded as failures and processing continues.
```

判定の理由：split は Target が空のブロックを捨てて不足するハンドラを根拠に加え、利用上限による停止は Left、その他のエラーは Failed に記録して処理を続ける。

## ブロック 7：正しい

```text
APIResult holds the description blocks per endpoint node ID, the cache keys used as material for the product overview key, the cost, the numbers of calls made and left over, and the failures.
```

判定の理由：APIResult の Keys、Endpoints、Cost、Calls、Left、Failed の各フィールドとコメントに一致する。

## ブロック 8：正しい

```text
APICalls returns the upper bound on the number of calls DescribeEndpoints may make, counting one call per 20 eligible endpoints in each package.
```

判定の理由：APICalls はパッケージごとに対象エンドポイント数を 20 で割って切り上げた値を合計しており、記述と一致する。

