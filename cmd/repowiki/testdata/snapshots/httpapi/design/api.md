# API 仕様

コードから検出したエンドポイントと gRPC のサービスの一覧。入出力は、リポジトリ内の API 定義（OpenAPI 定義と .proto）と結ばれたものは定義から、結ばれていないものはハンドラのコードを読んだ LLM の判断として書く。

## HTTP

| メソッド | パス | 登録 | ハンドラ | 入出力 | 備考 |
| --- | --- | --- | --- | --- | --- |
| ANY | `/` | [`main`](../../main.go#L20) | 外部の [`mux.Router`](https://pkg.go.dev/github.com/gorilla/mux#Router) |  | 外部のハンドラの振る舞いは書かない |
| GET | `/healthz` | [`main`](../../main.go#L20) | [`Health`](../../api/api.go#L35) |  |  |
| ANY | `/legacy/*` | [`routes`](../../main.go#L13) | [`Handler`](../../legacy/legacy.go#L7) |  |  |
| ANY | `/legacy/orders` | [`Handler`](../../legacy/legacy.go#L7) |  |  |  |
| GET | `/orders` | [`routes`](../../main.go#L13) | [`orders.List`](../../api/api.go#L20) |  |  |
| POST | `/orders` | [`routes`](../../main.go#L13) | [`orders.Create`](../../api/api.go#L24) |  |  |
