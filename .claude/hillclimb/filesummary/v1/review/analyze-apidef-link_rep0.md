# analyze-apidef-link（1 回目）

ソース：[internal/analyze/apidef/link.go](../../../../../internal/analyze/apidef/link.go)、[internal/analyze/apidef/proto.go](../../../../../internal/analyze/apidef/proto.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 7 ブロック

## ブロック 2：細かい矛盾

対象：`internal/analyze/apidef/link.go`

```text
`NormalizePath` makes paths comparable regardless of parameter names and trailing slashes. It rewrites `{id}`, `:id`, `{id...}`, chi's regex parameters and named wildcards such as `*filepath` to `{}`, and leaves the root `/` intact. A bare `*`, the notation for prefix registration, is not treated as a parameter.
```

判定の理由：chi の正規表現パラメータを {} に書き換えるという主張は、{id:[0-9]{3}} のように正規表現の中に波括弧を含む場合に成り立たない。\{[^}]*\} は最初の } で止まるため、結果は {} ではなく {}} になる。{id:[0-9]+} などの通常の形では正しい。

```go
var paramRe = regexp.MustCompile(`\{[^}]*\}|:[A-Za-z_][A-Za-z0-9_]*|\*[A-Za-z_][A-Za-z0-9_]*`)
```

## ブロック 1：正しい

対象：`internal/analyze/apidef/link.go`

```text
Connects API definitions to the parts of the code graph they specify, by adding `specifies` edges from OpenAPI operations to endpoints and from .proto methods to gRPC services.
```

判定の理由：Link は OpenAPI のオペレーションからエンドポイントへ、.proto のメソッドから gRPC サービスへ EdgeSpecifies の辺を張っており、記述どおりである。

## ブロック 3：正しい

対象：`internal/analyze/apidef/link.go`

```text
`Link` indexes endpoints by method and normalized path, then matches each operation against both its own method and `ANY`. An endpoint registered as `ANY` is therefore linked to operations of every method.
```

判定の理由：エンドポイントはメソッドと正規化したパスをキーに索引され、各オペレーションは自身のメソッドと ANY の両方で検索されるため、記述どおりである。

## ブロック 4：正しい

対象：`internal/analyze/apidef/link.go`

```text
RPC methods are linked to services by service name alone; the .proto package is not compared. If several service nodes share a name, each of them receives an edge. Nodes without the expected data type are skipped.
```

判定の理由：services は d.Name だけをキーとし、d.Service で検索して該当する全 ID に辺を張る。パッケージは比較されず、データ型が合わないノードは飛ばされる。

## ブロック 5：正しい

対象：`internal/analyze/apidef/proto.go`

```text
Parses a .proto file and turns each service method into an RPC method node. Imports are not followed and types are not resolved.
```

判定の理由：parseProto は .proto を解析してサービスの各 RPC をノードにしており、import を辿る処理も型を解決する処理もない。

## ブロック 6：正しい

対象：`internal/analyze/apidef/proto.go`

```text
Each node records the file, package, service, method, request and response type names, client and server streaming flags, and the trimmed comment on the RPC if there is one. Its name is `Service.Method` and its location is the line of the RPC declaration.
```

判定の理由：RPCMethodData の各フィールド、TrimSpace されたコメント、s.Name + "." + rpc.Name の名前、rpc.Position.Line の位置のいずれもコードと一致する。

## ブロック 7：正しい

対象：`internal/analyze/apidef/proto.go`

```text
The package name is assigned to all nodes again after the walk, so the result is the same even when the `package` statement follows a service. Nodes are sorted by ID for a stable order, and a parse failure is returned as an error.
```

判定の理由：Walk の後に全ノードの Package を再代入し、ID で並べ替えて返す。解析に失敗した場合は nil と err を返しており、記述どおりである。

