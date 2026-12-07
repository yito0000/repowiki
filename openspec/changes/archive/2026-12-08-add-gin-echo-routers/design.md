# Design

## Context

`registration`（`internal/analyze/golang/entry/http.go`）は、引数の一つが `isHandlerType`（`http.Handler` か `func(http.ResponseWriter, *http.Request)`）を満たすことを登録の条件にしている。
gin の `HandlerFunc` は `func(*gin.Context)`、echo v4 は `func(echo.Context) error`、v5 は `func(*echo.Context) error` なので、この条件で落ちる。

前置きの合成（`chain`）は `RouterDef.Subrouter` が空でない行（gorilla/mux）だけで働き、変数への代入（`bind`）も同じ条件で読む。
chi の前置きは `Route` の関数リテラルと `Mount` の戻り値で扱っており、gin と echo の `Group` はどちらの形でもない。

実在のアプリで確かめた書き方は次のとおりである。

- listmonk（echo v5、`cee5313`）は、パスを `path.Join(uriAdmin, "/lists")` で組み立て、ハンドラを `a.adminPage(pm(hasID(a.ViewList), perm))` のように包む。`pm` は `a.auth.Perm` を入れた関数の値の変数である
- gotify/server（gin v1.12.0、`c5fe72c`）は、`g.Group("/auth/oidc")` の戻り値に登録し、ハンドラの前にミドルウェアを並べる（`authentication.RequireClient, pluginHandler.GetPlugins`）。
  `plugin.NewManager(..., g.Group("/plugin/:id/custom/"), ...)` のように、`Group` の戻り値を別の関数に渡して、その中で登録する

## Goals / Non-Goals

**Goals:**

- gin と echo の差を `RouterDef` の欄に閉じ込め、`registration` と `chain` にフレームワーク名の分岐を書かない
- 引数で渡したルータの前置きとハンドラを包む関数を、chi・gorilla/mux・net/http にも同じ規則で適用する

**Non-Goals:**

- 関数をまたぐデータフロー解析。引数で渡したルータの前置きは、`Mount` と同じく一段だけ追う

## Decisions

### ハンドラの引数を、呼び出し先のシグネチャの型で見分ける

**選択肢:**

- (a) 引数の値の型を、定義表に書いたハンドラの型名と比べる — Pros: 今の `isHandlerType` と同じ形 / Cons: メソッド値（`h.GetUser`）は名前のない関数の型なので、型名では一致しない
- (b) 引数の値の型が、ハンドラの型の基底のシグネチャに代入できるかを見る — Pros: メソッド値も拾える / Cons: gin の `HandlerFunc` とミドルウェアの型が同じなので、どれが処理本体かは決まらない
- (c) 呼び出し先のシグネチャの引数の型が、定義表に書いたハンドラの型（パッケージの中の型名）であるものをハンドラの引数とする ← 採用 — Pros: 宣言の型で決まるので、メソッド値もリテラルも同じに扱える。echo の `MiddlewareFunc` は別の型なので自然に除かれる / Cons: 可変長引数の要素の型を見る処理が要る

**採用: (c)**。理由: どの引数がハンドラかを、利用者のコードではなくフレームワークの宣言で決められるため。

`RouterDef` に次の欄を足す。

- `HandlerType`：ハンドラの型名（gin と echo はどちらも `HandlerFunc`）。空なら今までどおり `isHandlerType` で見分ける
- `HandlerPick`：ハンドラの引数が複数あるときに処理本体とする位置（gin は `last`、echo は `first`）
- `MethodList`：第一引数でメソッドの一覧を受け取る登録のメソッド名（`Match`）
- `Group`：前置きを第一引数に取り、前置きの付いたルータを返すメソッド名
- `Static`（前置きとして登録する静的ファイルのメソッド名）と `File`（一つのパスとして登録するメソッド名）

gin の `Handle` と echo の `Add` は既存の `MethodArg` に入れる。
gin の行は `Any` に `Any` を入れ、`Methods` には大文字の `GET` などの表を別に作って入れる。chi の行の `Handle` が `Any` に入っていることとは行ごとに独立している。

### Group の前置きは `chain` を広げて扱う

**選択肢:**

- (a) chi の `Route` と同じく、`Group` 専用の処理を `call` に足す — Pros: 既存の処理に触れない / Cons: 変数への代入と、続けて書く形の両方を別々に書くことになる
- (b) `chain` が `RouterDef.Group` のメソッドを前置きとして読むようにし、`bind` の条件を `Subrouter` か `Group` のある行に広げる ← 採用 — Pros: 代入、続けて書く形、入れ子の `Group` を一つの処理で扱える / Cons: gorilla/mux と共通の処理を変えるので、gorilla/mux のテストで回帰を確かめる必要がある

**採用: (b)**。理由: `Group` の戻り値は gorilla/mux の `Subrouter` と同じく、前置きの付いたルータの値であり、同じ合成の規則が当てはまるため。

### 引数で渡したルータの前置きは、`Mount` と同じ二段の走査で一段だけ伝える

**選択肢:**

- (a) SSA で、引数のルータの値がどこから来たかを辿る — Pros: 何段でも正確 / Cons: 構文木で行っている入口の検出に SSA を渡す変更が広い
- (b) 一回めの走査で、リポジトリの関数の呼び出しに渡したルータの引数の前置きを集め、二回めの走査でその関数の引数に付ける ← 採用 — Pros: `collectMount` と `enter` の仕組みをそのまま使える / Cons: 一段だけ

**採用: (b)**。理由: `Mount` の戻り値を一段だけ辿る既存の仕様と、利用者から見た振る舞いをそろえられるため。

集めるのは、引数の型が定義表のルータの型（パッケージが `Routers` のどれか）であるものに限る。
渡したルータが呼び出し元の引数そのものなら（二段め）、前置きを特定できないものとする。
同じ関数の同じ引数に、呼び出し元ごとに異なる前置きが渡されている場合も、前置きを特定できないものとし、前置きは付けない。
前置きのない呼び出し（`registerUsers(r)`）も前置き `""` として集め、前置きのある呼び出しとの食い違いを見分ける。

### ハンドラを包む呼び出しは、`handlerTargets` で内側へ辿る

**選択肢:**

- (a) 包む関数の名前（`pm`、`hasID`）を設定ファイルで指定させる — Pros: 誤って辿らない / Cons: 利用者の手間が増え、未設定のリポジトリでは今と変わらない
- (b) 呼び出し先がリポジトリの関数のときだけ辿る — Pros: 外部のライブラリの関数を誤って辿らない / Cons: listmonk の `pm` は関数の値の変数なので、呼び出し先の関数が決まらず辿れない
- (c) 呼び出しの引数にハンドラの型の値が一つだけあれば、呼び出し先によらず辿る ← 採用 — Pros: 関数の値の変数でも、`http.StripPrefix` のような外部のラッパーでも処理本体に届く / Cons: ハンドラを一つ受け取って別の処理をするハンドラ（フォールバックなど）では、内側を処理本体とみなす

**採用: (c)**。理由: 包む関数の大半は認可やログで、処理本体は内側にあるため。
ハンドラの型は、登録先のルータの `HandlerType` に代入できるものか、`isHandlerType` を満たすものとする。
gorilla/mux の change で対象外にした「`http.StripPrefix` などのラッパーの中のハンドラを取り出すこと」は、この規則で満たされる。

### path.Join は登録のパスの評価だけに使う

`constString` は設定のキーやフラグの名前にも使っているので、そこに `path.Join` を足すと影響が広がる。
`http.go` にパスの評価の関数を別に作り、登録のパスと前置き（`Group`、`Route`、`Mount`、`PathPrefix`）の引数だけで使う。
評価は `path.Join` と同じ規則（`path` パッケージの関数をそのまま呼ぶ）で行い、末尾の `/` は消える。

### 静的ファイルの登録はハンドラへの辺を持たせない

フレームワークの内部で作るハンドラはリポジトリの外にあり、辺の先のノードがない。
登録の行の位置と、`GET` とパスだけを持つエンドポイントにする。gin の `Static` は `HEAD` も登録するが、`GET` だけを載せる。

### パスのワイルドカードの正規化

gin と echo のワイルドカード（`*filepath`）は、OpenAPI の `{filepath}` と結び付かない。
`apidef.paramRe` に `\*[A-Za-z_][A-Za-z0-9_]*` を足す。名前のない `*`（gorilla/mux の前置きの表記）は今までどおりパラメータとみなさない。
これは「パスのパラメータは名前の違いを無視して比べる」という既存の仕様の範囲の修正であり、仕様の差分は作らない。

### 呼び出し回数・費用・キャッシュキー

キャッシュキーとプロンプトの作り方は変わらない。
gin と echo のリポジトリではエンドポイントが 0 から増えるので、入出力の説明（20 個につき一回）とユースケースの説明の呼び出しが、エンドポイントの数に応じて増える。
listmonk では約 190 件なので、入出力の説明は 10 回程度増える。
chi・gorilla/mux・net/http のリポジトリでは、辺の先や前置きが変わったエンドポイントの事実が変わるので、その部分のキャッシュが外れる。

### 検証の方法

フレームワークの stub は `internal/analyze/golang/testdata/stubs` に置き、シグネチャは module cache の gin v1.10.1、echo v4.15.1、v5.4.2 から写す。
stub と本物の食い違いはユニットテストでは見つからないので、実在のアプリで確かめる。

- echo v5：listmonk（コミット `cee5313`）
- gin：gotify/server（コミット `c5fe72c`）

どちらも、ルータの組み立てを読んで手でエンドポイントの一覧（メソッド、パス、処理本体）を作り、`generate` の結果と比べる。
echo v4 の実在のアプリは今回は使わず、stub のテストで確かめる。v4 と v5 の差は `Context` の型だけで、登録のシグネチャは同じであるため。

## Risks / Trade-offs

- [stub と本物でシグネチャが違うと、テストが通っても実在のアプリで検出できない] → listmonk と gotify/server で手の一覧と比べ、件数とメソッドとパスの一致を確かめる
- [ハンドラを包む関数を辿る規則で、フォールバックのように内側が処理本体でない場合に辺の先を誤る] → 引数にハンドラが二つ以上ある呼び出しは辿らない。検証で誤りが見つかれば記録し、対象を絞る別の change にする
- [引数で渡したルータの前置きを伝える規則が chi と gorilla/mux の既存のエンドポイントのパスを変える] → 今まで前置きなしで載っていたものに前置きが付くので、誤りの修正である。entry のテストの期待値の変化を一件ずつ確かめる
- [gin の `Any` を `ANY` の一件にすると、OpenAPI のどのメソッドのオペレーションとも結ばれる] → 既存の `ANY` の扱いと同じであり、仕様を変えない
- [echo の `Group("", mw)` のように前置きが空の `Group` を何度も代入し直す（listmonk の `g = e.Group(...)`）] → 構文の順に辿り、最後に代入した値を使う。前置きが空なので結果は変わらない
- [検証で LLM ありの `generate` を二つのリポジトリで回すので、利用上限を使う] → `--usage-limit` を上げてよい。`--allow-credits` は使う前に確認する

## Open Questions

- gotify/server の `plugin.NewManager` の中の登録は、プラグインが実行時に足すものなので、静的には一件も見つからない可能性がある。検証の手の一覧では、静的に見えるものだけを正解に入れる

## 実装時の記録

### 実装中に足した仕様（2026-12-08）

gotify/server を読んで、gin の次の書き方が仕様にないことがわかったので、`specs/entrypoint-extraction/spec.md` に足した。

- `app.GET("", h)` のような空のパスは、前置きそのもの（`/application`）になる。`joinPath` は末尾に `/` を付けるので、gin と echo には別のつなぎ方（`relJoin`）を使う
- `g.GET("version", h)` のように `/` で始まらないパスは、先頭に `/` を付ける。
  net/http のホスト名付きのパターン（`example.com/path`）の処理は、`current/user` を `/user` に縮めてしまうので、gin と echo には適用しない
- ハンドラのない `g.OPTIONS("/*any")` は登録にしない（CORS のミドルウェアだけで応答する経路で、処理本体がない）
- ルータを引数に受け取るのに呼び出し元が見つからない関数（gotify のプラグインの `RegisterWebhook` はインターフェースを通してだけ呼ばれる）は、前置きを特定できないものとする。
  これを入れる前は、`/echo` が前置きの決まったパスとして載っていた

### listmonk（echo v5、コミット `cee5313`）

`cmd/handlers.go` の登録を一行ずつ読んで正解の一覧を作った（`path.Join(uriAdmin, ...)` は `/admin` を付け、包む関数の
`a.adminPage`、`pm`、`hasID`、`noIndex`、`a.hasUUID`、`a.hasSignedURL`、`a.hasSub`、`a.hasManageLink` は内側を処理本体とした）。
`cmd/init.go` の文字列定数の登録 2 件（`/public/static/*`、`/admin/static/*`）を足して、正解は 192 件である。
`Static(uploadFsURI, ...)` と `GET(path.Join(publicURL, ...))` は前置きが設定値なので、正解に入れていない。

`--no-llm` の `design/api.md` は 192 件で、メソッドとパスはすべて一致した。前置きを特定できない属性の付いたものはない。
処理本体は次の 4 件を除いて一致した。

- `GET /` と `GET /api/mcp` は関数リテラルのハンドラなので、ハンドラの欄が空になる。名前のない処理本体を載せないのは既存の振る舞いどおり
- `GET /public/static/*` と `GET /admin/static/*` は `echo.WrapHandler(fSrv)` の内側の `fSrv`（`staticServer(fs)` の戻り値を入れた変数）で、
  外部の `http.Handler` と表示される。変数に入れたハンドラは型で表すという既存の振る舞いであり、`staticServer` を処理本体にするには変数の代入元を辿る必要がある

`GET /api/subscribers/export` は `pm(middleware.GzipWithConfig(...)(a.ExportSubscribers), ...)` で、外部のミドルウェアの戻り値の呼び出しも内側へ辿り、`App.ExportSubscribers` になった。

### gotify/server（gin v1.12.0、コミット `c5fe72c`）

`go build` には `ui/build` が要るので、clone に空の `ui/build/index.html` を置いた。
`router/router.go`、`ui/serve.go`、`plugin/example/echo/echo.go` の登録を読んで正解の一覧を作った。正解は 56 件である
（`router.go` 51 件、`ui/serve.go` 4 件、プラグインの例 1 件）。

`--no-llm` の `design/api.md` は 55 件で、ハンドラのない `OPTIONS /*any` だけが載らない（仕様どおり）。
ほかの 55 件はメソッド、パス、処理本体がすべて一致した。主な書き方の確認結果は次のとおりである。

- `g.Group("/user").Use(mw).POST("", h)` は、`Use` の戻り値を受け手として辿り、`POST /user` になる
- `g.Match([]string{"GET", "HEAD"}, "/health", ...)` と、`http.MethodGet` などの定数を使った `Match` が、メソッドごとに分かれる
- `oidcHandler.LoginHandler()` はハンドラを作る関数として `OIDCAPI.LoginHandler` に、`gin.WrapH(http.FileServer(...))` は内側の `http.FileServer` になる
- `/echo` は前置きを特定できない属性を持つ。実際のパスは `/plugin/:id/custom/<トークン>/echo` で、実行時に決まる
- design の未決事項だった `plugin.NewManager` の中の登録は、`m.mux.Group(pluginConf.Token + "/")` の前置きが文字列定数でなく、
  受け手が構造体のフィールドなので、プラグインのコードの登録としてだけ見える

### LLM ありの生成（2026-12-08）

利用上限で何度か止まったため、キャッシュから続けて完了させた（上限は 90%、途中で 99% に上げた回がある）。

- listmonk：71 ページを書き出した。`design/api.md` の 192 件は `--no-llm` と同じで、入出力の説明は処理本体のある 188 件すべてに付いた。
  付かなかった 4 件は、関数リテラルの 2 件と、外部の `http.Handler` の 2 件である。
  `design/usecases.md` には 188 件のユースケースが載った。`DELETE /api/bounces/:id` の説明は、包む関数の `hasID` が ID を確かめることまで読めている
- gotify/server：65 ページを書き出した。`design/api.md` の 55 件は、メソッド、パス、登録、処理本体の欄が `--no-llm` と同じだった。
  入出力の説明は 52 件に付いた。付かなかったのは、処理本体のない `/echo`（関数リテラル）、`/image/*`、`/static/*any`（外部の `http.FileServer`）である。
  `design/usecases.md` には、エンドポイントのユースケース 50 件と、プラグインの例と試験用の `main` 8 件が載った
