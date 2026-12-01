# Tasks

## 1. 登録の検出

- [x] 1.1 `internal/analyze/golang/testdata/stubs/mux/mux.go` を更新し、v1.8.1 と同じシグネチャの `Router` と `Route` のメソッドを足す。完了の判定：`go test ./internal/analyze/golang/...` が通る
- [x] 1.2 `internal/analyze/golang/testdata/entry/api/gorilla.go` を更新し、1.6 の各ケースの登録を書く。完了の判定：1.6 のテストが読み込める
- [x] 1.3 `internal/analyze/golang/entry/http.go` の `RouterDef` に、`Path`、`Handler`、`HandlerFunc` に当たるメソッド名の欄を足す。完了の判定：`go build ./...` が通る
- [x] 1.4 `internal/analyze/golang/entry/http.go` に、受け手の式を根元まで辿って前置きとメソッドを集める関数を足し、`walk`、`bind`、`prefixOf` で使う。完了の判定：1.6 のテストが通る
- [x] 1.5 `internal/analyze/golang/entry/http.go` の `registration` を更新し、`Route` の登録を扱い、メソッドの共通部分を取る。完了の判定：1.6 のテストが通る
- [x] 1.6 `internal/analyze/golang/entry_test.go` にテストを足す。完了の判定：`go test ./internal/analyze/golang/...` が通る
  - `PathPrefix("/static/").Handler(fileHandler{})` が `ANY /static/*` になり、`fileHandler` への辺を持つ
  - `PathPrefix("/assets").Handler(h)` が `/assets*` になる
  - `Methods("POST").Path("/orders").HandlerFunc(create)` が `POST /orders` になる
  - `HandleFunc("/ping", ping).Name("ping").Methods("GET")` が `GET /ping` になる
  - 前置きの `Subrouter` の下の、メソッドだけの `Subrouter` への登録が `GET /files/*` になる
  - 変数に入れた `Route` への `Handler` が検出される
  - `Host(...)` を挟んだ登録が、条件を読み飛ばして検出される
  - `Methods("PUT").Handler(h)` が `PUT /*` になる
  - 文字列定数でない `PathPrefix` は、`/*` で前置きを特定できない属性を持つ
  - メソッドが一致しない登録は、警告が出てノードができない
  - 既存の `GET /users`、`POST /users`、`/api/v1` が変わらない
- [x] 1.7 `docs/design/entrypoints.md` のルータの定義表の説明に、`Route` の登録と `*` の表記を足す。完了の判定：目視

## 2. テストの確認

- [x] 2.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 2.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 2.3 issue 1 の再現手順のリポジトリ（mux v1.8.1）で `generate --no-llm` を実行する。完了の判定：`design/api.md` に `GET /ping`、`ANY /static/*`、`GET /files/*` の三行が載る
- [x] 2.4 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0
