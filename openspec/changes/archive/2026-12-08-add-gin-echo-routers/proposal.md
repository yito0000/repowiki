# Proposal

## Why

gin と echo で書いた Web アプリでは、HTTP のエンドポイントが一つも検出されない。
ルータの定義表に chi と gorilla/mux しかなく、gin と echo のハンドラは `http.Handler` ではない独自の型なので、定義表にないルータとしても拾えない。
listmonk（echo v5、登録は約 190）では、`design/api.md` と `design/usecases.md` が空になることを確かめている（`add-api-spec-doc` の記録）。
gin と echo は Go の Web フレームワークとして利用者が多く、どちらにも対応しないと、Go の Web アプリの大きな部分で API とユースケースのページが空になる。

## What Changes

- ルータの定義表に gin（`github.com/gin-gonic/gin`）と echo（`github.com/labstack/echo/v4`、`/v5`）を加える
- 定義表の行ごとに、フレームワーク独自のハンドラの型と、複数のハンドラを受け取る登録のどれを処理本体とみなすか（gin は最後、echo は最初）を持たせる
- `GET`・`POST` などの大文字のメソッド名、`Any`、`Handle`・`Add`（第一引数がメソッド）、`Match`（メソッドの一覧）を登録として扱う
- `Group` の戻り値のルータに前置きを付ける。変数に代入した場合も、`r.Group("/api").GET(...)` のように続けて書いた場合も追う
- 静的ファイルの登録（gin の `Static`・`StaticFS`・`StaticFile`・`StaticFileFS`、echo の `Static`・`File`）を、ハンドラへの辺のない `GET` のエンドポイントにする
- 前置きの付いたルータを引数でリポジトリの別の関数に渡す場合（`registerUserRoutes(api)`）に、その関数の引数に前置きを一段だけ伝える。
  定義表のすべてのルータ（chi、gorilla/mux を含む）に適用する
- ハンドラの引数が、ハンドラを一つ受け取る関数の呼び出し（`pm(hasID(a.GetList), perm)`）なら、内側のハンドラまで辿る。
  定義表のすべてのルータと net/http に適用する
- パスの引数が `path.Join` に文字列定数だけを渡した呼び出しなら、その結果をパスにする
- OpenAPI との結び付きで、gin・echo のワイルドカード（`*filepath`）をパスのパラメータとして扱う

## Non-goals

- gin と echo 以外のフレームワーク（fiber、beego、iris、hertz、urfave/cli など）。fiber は `net/http` の上にないので別の change にする
- ハンドラの中のリクエストとレスポンスの型（`c.ShouldBindJSON(&req)`、`c.JSON(200, res)`）を読み取ること
- gin の `NoRoute`・`NoMethod`、echo の `RouteNotFound` と、`HTTPErrorHandler`
- echo v5 の `AddRoute(Route{...})` のように、構造体のリテラルで登録する形
- echo の `Host` による仮想ホストの振り分け。ホスト名は読み飛ばし、パスだけを使う
- 構造体のフィールドに入れたルータの前置きを追うこと。引数で渡す場合だけを一段追う
- 文字列定数でないパス（`fmt.Sprintf` や変数の連結）を評価すること
- ミドルウェア（gin の `Use`、echo の `Use` と `Group` の第二引数以降）を構造グラフに入れること

## Capabilities

### New Capabilities

なし。

### Modified Capabilities

- `entrypoint-extraction`: gin と echo の登録、`Group` の前置き、引数で渡したルータの前置き、ハンドラを包む関数の内側への辿り、`path.Join` のパスを足す

## Impact

- 新設ファイル:
  - `internal/analyze/golang/testdata/stubs/gin/go.mod`、`internal/analyze/golang/testdata/stubs/gin/gin.go`
  - `internal/analyze/golang/testdata/stubs/echo4/go.mod`、`internal/analyze/golang/testdata/stubs/echo4/echo.go`
  - `internal/analyze/golang/testdata/stubs/echo5/go.mod`、`internal/analyze/golang/testdata/stubs/echo5/echo.go`
  - `internal/analyze/golang/testdata/entry/api/gin.go`、`internal/analyze/golang/testdata/entry/api/echo.go`、`internal/analyze/golang/testdata/entry/api/echo5.go`
- 更新ファイル:
  - `internal/analyze/golang/entry/http.go`（`RouterDef`、`Routers`、`enter`、`bind`、`chain`、`call`、`collectMount`、`registration`、`handlerTargets`、
    パスの評価の関数の新設）
  - `internal/analyze/golang/entry/entry.go`（`extractor` に引数の前置きの表を足す）
  - `internal/analyze/apidef/link.go`（`paramRe` に `*name` を足す）
  - `internal/analyze/golang/testdata/entry/go.mod`（gin と echo の require と replace）
  - `internal/analyze/golang/entry_test.go`、`internal/analyze/apidef/apidef_test.go`
  - `docs/design/entrypoints.md`（対応順の 4 を済みにし、ハンドラの型と処理本体の位置を定義表に書く）
- golden の再生成: なし（golden のテストデータは gin と echo を使っておらず、chi と net/http の登録はハンドラを包む関数を使っていない。
  実装時に `go test ./... ` で差分が出ないことを確かめる）
- 出力・設定の形の変更: gin と echo を使うリポジトリの wiki で、`design/api.md`、`design/usecases.md`、機能のページにエンドポイントが載る。
  chi・gorilla/mux・net/http を使うリポジトリでも、ハンドラを包む関数を使う登録の辺の先と、引数で渡したルータの前置きが変わる。
  wiki のページパスと設定項目は変わらない
- LLM の呼び出し: エンドポイントが増えるリポジトリでは、API とユースケースの要約の呼び出しがその分だけ増える。プロンプトとキャッシュキーの作り方は変わらない
- 後続 proposal への引き継ぎ:
  - fiber は `RouterDef` に同じ欄を足して別の change で対応する
  - ハンドラの中のリクエストとレスポンスの型の読み取りは、`api-spec-doc` の拡張として別の change にする
- 前提：作業中の `fix-cache-key-versions` とは触るファイルが重ならない。実装は `main` から切った別のブランチで行う
