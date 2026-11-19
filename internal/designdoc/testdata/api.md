# API 仕様

コードから検出したエンドポイントと gRPC のサービスの一覧。入出力は、リポジトリ内の API 定義（OpenAPI 定義と .proto）と結ばれたものは定義から、結ばれていないものはハンドラのコードを読んだ LLM の判断として書く。

## HTTP

| メソッド | パス | 登録 | ハンドラ | 入出力 | 備考 |
| --- | --- | --- | --- | --- | --- |
| ANY | `/api/` | [`Routes`](api/routes.go) | 外部の [`httputil.NewSingleHostReverseProxy`](https://pkg.go.dev/net/http/httputil#NewSingleHostReverseProxy)（[RFC 7230](https://www.rfc-editor.org/rfc/rfc7230)） |  | 外部のハンドラの振る舞いは書かない |
| ANY | `/debug/pprof/` | import による登録（`net/http/pprof`） |  |  |  |
| ANY | `/debug/vars` | import による登録（`expvar`） |  |  | 公開されるかを静的に判定できなかった |
| GET | `/orders` | [`Routes`](api/routes.go) | [`orders`](api/orders.go) | 200 `Order[]`（[api/openapi.yaml](api/openapi.yaml)） |  |
| POST | `/orders` | [`Routes`](api/routes.go) | [`orders`](api/orders.go) | 注文の JSON を受け取り、作った注文を返す。 |  |
| GET | `/users` | [`Routes`](api/routes.go) |  |  | パスの前置きを静的に特定できないため、登録の行のパスのまま載せている |

## gRPC

| サービス | メソッド | リクエスト | レスポンス | 定義 |
| --- | --- | --- | --- | --- |
| `OrderService` | `Get` | `GetRequest` | `Order` | [proto/order.proto](proto/order.proto) |

## API 定義にだけあるもの

- `DELETE /orders/{id}`（[api/openapi.yaml](api/openapi.yaml)）はコードの入口と結び付かなかった。
