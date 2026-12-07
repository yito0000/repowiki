# Spec Delta

## ADDED Requirements

### Requirement: フレームワーク独自のハンドラの型を持つルータ

ルータの定義表は、`http.Handler` ではない独自のハンドラの型を持つルータとして、gin と echo（v4 と v5）を含まなければならない（SHALL）。
これらのルータへのメソッド呼び出しは、引数の一つがそのルータのハンドラの型に代入でき、パスの引数が文字列定数であれば、エンドポイントの登録として扱わなければならない（SHALL）。
メソッド名 `GET`・`POST`・`PUT`・`PATCH`・`DELETE`・`HEAD`・`OPTIONS`・`CONNECT`・`TRACE` は、同じ名前の HTTP メソッドのエンドポイントにしなければならない（SHALL）。

#### Scenario: gin の GET

- **WHEN** `r.GET("/users/:id", getUser)` があり、`r` が `*gin.Engine` で、`getUser` が `func(*gin.Context)` である
- **THEN** メソッド `GET`、パス `/users/:id` のエンドポイントのノードができ、`getUser` への辺を持つ

#### Scenario: echo v4 の POST

- **WHEN** `e.POST("/users", h.CreateUser)` があり、`e` が `*echo.Echo`（v4）で、`h.CreateUser` が `func(echo.Context) error` である
- **THEN** メソッド `POST`、パス `/users` のエンドポイントのノードができ、`CreateUser` への辺を持つ

#### Scenario: echo v5 の GET

- **WHEN** `e.GET("/health", health)` があり、`e` が echo v5 の `*echo.Echo` で、`health` が `func(*echo.Context) error` である
- **THEN** メソッド `GET`、パス `/health` のエンドポイントのノードができる

### Requirement: 複数のハンドラを受け取る登録の処理本体

一つの登録に、ルータのハンドラの型に代入できる引数が複数ある場合は、定義表がそのルータに定めた位置の一つだけを処理本体として辺を張らなければならない（SHALL）。
gin では最後の引数を、echo では最初の引数を処理本体としなければならない（SHALL）。
処理本体でない引数（ミドルウェア）への辺を張ってはならない（MUST NOT）。

#### Scenario: gin のミドルウェア付きの登録

- **WHEN** `r.GET("/me", requireLogin, getMe)` があり、どちらも `func(*gin.Context)` である
- **THEN** `GET /me` のエンドポイントは `getMe` への辺だけを持つ

#### Scenario: echo のミドルウェア付きの登録

- **WHEN** `e.GET("/me", getMe, requireLogin)` があり、`requireLogin` が `echo.MiddlewareFunc` である
- **THEN** `GET /me` のエンドポイントは `getMe` への辺だけを持つ

### Requirement: メソッドを引数で受け取る登録

gin の `Handle` と echo の `Add` は、第一引数の文字列定数をメソッドにしなければならない（SHALL）。
gin と echo の `Match` は、第一引数の文字列定数の一覧のメソッドごとにエンドポイントを作らなければならない（SHALL）。
`Any` は、メソッドを `ANY` としたエンドポイントにしなければならない（SHALL）。
メソッドが文字列定数でない場合は、登録として扱ってはならない（MUST NOT）。

#### Scenario: gin の Match

- **WHEN** `r.Match([]string{"GET", "POST"}, "/search", search)` がある
- **THEN** `GET /search` と `POST /search` の二つのエンドポイントができる

#### Scenario: echo の Any

- **WHEN** `e.Any("/proxy/*", proxy)` がある
- **THEN** メソッド `ANY`、パス `/proxy/*` のエンドポイントができる

### Requirement: Group の前置き

gin と echo の `Group` は、第一引数の文字列定数を前置きとして、戻り値のルータで登録したエンドポイントのパスに付けなければならない（SHALL）。
戻り値を変数に代入した場合も、戻り値に続けて登録を書いた場合も、前置きを付けなければならない（SHALL）。
`Group` の中の `Group` は、前置きをつないで付けなければならない（SHALL）。
前置きが文字列定数でない場合は、その部分を除いたパスに「前置きを特定できない」属性を付けなければならない（SHALL）。

#### Scenario: 変数に代入した Group

- **WHEN** `api := r.Group("/api")`、`v1 := api.Group("/v1")`、`v1.GET("/users", list)` がある
- **THEN** メソッド `GET`、パス `/api/v1/users` のエンドポイントができる

#### Scenario: 続けて書いた Group

- **WHEN** `e.Group("/admin").DELETE("/users/:id", del)` がある
- **THEN** メソッド `DELETE`、パス `/admin/users/:id` のエンドポイントができる

### Requirement: gin と echo の相対のパス

gin と echo への登録と `Group` では、空のパスを前置きそのものとしなければならない（SHALL）。
前置きとつないだパスが `/` で始まらない場合は、先頭に `/` を付けなければならない（SHALL）。
ハンドラの型の引数が一つもない登録（gin の `r.OPTIONS("/*any")`）は、登録として扱ってはならない（MUST NOT）。

#### Scenario: 空のパス

- **WHEN** `app := r.Group("/application")` と `app.GET("", list)` がある
- **THEN** メソッド `GET`、パス `/application` のエンドポイントができる

#### Scenario: / で始まらないパス

- **WHEN** `r.GET("version", version)` がある
- **THEN** メソッド `GET`、パス `/version` のエンドポイントができる

### Requirement: 静的ファイルの登録

gin の `Static`・`StaticFS` と echo の `Static` は、パスの末尾に `/*` を付けた `GET` のエンドポイントにしなければならない（SHALL）。
パスがすでに `/` で終わる場合は、`*` だけを付けなければならない（SHALL）。
gin の `StaticFile`・`StaticFileFS` と echo の `File` は、そのパスの `GET` のエンドポイントにしなければならない（SHALL）。
これらのエンドポイントは、ハンドラへの辺を持ってはならない（MUST NOT）。

#### Scenario: gin の Static

- **WHEN** `r.Static("/assets", "./public")` がある
- **THEN** メソッド `GET`、パス `/assets/*` のエンドポイントができ、ハンドラへの辺を持たない

#### Scenario: echo の File

- **WHEN** `e.File("/favicon.ico", "static/favicon.ico")` がある
- **THEN** メソッド `GET`、パス `/favicon.ico` のエンドポイントができる

### Requirement: 引数で渡したルータの前置き

前置きの付いたルータを、リポジトリの関数の引数に渡している場合は、その関数の中で、対応する引数のルータに前置きを付けなければならない（SHALL）。
伝えるのは一段だけとし、その関数がさらに別の関数に渡したルータには「前置きを特定できない」属性を付けなければならない（SHALL）。
同じ関数が異なる前置きで呼ばれている場合は、前置きを付けず、「前置きを特定できない」属性を付けなければならない（SHALL）。
ルータを引数に受け取る関数の呼び出し元が見つからない場合（インターフェースを通してだけ呼ばれるなど）も、「前置きを特定できない」属性を付けなければならない（SHALL）。
この規則は、定義表のすべてのルータに適用しなければならない（SHALL）。

#### Scenario: Group を渡す登録関数

- **WHEN** `registerUsers(r.Group("/users"))` があり、`registerUsers(g *gin.RouterGroup)` の中に `g.GET("/:id", get)` がある
- **THEN** メソッド `GET`、パス `/users/:id` のエンドポイントができる

#### Scenario: 異なる前置きで呼ばれる登録関数

- **WHEN** `registerCRUD(r.Group("/a"))` と `registerCRUD(r.Group("/b"))` があり、`registerCRUD` の中に `g.GET("/", list)` がある
- **THEN** パス `/` のエンドポイントができ、前置きを特定できない属性を持つ

#### Scenario: インターフェースを通して呼ばれる登録関数

- **WHEN** `func (p *Plugin) RegisterWebhook(g *gin.RouterGroup)` の中に `g.GET("/echo", h)` があり、`RegisterWebhook` がインターフェースのメソッドとしてだけ呼ばれる
- **THEN** パス `/echo` のエンドポイントができ、前置きを特定できない属性を持つ

### Requirement: ハンドラを包む関数

ハンドラの引数が関数の呼び出し（関数の値の変数の呼び出しを含む）で、その呼び出しの引数にハンドラの型の値が一つだけある場合は、その引数を処理本体として辿らなければならない（SHALL）。
ハンドラの型の値が二つ以上ある呼び出しは辿ってはならない（MUST NOT）。
包む呼び出しが入れ子になっていれば、ハンドラの型の引数がなくなるまで辿らなければならない（SHALL）。
ハンドラの型の引数がない呼び出し（ハンドラを作る関数）は、その関数を処理本体としなければならない（SHALL）。
この規則は、定義表のすべてのルータと net/http の登録に適用しなければならない（SHALL）。

#### Scenario: 権限の確認で包んだハンドラ

- **WHEN** `g.GET("/api/lists/:id", pm(hasID(a.GetList), "lists:get"))` があり、`pm` は関数の値の変数で、`pm` と `hasID` はどちらもハンドラを受け取ってハンドラを返す
- **THEN** `GET /api/lists/:id` のエンドポイントは `GetList` への辺を持つ

#### Scenario: ハンドラを作る関数

- **WHEN** `r.GET("/login", oidc.LoginHandler())` があり、`LoginHandler` に引数がない
- **THEN** `GET /login` のエンドポイントは `LoginHandler` への辺を持つ

### Requirement: path.Join で組み立てたパス

パスの引数が、文字列定数だけを引数にした `path.Join` の呼び出しであれば、その結果をパスとしなければならない（SHALL）。
引数に文字列定数でないものが一つでもあれば、パスが文字列定数でない場合と同じに扱わなければならない（SHALL）。

#### Scenario: 定数の前置きとの結合

- **WHEN** `const uriAdmin = "/admin"` があり、`g.GET(path.Join(uriAdmin, "/lists"), h)` がある
- **THEN** メソッド `GET`、パス `/admin/lists` のエンドポイントができる
