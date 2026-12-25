# analyze-apidef-link（2 回目）

ソース：[internal/analyze/apidef/link.go](../../../../../internal/analyze/apidef/link.go)、[internal/analyze/apidef/proto.go](../../../../../internal/analyze/apidef/proto.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

対象：`internal/analyze/apidef/link.go`

```text
This file connects API definition nodes to implementation nodes in the graph. It provides path normalization for comparing routes and a Link step that adds specifies edges.
```

判定の理由：NormalizePath によるパスの正規化と、Link が API 定義のノードから実装側のノードへ specifies の辺を張ることは、コードと一致する。

## ブロック 2：正しい

対象：`internal/analyze/apidef/link.go`

```text
NormalizePath replaces path parameters with a common placeholder and trims trailing slashes, so paths compare equal regardless of parameter names. It recognizes brace-style, colon-style and named wildcard parameters. A bare * is not treated as a parameter.
```

判定の理由：paramRe は {…}、:name、*name を {} に置き換え、名前のない * には一致しない。末尾の / も TrimRight で取り除かれる。

## ブロック 3：正しい

対象：`internal/analyze/apidef/link.go`

```text
Link adds specifies edges from OpenAPI operations to endpoints with the same method and normalized path. Endpoints whose method is ANY match operations of any method.
```

判定の理由：オペレーションのメソッドと "ANY" の両方について、正規化したパスでエンドポイントを引いて辺を張っており、記述どおりである。

## ブロック 4：正しい

対象：`internal/analyze/apidef/link.go`

```text
Link also adds specifies edges from each .proto RPC method to the gRPC services whose name matches the method's service name. Matching is by name only, so several services with the same name all receive an edge.
```

判定の理由：services は名前ごとに ID の一覧を持ち、d.Service に一致するすべてのサービスへ辺を張るので、記述どおりである。

## ブロック 5：正しい

対象：`internal/analyze/apidef/proto.go`

```text
This file turns the RPC methods declared in a .proto file into graph nodes. It does not follow imports or resolve types.
```

判定の理由：parseProto はサービス内の rpc をノードにし、import を辿る処理も型を解決する処理も持たない。

## ブロック 6：正しい

対象：`internal/analyze/apidef/proto.go`

```text
parseProto parses the file with the emicklei/proto parser and returns an error if parsing fails. It walks the definition and creates one RPC method node per rpc in each service. Each node records the file, package, service, method, request and response types, streaming flags, and the leading comment if there is one.
```

判定の理由：emicklei/proto で解析し、失敗時はエラーを返す。rpc ごとにノードを 1 つ作り、列挙された項目とコメント（ある場合）を記録している。

## ブロック 7：正しい

対象：`internal/analyze/apidef/proto.go`

```text
The package name is filled in after the walk, so it is the same for every method even if the package statement follows the services. The nodes are sorted by ID so the output is deterministic.
```

判定の理由：Walk の後に全ノードの Package を pkg で上書きし、ID の順に並べ替えてから返しており、記述どおりである。

