# api-definition-analysis Specification

## Purpose
リポジトリ内の API 定義（OpenAPI 定義と `.proto`）を読み、構造グラフに入れる。
定義とコードの入口を結び、API 仕様の入出力の根拠にする。

## Requirements

### Requirement: OpenAPI 定義のオペレーション

OpenAPI 3 と Swagger 2 の定義ファイルのパスとオペレーションをノードにし、リクエストとレスポンスのスキーマの名前と、オペレーションの説明を属性に持たせなければならない（SHALL）。

#### Scenario: openapi.yaml の GET

- **WHEN** `api/openapi.yaml` に `paths./orders/{id}.get` があり、レスポンスが `Order` のスキーマを参照する
- **THEN** `GET /orders/{id}` のオペレーションのノードが、レスポンスのスキーマ `Order` を属性に持って入る

### Requirement: OpenAPI とエンドポイントの結び付き

OpenAPI のオペレーションのメソッドとパスが、コードから検出したエンドポイントのメソッドとパスに一致すれば、両者を結ぶ辺を入れなければならない（SHALL）。
パスのパラメータは名前の違いを無視して比べなければならない（SHALL）。

#### Scenario: パラメータ名が違う

- **WHEN** OpenAPI に `GET /orders/{orderId}`、コードに `GET /orders/{id}` がある
- **THEN** 両者を結ぶ辺がある

### Requirement: .proto のサービス

`.proto` のサービスとメソッドをノードにし、リクエストとレスポンスのメッセージの名前を属性に持たせなければならない（SHALL）。
コードから検出した gRPC のサービスと名前が一致すれば、両者を結ぶ辺を入れなければならない（SHALL）。

#### Scenario: OrderService

- **WHEN** `proto/order.proto` に `service OrderService { rpc Get(GetRequest) returns (Order); }` があり、コードで `RegisterOrderServiceServer` が呼ばれている
- **THEN** `OrderService.Get` のノードがあり、コードの `OrderService` のサービスのノードと結ばれている
