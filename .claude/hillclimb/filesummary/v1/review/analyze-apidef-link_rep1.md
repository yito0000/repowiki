# analyze-apidef-link（2 回目）

ソース：[internal/analyze/apidef/link.go](../../../../../internal/analyze/apidef/link.go)、[internal/analyze/apidef/proto.go](../../../../../internal/analyze/apidef/proto.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

対象：`internal/analyze/apidef/link.go`

```text
This file connects API definitions to the implementation side of the graph. It adds specifies edges from OpenAPI operations to endpoints, and from .proto methods to gRPC services.
```

判定の理由：Link は OpenAPI のオペレーションからエンドポイントへ、RPC メソッドから gRPC サービスへ EdgeSpecifies の辺を追加しており、記述どおり。

## ブロック 2：正しい

対象：`internal/analyze/apidef/link.go`

```text
NormalizePath makes paths comparable while ignoring differences in parameter names and trailing slashes. It replaces each parameter with {} and trims trailing slashes from paths longer than one character.
```

判定の理由：NormalizePath は paramRe に一致する部分を {} に置換し、長さが 1 を超える場合に末尾の / を取り除くため、記述どおり。

## ブロック 3：正しい

対象：`internal/analyze/apidef/link.go`

```text
The recognized parameter notations are {id}, :id, {id...}, chi's {id:[0-9]+}, and the gin and echo wildcard *filepath. An unnamed *, the notation for prefix registration, is not treated as a parameter.
```

判定の理由：paramRe の正規表現は列挙された各表記に一致し、名前のない * には一致しないため、記述どおり。

## ブロック 4：正しい

対象：`internal/analyze/apidef/link.go`

```text
Link matches an operation to endpoints with the same method and normalized path. An endpoint whose method is ANY is linked to operations of any method.
```

判定の理由：Link は正規化したパスについて、オペレーションのメソッドと "ANY" の両方でエンドポイントを検索しており、記述どおり。

## ブロック 5：正しい

対象：`internal/analyze/apidef/link.go`

```text
An RPC method is linked to every service node whose name equals the method's service name. The .proto package is not compared, so services that share a name are all linked. Nodes whose data is not of the expected type are skipped.
```

判定の理由：services はサービス名だけをキーとし、一致する全ノードに辺を張る。パッケージは比較されず、型が合わないデータのノードは飛ばされるため、記述どおり。

## ブロック 6：正しい

対象：`internal/analyze/apidef/proto.go`

```text
This file turns the service methods declared in a .proto file into RPC method nodes. It does not follow imports or resolve types.
```

判定の理由：parseProto はサービス内の RPC を KindRPCMethod のノードにし、import の追跡や型の解決を行う処理はないため、記述どおり。

## ブロック 7：正しい

対象：`internal/analyze/apidef/proto.go`

```text
Each node is named Service.Method and located at the RPC's line. Its data records the file, package, service, method, request and response type names, streaming flags, and the trimmed comment if there is one.
```

判定の理由：ノードの Name、Location、RPCMethodData の各フィールド、および TrimSpace されたコメントの設定は、いずれも記述どおり。

## ブロック 8：正しい

対象：`internal/analyze/apidef/proto.go`

```text
The package name is assigned to all nodes after the walk, so the value is the same even when the package statement follows a service.
```

判定の理由：Walk の後に全ノードの Package へ pkg を代入し直しているため、package 文がサービスの後にあっても同じ値になる。

## ブロック 9：正しい

対象：`internal/analyze/apidef/proto.go`

```text
The returned nodes are sorted by ID. A parse failure is returned as an error with no nodes.
```

判定の理由：結果は sort.Slice で ID の昇順に並べられ、パース失敗時は nil とエラーが返るため、記述どおり。

