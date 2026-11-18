# Tasks

## 1. API 定義の解析

- [ ] 1.1 `internal/graph/graph.go`、`internal/graph/data.go`、`internal/graph/id.go` を更新し、ノードの種類 `api-operation`、`rpc-method` と属性、辺の種類 `specifies` を足す。完了の判定：`go build ./...` が通る
- [ ] 1.2 `internal/analyze/apidef/openapi.go` を新設し、OpenAPI 3 と Swagger 2 の定義ファイルのパス、オペレーション、スキーマの参照の名前、説明を読む。完了の判定：1.3 のテストが通る
- [ ] 1.3 `internal/analyze/apidef/openapi_test.go` を新設し、`internal/analyze/apidef/testdata/openapi/` でテストする。完了の判定：`go test ./internal/analyze/apidef/...` が通る
  - `api/openapi.yaml` の `paths./orders/{id}.get` が、レスポンスのスキーマ `Order` を属性に持つノードになる
  - Swagger 2 の `swagger.json` も同じ形のノードになる
  - リポジトリの外を指す `$ref` は辿らず、名前だけが残る
- [ ] 1.4 `go.mod` に `github.com/emicklei/proto` を追加する。完了の判定：`go mod tidy` の後に `go build ./...` が通る
- [ ] 1.5 `internal/analyze/apidef/proto.go` を新設し、`.proto` のサービスとメソッドを読む。完了の判定：1.7 のテストが通る
- [ ] 1.6 `internal/analyze/apidef/link.go` を新設し、OpenAPI のオペレーションとエンドポイント、`.proto` のメソッドと gRPC のサービスを結ぶ辺を張る。完了の判定：1.7 のテストが通る
- [ ] 1.7 `internal/analyze/apidef/link_test.go` を新設する。完了の判定：`go test ./internal/analyze/apidef/...` が通る
  - OpenAPI の `GET /orders/{orderId}` とコードの `GET /orders/{id}` が結ばれる
  - `proto/order.proto` の `OrderService.Get` が、コードの `OrderService` のサービスのノードと結ばれる
  - メソッドが違えば結ばれない
- [ ] 1.8 `cmd/repowiki/check.go` の `analyzeRepo` を更新し、apidef の解析を呼ぶ。完了の判定：`go test ./cmd/repowiki/...` が通る

## 2. API 仕様のページ

- [ ] 2.1 `internal/designdoc/api.go` を新設し、HTTP と gRPC の一覧の行、入出力の事実の列、import による登録の載せ方、外部のハンドラの扱い、前置きを特定できない行の表示を書く。完了の判定：2.2 のテストが通る
- [ ] 2.2 `internal/designdoc/api_test.go` を新設し、golden を `internal/designdoc/testdata/api.md` に置く。完了の判定：`go test ./internal/designdoc/...` が通る
  - エンドポイントも gRPC のサービスもなければ、ページが作られない
  - ハンドラ内で `GET` と `POST` に分岐する `/orders` が二行で載る
  - pprof が公開されていると、`/debug/pprof/` が登録元 `net/http/pprof` を示して載る
  - 公開の判定が `unknown` のものは、判定できなかったことを書いて載る
  - 公開されていないと判定されたものは載らない
  - ReverseProxy を登録した `/api/` は、転送先の URL だけが載り、転送の処理は書かれない
  - 前置きを特定できない `GET /users` は、パスのまま載り、特定できなかったことが書かれる
- [ ] 2.3 `internal/summarize/api.go` を新設し、結ばれていないエンドポイントの入出力の説明を書かせる。キャッシュキーは design.md のとおりにする。完了の判定：2.4 のテストが通る
- [ ] 2.4 `internal/summarize/summarize_test.go` に、偽の LLM の実装のテストを足す。完了の判定：`go test ./internal/summarize/...` が通る
  - OpenAPI のない `POST /orders` の説明の根拠がハンドラになる
  - OpenAPI と結ばれたエンドポイントは LLM に渡されない
- [ ] 2.5 `cmd/repowiki/llm.go` を更新し、2.3 の呼び出しを足し、利用上限で止まったときの残りの数に含める。完了の判定：`go test ./cmd/repowiki/...` が通る
- [ ] 2.6 `internal/render/pages.go` を更新し、公開されない import による登録をパッケージのページの注意点に書く。完了の判定：2.7 のテストが通る
- [ ] 2.7 `internal/render/site_test.go` にテストを足す。完了の判定：`go test ./internal/render/...` が通る
  - 独自の `ServeMux` だけをサーバに渡すと、`net/http/pprof` の import がパッケージのページの注意点に載る
- [ ] 2.8 `internal/render/site.go` を更新し、API 仕様のページを足す。完了の判定：`go build ./...` が通る
- [ ] 2.9 `go test ./internal/designdoc/... ./internal/render/... -update` で golden を再生成する。完了の判定：`git diff internal/designdoc/testdata internal/render/testdata` の差分が `api.md` の追加だけである
- [ ] 2.10 `README.md` の構成の一覧に `internal/analyze/apidef` を、使い方に `design/api.md` を足す。完了の判定：目視

## 3. 結合の確認

- [ ] 3.1 OpenAPI 定義を持つ公開リポジトリで `generate` を実行し、OpenAPI のオペレーションとコードのエンドポイントの食い違い（片方にしかないもの）を数える。完了の判定：数と主な原因が design.md にある

## 4. テストの確認

- [ ] 4.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [ ] 4.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [ ] 4.3 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0 で、エンドポイントのない自分自身では `design/api.md` が作られない
