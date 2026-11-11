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

#### Scenario: chi の Get

- **WHEN** `r.Get("/health", health)` があり、`r` が chi のルータである
- **THEN** メソッド `GET`、パス `/health` のエンドポイントのノードができる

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
