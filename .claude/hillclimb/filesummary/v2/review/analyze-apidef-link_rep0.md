# analyze-apidef-link（1 回目）

ソース：[internal/analyze/apidef/link.go](../../../../../internal/analyze/apidef/link.go)、[internal/analyze/apidef/proto.go](../../../../../internal/analyze/apidef/proto.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

対象：`internal/analyze/apidef/link.go`

```text
Links API operations and endpoints, and gRPC RPC methods and services, by adding specifies edges in the graph. It also normalizes URL paths so that parameter names and trailing slashes do not affect matching.
```

判定の理由：Link は API オペレーションからエンドポイントへ、RPC メソッドからサービスへ specifies の辺を張り、NormalizePath はパラメータ名と末尾の / の違いを吸収しており、記述どおりである。

## ブロック 2：正しい

対象：`internal/analyze/apidef/link.go`

```text
NormalizePath replaces path parameters such as {id}, :id, {id...}, chi-style regex params, and named wildcards with a placeholder, then trims trailing slashes. Unnamed asterisks are not treated as parameters.
```

判定の理由：paramRe が {…}、:name、*name を {} に置き換えた後に末尾の / を TrimRight で除いており、名前のない * は正規表現に一致しないため、記述どおりである。

## ブロック 3：正しい

対象：`internal/analyze/apidef/link.go`

```text
Link indexes endpoints by method and normalized path, then connects each OpenAPI operation to endpoints with the same method, and also to endpoints registered with method ANY.
```

判定の理由：エンドポイントは method と正規化済みパスをキーに索引化され、各オペレーションについて d.Method と "ANY" の両方で検索して辺を張るため、記述どおりである。

## ブロック 4：正しい

対象：`internal/analyze/apidef/link.go`

```text
For .proto RPC methods, Link connects each method to every service node whose name matches the method's service name. Type resolution and imports are not involved.
```

判定の理由：services を名前で索引化し、d.Service と一致するすべてのサービスノードへ辺を張っている。型の解決や import の処理は行っていない。

## ブロック 5：正しい

対象：`internal/analyze/apidef/proto.go`

```text
Parses a .proto file and turns each RPC method of its services into an RPC method graph node. It records the package, request and response types, streaming flags, and comments, without following imports or resolving types.
```

判定の理由：parseProto はサービス内の各 RPC をノードにし、パッケージ、リクエストとレスポンスの型、ストリーミングの有無、コメントを記録する。import の追跡や型の解決は行っていない。

## ブロック 6：正しい

対象：`internal/analyze/apidef/proto.go`

```text
Nodes are sorted by ID so output is deterministic. The package name is applied after the walk, so a package statement placed after the services still applies to every method.
```

判定の理由：Walk の後に全ノードの Package を pkg で上書きし、最後に ID 順で sort.Slice しているため、記述どおりである。

