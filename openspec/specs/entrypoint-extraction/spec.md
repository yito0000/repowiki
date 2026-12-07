# entrypoint-extraction Specification

## Purpose
CLI、HTTP、gRPC の入口を型情報で検出し、構造グラフのノードとして入れる。
ルータやフレームワークごとの差は小さな定義表に閉じ込め、静的に決まらない部分はそのことを属性で示す。

## Requirements

### Requirement: net/http の登録

`http.Handle`、`http.HandleFunc`、`ServeMux.Handle`、`ServeMux.HandleFunc` の呼び出しのうち、パターンが文字列定数のものを HTTP のエンドポイントのノードにしなければならない（SHALL）。
Go 1.22 以降のパターン（`GET /orders/{id}`）は、メソッドとパスに分けて持たなければならない（SHALL）。
ノード ID は `http:<登録の行を含む関数の ID> <メソッド> <パス>` とし、メソッドが決まらない場合は `ANY` としなければならない（SHALL）。

#### Scenario: メソッド付きのパターン

- **WHEN** `example.com/mod/api#NewRouter` の中に `mux.HandleFunc("GET /orders/{id}", getOrder)` がある
- **THEN** ID `http:example.com/mod/api#NewRouter GET /orders/{id}` のノードができ、`getOrder` への辺を持つ

### Requirement: ハンドラを受け取る登録メソッド

引数の一つが `http.Handler` を実装する型か `func(http.ResponseWriter, *http.Request)` 型で、別の引数が文字列定数であるメソッド呼び出しを、エンドポイントの登録として扱わなければならない（SHALL）。
ルータの定義表に載っているメソッド名（chi の `Get` など）は、対応する HTTP メソッドのエンドポイントにしなければならない（SHALL）。
定義表にないルータでは、`/` を含む最初の文字列定数をパスにし、そのような文字列定数がなければ登録として扱ってはならない（MUST NOT）。
パスより前に HTTP のメソッド名の文字列定数があれば、そのメソッドのエンドポイントにしなければならない（SHALL）。

#### Scenario: chi の Get

- **WHEN** `r.Get("/health", health)` があり、`r` が chi のルータである
- **THEN** メソッド `GET`、パス `/health` のエンドポイントのノードができる

#### Scenario: モックの呼び出し

- **WHEN** 定義表にない型のメソッド呼び出し `m.ctrl.Call(m, "ServeHTTP", w, r)` があり、`m` が `http.Handler` を実装する
- **THEN** この呼び出しからエンドポイントのノードはできない

#### Scenario: 第一引数でメソッドを受け取るルータ

- **WHEN** 定義表にないルータへの登録 `r.Handler("GET", "/reports", h)` があり、`h` が `http.Handler` を実装する
- **THEN** メソッド `GET`、パス `/reports` のエンドポイントのノードができる

### Requirement: パスの前置き

定義表に載っている前置きを作るメソッド（chi の `Route` と `Mount`、gorilla/mux の `PathPrefix`）は、一つの関数の中で前置きを追わなければならない（SHALL）。
`Mount` に別の関数の戻り値のルータを渡す場合は、その関数の戻り値を一段だけ辿らなければならない（SHALL）。
それでも前置きが決まらなければ、エンドポイントに「前置きを特定できない」属性を付け、登録の行に書かれたパスのまま入れなければならない（SHALL）。

#### Scenario: chi の Route

- **WHEN** `r.Route("/orders", func(r chi.Router) { r.Get("/{id}", get) })` がある
- **THEN** パス `/orders/{id}`、メソッド `GET` のエンドポイントができる

#### Scenario: 二段の関数を経た Mount

- **WHEN** `r.Mount("/admin", adminRouter())` の `adminRouter` が、さらに別の関数の戻り値のルータを返す
- **THEN** `adminRouter` の中で登録されたエンドポイントは、前置きを特定できない属性を持ち、登録の行のパスのまま入る

### Requirement: ハンドラ内のメソッドの分岐

登録されたハンドラの `ServeHTTP`（関数として登録された場合はその関数）の中の、`r.Method` を条件にした `switch` と `if` の分岐を一段だけ取り出し、エンドポイントをメソッドごとのノードに分けなければならない（SHALL）。
各ノードは、分岐の先で呼んでいる関数への辺を持たなければならない（SHALL）。
どの分岐にも当たらない場合の応答のステータスコードが定数で書かれていれば、属性として持たなければならない（SHALL）。

#### Scenario: Go 1.22 より前の書き方

- **WHEN** `mux.Handle("/orders", h)` のハンドラの `ServeHTTP` が `r.Method` で `GET` と `POST` に分岐し、`default` で `http.StatusMethodNotAllowed` を返す
- **THEN** `GET /orders` と `POST /orders` の二つのノードができ、それぞれが分岐の先の関数への辺を持ち、どちらも 405 を属性に持つ

### Requirement: import による登録

リポジトリのパッケージが直接 import している外部パッケージの `init` の中の、`http.Handle` と `http.HandleFunc` の呼び出しのうちパスが文字列定数のものを、「import による登録」の属性と登録元のパッケージを持つエンドポイントのノードにしなければならない（SHALL）。
`net/http/pprof` と `expvar` は、推移的な import の集合に含まれるかも確かめ、含まれていれば登録元のパッケージに至る import の経路を一つ属性に持たせなければならない（SHALL）。

#### Scenario: pprof のブランク import

- **WHEN** `main` パッケージに `import _ "net/http/pprof"` がある
- **THEN** `/debug/pprof/` 以下のエンドポイントのノードが、import による登録の属性と登録元 `net/http/pprof` を持って入る

#### Scenario: 依存ライブラリが pprof を import する

- **WHEN** リポジトリが直接 import するライブラリが、`net/http/pprof` をブランク import している
- **THEN** `/debug/pprof/` 以下のエンドポイントのノードが入り、リポジトリのパッケージから `net/http/pprof` に至る import の経路を属性に持つ

### Requirement: DefaultServeMux の公開の判定

import による登録のエンドポイントには、リポジトリのコードが `DefaultServeMux` でリクエストを受けているかの判定（公開されている、公開されていない、判定できない）を属性に持たせなければならない（SHALL）。
`http.ListenAndServe` の第二引数が `nil`、`http.Server` の `Handler` が設定されていない、`http.DefaultServeMux` を明示的に渡している、のいずれかがあれば「公開されている」としなければならない（SHALL）。

#### Scenario: 独自の ServeMux だけを使う

- **WHEN** `net/http/pprof` を import しているが、サーバには独自の `ServeMux` だけを渡している
- **THEN** `/debug/pprof/` のエンドポイントは公開されていない判定を持つ

#### Scenario: Handler が実行時に決まる

- **WHEN** `http.Server` の `Handler` に、引数で受け取った値を入れている
- **THEN** import による登録のエンドポイントは判定できない判定を持つ

### Requirement: 複数のサーバの同じパス

一つの関数が別々の `ServeMux` に同じメソッドとパスを登録する場合は、警告を出して一つのノードにまとめなければならない（SHALL）。
別々の関数が同じメソッドとパスを登録する場合は、別々のノードにしなければならない（SHALL）。

#### Scenario: 二つのバイナリの healthz

- **WHEN** `cmd/api` と `cmd/admin` の別々の関数が、それぞれ `GET /healthz` を登録する
- **THEN** 登録した関数の ID で区別された二つのエンドポイントのノードができる

### Requirement: CLI のコマンドとフラグ

`flag` パッケージのフラグ定義と、cobra のコマンド（`Use`）とフラグ定義を、コマンドとフラグのノードにしなければならない（SHALL）。
ID は `cli:<コマンドのパス>` と `cli:<コマンドのパス> --<フラグ名>` とし、フラグの型、既定値、説明の文字列が定数であれば属性に持たせなければならない（SHALL）。

#### Scenario: cobra のサブコマンド

- **WHEN** ルートのコマンド `repowiki` に、`Use: "generate"` のサブコマンドが足され、そのサブコマンドに文字列のフラグ `out` が定義されている
- **THEN** `cli:repowiki generate` と `cli:repowiki generate --out` のノードができ、フラグのノードは型 `string` を属性に持つ

### Requirement: gRPC のサービス

生成コードの `Register<サービス名>Server` の呼び出しを、gRPC のサービスのノードにし、渡した実装の型への辺を持たせなければならない（SHALL）。

#### Scenario: OrderService の登録

- **WHEN** `pb.RegisterOrderServiceServer(s, &orderServer{})` がある
- **THEN** `OrderService` のサービスのノードができ、`orderServer` への辺を持つ

### Requirement: gorilla/mux の Route の登録

gorilla/mux の `Route` の `Handler` と `HandlerFunc` の呼び出しを、エンドポイントの登録として扱わなければならない（SHALL）。
パスとメソッドは、同じ式の中の `Path`、`PathPrefix`、`Methods` と、受け手の変数に入れた `Route` から決めなければならない（SHALL）。
`Host` や `Queries` などの、パスとメソッド以外の条件は読み飛ばさなければならない（SHALL）。

#### Scenario: PathPrefix と Handler

- **WHEN** `r.PathPrefix("/static/").Handler(fileHandler{})` がある
- **THEN** メソッド `ANY`、パス `/static/*` のエンドポイントができ、`fileHandler` への辺を持つ

#### Scenario: Path と Methods と HandlerFunc

- **WHEN** `r.Methods("POST").Path("/orders").HandlerFunc(create)` がある
- **THEN** メソッド `POST`、パス `/orders` のエンドポイントができ、`create` への辺を持つ

#### Scenario: 登録の後ろの Methods

- **WHEN** `r.HandleFunc("/ping", ping).Name("ping").Methods("GET")` がある
- **THEN** メソッド `GET`、パス `/ping` のエンドポイントができる

### Requirement: gorilla/mux の Subrouter の合成

`Subrouter` を作る式の `PathPrefix` と `Methods` は、そのルータへの登録に合成しなければならない（SHALL）。
`Subrouter` から作った `Subrouter` にも、一つの関数の中で同じ合成を繰り返さなければならない（SHALL）。
登録とルータの両方にメソッドがあれば共通するものだけを使い、共通するものがなければ警告してエンドポイントを作ってはならない（MUST NOT）。

#### Scenario: 前置きの下のメソッドだけの Subrouter

- **WHEN** `files := r.PathPrefix("/files").Subrouter()` と `get := files.Methods("GET").Subrouter()` があり、`get.PathPrefix("/").Handler(h)` がある
- **THEN** メソッド `GET`、パス `/files/*` のエンドポイントができる

#### Scenario: 一致しないメソッド

- **WHEN** `GET` だけの `Subrouter` に `HandleFunc("/x", f).Methods("POST")` を登録している
- **THEN** 警告が出て、この登録からエンドポイントはできない

### Requirement: 前置きによる登録の表記

前置きで登録したエンドポイントのパスは、前置きの直後に `*` を付けて表さなければならない（SHALL）。
パスも前置きも指定しない `Route` の登録は、ルータの前置きに `*` を付けたパスにし、前置きがなければ `/*` にしなければならない（SHALL）。
前置きが文字列定数でない場合は、その部分を除いたパスに「前置きを特定できない」属性を付けなければならない（SHALL）。

#### Scenario: 末尾に区切りのない前置き

- **WHEN** `r.PathPrefix("/static").Handler(h)` がある
- **THEN** パスは `/static*` になる

#### Scenario: 実行時に決まる前置き

- **WHEN** `r.PathPrefix(base).Handler(h)` があり、`base` が文字列定数でない
- **THEN** パス `/*` のエンドポイントができ、前置きを特定できない属性を持つ

### Requirement: インターフェースのメソッドのハンドラ

リポジトリのインターフェースの値のメソッドをハンドラとして登録している場合は、呼び出しグラフからそのメソッドの実装の候補を求め、生成コードとテストの実装を除かなければならない（SHALL）。
候補がリポジトリの一つの実装だけであれば、その実装への辺を張らなければならない（SHALL）。
それ以外の場合は、インターフェースのメソッドへの辺を張り、インターフェースと候補を辺の属性に持たせなければならない（SHALL）。

#### Scenario: 実装が一つ

- **WHEN** `mux.HandleFunc("POST /items", h.PostItem)` の `h` がインターフェース `Handler` の値で、渡される実装が `handler` だけである
- **THEN** `POST /items` のエンドポイントは `handler.PostItem` への辺を持つ

#### Scenario: 生成コードのモックがある

- **WHEN** `handler` と、生成コードの `MockHandler` の両方が `Handler` の値として渡されている
- **THEN** `POST /items` のエンドポイントは `handler.PostItem` への辺を持つ

#### Scenario: 実装が二つ

- **WHEN** 生成コードでない二つの実装が `Handler` の値として渡されている
- **THEN** `POST /items` のエンドポイントはインターフェースのメソッドへの辺を持ち、二つの実装が候補として辺の属性に入る

#### Scenario: 実装のメソッドの中で分岐する

- **WHEN** `mux.HandleFunc("/items", h.Items)` の実装が一つに決まり、その `Items` が `r.Method` で `GET` と `POST` に分岐する
- **THEN** `GET /items` と `POST /items` の二つのエンドポイントができる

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
