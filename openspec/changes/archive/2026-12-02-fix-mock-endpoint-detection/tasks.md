# Tasks

## 1. 登録の判定

- [x] 1.1 `internal/analyze/golang/testdata/entry/api/mock.go` を新設し、モックの `Call` の呼び出しと、定義表にないルータへの登録を書く。完了の判定：1.4 のテストが読み込める
- [x] 1.2 `internal/analyze/golang/entry/http.go` の `registration` を更新し、定義表にないルータでは `/` を含む最初の文字列定数をパスにする。完了の判定：1.4 のテストが通る
- [x] 1.3 `internal/analyze/golang/entry/http.go` の `registration` を更新し、パスより前の HTTP のメソッド名をメソッドにする。完了の判定：1.4 のテストが通る
- [x] 1.4 `internal/analyze/golang/entry_test.go` にテストを足す。完了の判定：`go test ./internal/analyze/golang/...` が通る
  - 手書きのモックの `Call(m, "ServeHTTP", w, r)` からエンドポイントができない
  - `Handler("GET", "/reports", h)` が `GET /reports` になる
  - `Handle("/plain", h)` が `ANY /plain` になる
  - chi と gorilla/mux の既存の登録が変わらない
- [x] 1.5 `docs/design/entrypoints.md` の登録メソッドの規則に、`/` を含む文字列定数の条件を足す。完了の判定：目視

## 2. テストの確認

- [x] 2.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 2.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 2.3 issue 2 と同じ形のモックを持つリポジトリで `generate --no-llm` を実行する。完了の判定：`design/api.md` と `design/usecases.md` に `ServeHTTP` のエンドポイントがない
- [x] 2.4 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0
