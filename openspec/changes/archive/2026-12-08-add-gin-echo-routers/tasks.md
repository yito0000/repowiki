# Tasks

## 1. stub とテストデータ

- [x] 1.1 `internal/analyze/golang/testdata/stubs/gin/` に `go.mod` と `gin.go` を作り、gin v1.10.1 と同じシグネチャの `Engine`、`RouterGroup`、`IRoutes`、`HandlerFunc`、`Context` を書く。完了の判定：`go vet` がその stub で通る
- [x] 1.2 `internal/analyze/golang/testdata/stubs/echo4/` に `go.mod`（module `github.com/labstack/echo/v4`）と `echo.go` を作り、v4.15.1 と同じシグネチャの `Echo`、`Group`、`HandlerFunc`、`MiddlewareFunc`、`Context` を書く。
  完了の判定：`go vet` がその stub で通る
- [x] 1.3 `internal/analyze/golang/testdata/stubs/echo5/` に `go.mod`（module `github.com/labstack/echo/v5`）と `echo.go` を作り、v5.4.2 と同じシグネチャを書く。`Context` は構造体にする。
  完了の判定：`go vet` がその stub で通る
- [x] 1.4 `internal/analyze/golang/testdata/entry/go.mod` に三つの stub の require と replace を足す。完了の判定：`go test ./internal/analyze/golang/...` が今までどおり通る

## 2. gin と echo の登録

- [x] 2.1 `internal/analyze/golang/entry/http.go` の `RouterDef` に `HandlerType`、`HandlerPick`、`MethodList`、`Group`、`Static`、`File` の欄を足す。完了の判定：`go build ./...` が通る
- [x] 2.2 `Routers` に gin、echo v4、echo v5 の行を足す。完了の判定：`go build ./...` が通る
- [x] 2.3 `registration` で、`HandlerType` のある行は呼び出し先のシグネチャからハンドラの引数を決め、`HandlerPick` の位置の一つを処理本体にする。完了の判定：2.8 の gin・echo の GET と、ミドルウェア付きの登録のテストが通る
- [x] 2.4 `registration` で、`MethodList` の登録をメソッドの一覧ごとのエンドポイントにする。完了の判定：2.8 の `Match` のテストが通る
- [x] 2.5 `chain` で `Group` のメソッドを前置きとして読み、`bind` の条件を `Group` のある行に広げる。完了の判定：2.8 の `Group` のテストと、既存の gorilla/mux のテストが通る
- [x] 2.6 `registration` で、`Static` と `File` の登録をハンドラへの辺のない `GET` のエンドポイントにする。完了の判定：2.8 の静的ファイルのテストが通る
- [x] 2.7 `internal/analyze/golang/testdata/entry/api/gin.go`、`echo.go`、`echo5.go` に、2.8 の各ケースの登録を書く。完了の判定：2.8 のテストが読み込める
- [x] 2.8 `internal/analyze/golang/entry_test.go` に `TestEntry_GinRoutes` と `TestEntry_EchoRoutes` を足す。完了の判定：`go test ./internal/analyze/golang/...` が通る
  - gin の `r.GET("/users/:id", getUser)`、echo v4 の `e.POST("/users", h.CreateUser)`、echo v5 の `e.GET("/health", health)` が検出される
  - gin の `r.GET("/me", requireLogin, getMe)` は `getMe` への辺だけを持つ
  - echo の `e.GET("/me", getMe, requireLogin)` は `getMe` への辺だけを持つ
  - gin の `Handle("PUT", ...)`、echo の `Add("PATCH", ...)` がそのメソッドになる。メソッドが定数でなければ登録にならない
  - `Match([]string{"GET", "POST"}, "/search", search)` が二つのエンドポイントになる
  - `Any("/proxy/*", proxy)` が `ANY` になる
  - 変数に代入した入れ子の `Group` が `/api/v1/users` になる
  - 続けて書いた `e.Group("/admin").DELETE("/users/:id", del)` が `/admin/users/:id` になる
  - 文字列定数でない `Group` の前置きは、前置きを特定できない属性を持つ
  - gin の `Static("/assets", ...)` が `GET /assets/*`、echo の `File("/favicon.ico", ...)` が `GET /favicon.ico` になり、辺を持たない
- [x] 2.9 `docs/design/entrypoints.md` の対応順の 4 を済みにし、定義表の説明に、ハンドラの型、処理本体の位置、`Group`、静的ファイルの欄を足す。完了の判定：目視で、`RouterDef` の欄と説明が一致している

## 3. ルータの規則の共通化

- [x] 3.1 `internal/analyze/golang/entry/entry.go` の `extractor` に、引数で渡したルータの前置きの表（関数の ID と引数の位置ごと）を足す。完了の判定：`go build ./...` が通る
- [x] 3.2 `collectMount` と同じ一回めの走査で、リポジトリの関数に渡した、定義表のルータの型の引数の前置きを集める。
  呼び出し元の引数そのものを渡した場合と、呼び出し元ごとに前置きが違う場合は、前置きを特定できないものにする。完了の判定：3.5 のテストが通る
- [x] 3.3 `enter` で、表にある関数の引数の変数に前置きを付ける。完了の判定：3.5 のテストが通る
- [x] 3.4 `handlerTargets` で、ハンドラの型の引数が一つだけの呼び出しを内側へ辿る。関数の値の変数の呼び出しも辿る。完了の判定：3.5 のテストが通る
- [x] 3.5 `internal/analyze/golang/entry_test.go` にテストを足す。完了の判定：`go test ./internal/analyze/golang/...` が通る
  - `registerUsers(r.Group("/users"))` の中の `g.GET("/:id", get)` が `/users/:id` になる
  - 異なる前置きで二回呼ばれる関数の登録は、前置きなしで、前置きを特定できない属性を持つ
  - 引数で受けたルータをさらに別の関数に渡した先の登録は、前置きを特定できない属性を持つ
  - chi の `api := chi.NewRouter()` を引数で渡した関数の中の登録にも、同じ規則が当てはまる
  - `pm(hasID(a.GetList), "perm")` が `GetList` への辺を持つ。`pm` は関数の値の変数とする
  - `oidc.LoginHandler()` が `LoginHandler` への辺を持つ
  - ハンドラの引数が二つある呼び出しは辿らず、呼び出し先への辺を持つ
  - net/http の `mux.Handle("/x", auth(h))` が `h` への辺を持つ
  - 既存の chi、gorilla/mux、net/http のテストの期待値が変わらない。変わる場合は一件ずつ理由を確かめて期待値を直す

## 4. パスの評価

- [x] 4.1 `internal/analyze/golang/entry/http.go` に、文字列定数か、文字列定数だけを引数にした `path.Join` の呼び出しを評価する関数を足し、登録のパスと、`Group`・`Route`・`Mount`・`PathPrefix` の前置きの引数で使う。
  完了の判定：4.3 のテストが通る
- [x] 4.2 `internal/analyze/apidef/link.go` の `paramRe` に `*name` の形を足す。名前のない `*` は足さない。完了の判定：4.4 のテストが通る
- [x] 4.3 `internal/analyze/golang/entry_test.go` に、`g.GET(path.Join(uriAdmin, "/lists"), h)` が `/admin/lists` になり、定数でない引数を含む `path.Join` は登録にならないテストを足す。
  完了の判定：`go test ./internal/analyze/golang/...` が通る
- [x] 4.4 `internal/analyze/apidef/apidef_test.go` の `TestNormalizePath` に、`/static/*filepath` と OpenAPI の `/static/{filepath}` が同じ形に正規化され、`/static/*` は変わらないテストを足す。完了の判定：`go test ./internal/analyze/apidef/...` が通る

## 5. 全体の確認

- [x] 5.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 5.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になり、golden の差分が出ない
- [x] 5.3 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0
- [x] 5.4 listmonk をコミット `cee5313` で clone し、`go mod download` を手で実行する。完了の判定：`go build ./...` が通る
- [x] 5.5 listmonk の `cmd/handlers.go` のルータの組み立てを読み、メソッド、パス、処理本体の一覧を手で作る。完了の判定：一覧を design.md の「実装時の記録」に件数とともに書く
- [x] 5.6 listmonk で `generate` を LLM ありで実行し、`design/api.md` を 5.5 の一覧と比べる。完了の判定：件数、メソッド、パス、処理本体の一致と食い違いを design.md の「実装時の記録」に書く
- [x] 5.7 gotify/server をコミット `c5fe72c` で clone し、`go mod download` を手で実行する。完了の判定：`go build ./...` が通る
- [x] 5.8 gotify/server の `router/router.go` のルータの組み立てを読み、メソッド、パス、処理本体の一覧を手で作る。完了の判定：一覧を design.md の「実装時の記録」に件数とともに書く
- [x] 5.9 gotify/server で `generate` を LLM ありで実行し、`design/api.md` を 5.8 の一覧と比べる。完了の判定：件数、メソッド、パス、処理本体の一致と食い違いを design.md の「実装時の記録」に書く
- [x] 5.10 5.6 と 5.9 の `design/usecases.md` に、エンドポイントからのユースケースが載っていることを確かめる。完了の判定：結果を design.md の「実装時の記録」に書く

## Workflow follow-up

- 5.6 と 5.9 で見つかった食い違いのうち、この change の仕様の範囲外のものは、issue か別の change にする
- 確認が済んだら `/opsx:archive` で archive する
