# Spec Delta

## ADDED Requirements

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
