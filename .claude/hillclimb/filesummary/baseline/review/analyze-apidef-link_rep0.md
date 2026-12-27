# analyze-apidef-link（1 回目）

ソース：[internal/analyze/apidef/link.go](../../../../../internal/analyze/apidef/link.go)、[internal/analyze/apidef/proto.go](../../../../../internal/analyze/apidef/proto.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 7 ブロック

## ブロック 2：細かい矛盾

対象：`internal/analyze/apidef/link.go`

```text
NormalizePath replaces path parameters with a placeholder and trims trailing slashes. It covers the {id}, :id, chi regex and *filepath wildcard styles, so paths compare equal whatever the parameter names or framework syntax. A bare * is not treated as a parameter.
```

判定の理由：「chi の正規表現を含め、フレームワークの記法によらずパスが等しくなる」という主張は、正規表現が波括弧を含む場合（例 {id:[0-9]{3}}）に成り立たない。パターンが最初の } で一致を終えるため {}} となり、{id} の正規化結果 {} と一致しない。通常の {id:[0-9]+} などでは正しい。

```go
var paramRe = regexp.MustCompile(`\{[^}]*\}|:[A-Za-z_][A-Za-z0-9_]*|\*[A-Za-z_][A-Za-z0-9_]*`)
```

## ブロック 1：正しい

対象：`internal/analyze/apidef/link.go`

```text
This file connects API definition nodes to the code-side nodes they describe. It adds specifies edges from OpenAPI operations to matching HTTP endpoints and from .proto RPC methods to matching gRPC services.
```

判定の理由：Link は OpenAPI のオペレーションからエンドポイントへ、RPC メソッドから gRPC サービスへ EdgeSpecifies の辺を張っており、記述どおりである。

## ブロック 3：正しい

対象：`internal/analyze/apidef/link.go`

```text
Link indexes endpoints by method and normalized path, then connects each API operation to endpoints with the same method. Endpoints registered with method ANY also match every operation method.
```

判定の理由：エンドポイントはメソッドと正規化したパスをキーに索引化され、各オペレーションは自身のメソッドと "ANY" の両方で検索されるため、記述どおりである。

## ブロック 4：正しい

対象：`internal/analyze/apidef/link.go`

```text
For gRPC, Link groups service nodes by name and links each RPC method to the services whose name equals the method's service. The match uses the service name only, so same-named services in different packages would all be linked.
```

判定の理由：services は d.Name をキーにまとめられ、RPC メソッドの d.Service だけで検索される。パッケージは比較しないため、同名のサービスはすべて結ばれる。

## ブロック 5：正しい

対象：`internal/analyze/apidef/proto.go`

```text
This file parses a .proto file and turns each RPC method of each service into a graph node. It does not follow imports or resolve types.
```

判定の理由：parseProto は各サービスの RPC 要素をノードにし、import を辿る処理も型を解決する処理も持たない。

## ブロック 6：正しい

対象：`internal/analyze/apidef/proto.go`

```text
parseProto uses the emicklei/proto parser and walks the definition for the package name and services. Each RPC node records the file, package, service, method, request and response types, streaming flags and the leading comment. Its location is the RPC's line.
```

判定の理由：emicklei/proto のパーサーと Walk を使い、列挙された項目を RPCMethodData に記録し、StartLine に rpc.Position.Line を設定している。

## ブロック 7：正しい

対象：`internal/analyze/apidef/proto.go`

```text
After the walk, the package name is set on all nodes, so it is correct even when the package statement comes after the services. The nodes are sorted by ID so the output is deterministic. A parse error is returned to the caller.
```

判定の理由：Walk の後に全ノードの Package を pkg で上書きし、ID で並べ替えて返す。パースエラーは return nil, err で呼び出し元に返される。

