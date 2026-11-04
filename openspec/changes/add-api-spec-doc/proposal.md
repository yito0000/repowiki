# Proposal

## Why

API 仕様は、外部に公開するエンドポイントとその入出力を示す設計書である（[生成する文書](../../../docs/design/documents.md)）。
エンドポイントのノードは `add-entrypoint-config-extraction` で入ったが、それを一覧にするページと、OpenAPI 定義や `.proto` との結び付きがまだない。
import するだけで登録される `/debug/pprof/` のようなエンドポイントは、文書に載らないと運用やセキュリティの面で見落としにつながる（[入口と設定の抽出](../../../docs/design/entrypoints.md)）。
roadmap の七番めの項目のうち、LLM の判断の比重がもっとも小さいものから着手する。

## What Changes

- OpenAPI 定義（`openapi.yaml`、`swagger.json` など）のパスとオペレーション、`.proto` のサービスとメソッドを構造グラフに入れ、エンドポイントと gRPC のサービスのノードに結ぶ
- `design/api.md` を作る。HTTP のエンドポイントをメソッドごとの行で、gRPC のサービスをメソッドごとの行で一覧にする
- import による登録のエンドポイントは、公開の判定に応じて、API 仕様に載せるか、パッケージのページの注意点に書く
- 外部のハンドラについては各メソッドが何をするかを書かず、doc コメントが仕様書に触れている場合に限りリンクを置く
- 前置きを特定できないエンドポイントは、そのことを行に書く

## Capabilities

### New Capabilities

- `api-definition-analysis`: OpenAPI 定義と `.proto` を読み、構造グラフに入れて、コードの入口と結ぶ
- `api-spec-doc`: 設計書「API 仕様」のページの中身を扱う

### Modified Capabilities

- `code-structure-docs`: 公開されない import による登録を、パッケージのページの注意点に書く（`add-code-structure-pages` で導入）

## Impact

- `internal/analyze` に OpenAPI と `.proto` の読み取りを足す
- 依存：OpenAPI の読み取りに YAML と JSON、`.proto` の読み取りに構文解析のライブラリを一つ追加する
- 前提：`add-entrypoint-config-extraction`
