# Spec Delta

## ADDED Requirements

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
