# Spec Delta

## MODIFIED Requirements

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
