# Proposal

## Why

API 仕様は、外部に公開するエンドポイントとその入出力を示す設計書である（[生成する文書](../../../docs/design/documents.md)）。
エンドポイントのノードは `add-entrypoint-config-extraction` で入ったが、それを一覧にするページと、OpenAPI 定義や `.proto` との結び付きがまだない。
import するだけで登録される `/debug/pprof/` のようなエンドポイントは、文書に載らないと運用やセキュリティの面で見落としにつながる
（[入口と設定の抽出](../../../docs/design/entrypoints.md)）。
roadmap の七番めの項目のうち、LLM の判断の比重がもっとも小さいものから着手する。

## What Changes

- OpenAPI 定義（`openapi.yaml`、`swagger.json` など）のパスとオペレーション、`.proto` のサービスとメソッドを構造グラフに入れる。
  それぞれをエンドポイントと gRPC のサービスのノードに結ぶ
- `design/api.md` を作る。HTTP のエンドポイントをメソッドごとの行で、gRPC のサービスをメソッドごとの行で一覧にする
- import による登録のエンドポイントは、公開の判定に応じて、API 仕様に載せるか、パッケージのページの注意点に書く
- 外部のハンドラについては各メソッドが何をするかを書かず、doc コメントが仕様書に触れている場合に限りリンクを置く
- 前置きを特定できないエンドポイントは、そのことを行に書く

## Non-goals

- OpenAPI 定義や `.proto` をコードから生成すること
- OpenAPI の `$ref` の外部ファイル（URL）の解決。リポジトリ内の相対パスだけを辿る
- GraphQL のスキーマと、gRPC-Gateway の HTTP の対応付け（`google.api.http`）
- リクエストとレスポンスのスキーマの各フィールドの表。スキーマとメッセージの名前までを載せる
- OpenAPI とコードの食い違いを `check` の報告にすること。3.1 で数を測ってから別の change で決める

## Capabilities

### New Capabilities

- `api-definition-analysis`: OpenAPI 定義と `.proto` を読み、構造グラフに入れて、コードの入口と結ぶ
- `api-spec-doc`: 設計書「API 仕様」のページの中身を扱う

### Modified Capabilities

- `code-structure-docs`: 公開されない import による登録を、パッケージのページの注意点に書く（`add-code-structure-pages` で導入）

## Impact

- 新設ファイル:
  - `internal/analyze/apidef/openapi.go`（OpenAPI 3 と Swagger 2）、`internal/analyze/apidef/proto.go`（`.proto`）
  - `internal/analyze/apidef/link.go`（エンドポイントと gRPC のサービスへの辺）と各 `_test.go`、`internal/analyze/apidef/testdata/`
  - `internal/designdoc/api.go`（API 仕様のページ）、`internal/summarize/api.go`（結ばれていないエンドポイントの入出力の説明）
- 更新ファイル:
  - `internal/graph/graph.go`、`internal/graph/data.go`、`internal/graph/id.go`（ノードの種類 `api-operation`、`rpc-method`、辺の種類 `specifies`）
  - `cmd/repowiki/check.go` の `analyzeRepo`（apidef の解析を呼ぶ）、`cmd/repowiki/llm.go`（入出力の説明の呼び出し）
  - `internal/render/pages.go`（パッケージのページの注意点）、`internal/render/site.go`（`api.md` を足す）
  - `README.md`（構成の一覧と出力されるページ）
  - `go.mod`、`go.sum`（`.proto` の読み取りに `github.com/emicklei/proto` を追加）
- golden の再生成:
  - `internal/designdoc/testdata/api.md` を新設する
  - `internal/render/testdata/golden` は変わらない（注意点は `internal/render/site_test.go` の個別のケースで確かめる）
- 出力・設定の形の変更: wiki に `design/api.md` が増える。`.repowiki/` の設定項目は増えない
- 後続 proposal への引き継ぎ:
  - オペレーションとエンドポイントの辺は、`add-usecase-and-business-logic-docs` がユースケースの名前の手がかりに使える
  - OpenAPI とコードの食い違いの数（3.1）は、`check` の報告に足すかを決める材料として design.md に残す
- 前提：`add-entrypoint-config-extraction`（実装済み）
