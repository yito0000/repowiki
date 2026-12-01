# api-spec-doc Specification

## Purpose
設計書「API 仕様」のページの中身を定める。
外部に公開するエンドポイントを漏れなく一覧にし、入出力を API 定義とコードの事実から示す。

## Requirements

### Requirement: API 仕様のページ

HTTP のエンドポイントか gRPC のサービスが一つ以上あれば `design/api.md` を作り、なければ作ってはならない（MUST NOT）。
HTTP のエンドポイントはメソッドとパスの組ごとに一行で、登録した関数とハンドラへのリンクを付けて載せなければならない（SHALL）。
gRPC のサービスはメソッドごとに一行で載せなければならない（SHALL）。

#### Scenario: ハンドラ内で分岐するエンドポイント

- **WHEN** `/orders` のハンドラが `GET` と `POST` に分岐する
- **THEN** API 仕様に `GET /orders` と `POST /orders` の二行が載る

### Requirement: 入出力

OpenAPI のオペレーションか `.proto` のメソッドと結ばれたエンドポイントには、リクエストとレスポンスのスキーマまたはメッセージの名前を事実として載せなければならない（SHALL）。
結ばれていないエンドポイントの入出力は、ハンドラのコードを根拠に LLM に説明させ、判断として載せなければならない（SHALL）。

#### Scenario: OpenAPI のないエンドポイント

- **WHEN** `POST /orders` が OpenAPI のどのオペレーションとも結ばれていない
- **THEN** 入出力の説明は、ハンドラを根拠に持つ判断として載る

### Requirement: import による登録

公開されていると判定された import による登録のエンドポイントは、通常のエンドポイントと並べて載せ、import による登録であることと登録元のパッケージを示さなければならない（SHALL）。
判定できないものは載せたうえで、公開されるかを静的に判定できなかったことを書かなければならない（SHALL）。
公開されていないと判定されたものは、API 仕様に載せてはならない（MUST NOT）。

#### Scenario: pprof が公開されている

- **WHEN** `net/http/pprof` を import し、`http.ListenAndServe(":8080", nil)` を呼んでいる
- **THEN** `/debug/pprof/` のエンドポイントが、import による登録であることと登録元 `net/http/pprof` を示して載る

### Requirement: 外部のハンドラ

外部パッケージのハンドラが登録されたエンドポイントでは、各メソッドが何をするかを書いてはならない（MUST NOT）。
ハンドラの doc コメントが仕様書（RFC など）に触れている場合に限り、その仕様書へのリンクを置かなければならない（SHALL）。

#### Scenario: ReverseProxy を登録する

- **WHEN** `/api/` に `httputil.NewSingleHostReverseProxy` の戻り値を登録している
- **THEN** 行のハンドラの列には外部のハンドラ `httputil.NewSingleHostReverseProxy` へのリンクが載り、入出力の列は空で、転送の処理の中身は書かれない

### Requirement: 前置きを特定できないエンドポイント

前置きを特定できない属性を持つエンドポイントは、登録の行のパスのまま載せ、前置きを特定できなかったことを行に書かなければならない（SHALL）。

#### Scenario: 二段の関数を経た Mount

- **WHEN** 前置きを特定できない属性を持つ `GET /users` がある
- **THEN** 行のパスは `/users` のままで、前置きを特定できなかったことが書かれる

### Requirement: インターフェースを通したハンドラ

実装を一つに決められないインターフェースのメソッドは、ハンドラの列に、インターフェースの宣言へのリンクと「（インターフェース）」を付けて載せなければならない（SHALL）。
備考には、実装を一つに決められなかったことと、候補があればその名前を書かなければならない（SHALL）。
この行を外部のハンドラとして書いてはならず（MUST NOT）、入出力を LLM に説明させてはならない（MUST NOT）。

#### Scenario: 候補が二つある

- **WHEN** `POST /items` のハンドラがインターフェースのメソッド `api.Handler.PostItem` で、候補が `handlerA.PostItem` と `handlerB.PostItem` である
- **THEN** ハンドラの列に `api.Handler.PostItem`（インターフェース）が載り、備考に二つの候補が載り、「外部の」という語は載らない

#### Scenario: 実装が一つに決まる

- **WHEN** `POST /items` のハンドラの実装が `handler.PostItem` に決まっている
- **THEN** ハンドラの列に `handler.PostItem` へのリンクが載り、API 定義と結ばれていなければ、その実装が入出力の説明の根拠になる
