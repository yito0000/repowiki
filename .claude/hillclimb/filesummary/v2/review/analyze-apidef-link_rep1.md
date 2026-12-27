# analyze-apidef-link（2 回目）

ソース：[internal/analyze/apidef/link.go](../../../../../internal/analyze/apidef/link.go)、[internal/analyze/apidef/proto.go](../../../../../internal/analyze/apidef/proto.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 3：重い矛盾

対象：`internal/analyze/apidef/link.go`

```text
Operations with method ANY match endpoints of any method at the same normalized path, so a wildcard endpoint is linked to every operation with that path.
```

判定の理由：「メソッドが ANY のオペレーションが任意のメソッドのエンドポイントに一致する」は向きが逆で、実際はメソッドが ANY のエンドポイントが任意のメソッドのオペレーションと結ばれる。オペレーション側が ANY の場合、探すキーは ANY だけなので、GET などのエンドポイントには一致しない。

```go
		for _, m := range []string{d.Method, "ANY"} {
			for _, id := range endpoints[key{m, p}] {
```

## ブロック 1：正しい

対象：`internal/analyze/apidef/link.go`

```text
link.go connects parsed API definitions to endpoints in the graph. It links OpenAPI operations to matching endpoints by method and normalized path, and links gRPC methods to services by name.
```

判定の理由：Link は OpenAPI のオペレーションをメソッドと正規化したパスで、gRPC のメソッドをサービス名でそれぞれ結んでおり、記述どおりである。

## ブロック 2：正しい

対象：`internal/analyze/apidef/link.go`

```text
NormalizePath makes paths comparable by replacing parameter names (such as {id}, :id, and wildcards) with a placeholder and trimming a trailing slash.
```

判定の理由：paramRe が {id}、:id、名前付きワイルドカードを {} に置き換え、TrimRight が末尾の / を取り除くので、記述どおりである。

## ブロック 4：正しい

対象：`internal/analyze/apidef/proto.go`

```text
proto.go parses .proto files and turns each RPC method of a service into an RPC method node. It does not follow imports or resolve message types.
```

判定の理由：parseProto は .proto を解析してサービスの各 RPC を KindRPCMethod のノードにし、import の追跡や型の解決を行うコードはない。

## ブロック 5：正しい

対象：`internal/analyze/apidef/proto.go`

```text
Each RPC node records its file, package, service, method, request and response types, streaming flags, and leading comment, and is sorted by ID for stable output.
```

判定の理由：RPCMethodData に挙げられた項目がすべて設定され、コメントもあれば記録され、最後に sort.Slice で ID 順に並べられる。

## ブロック 6：正しい

対象：`internal/analyze/apidef/proto.go`

```text
The package name is set after the walk so that a package statement placed after the services still applies to every method.
```

判定の理由：proto.Walk の後のループで全ノードの Package を pkg に設定し直しているため、package 文がサービスの後にあっても全メソッドに反映される。

