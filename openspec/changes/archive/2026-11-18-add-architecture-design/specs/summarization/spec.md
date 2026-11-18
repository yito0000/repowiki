# Spec Delta

## ADDED Requirements

### Requirement: モジュール要約に渡す呼び出しの事実

モジュール要約の入力には、モジュール内のパッケージをまたぐ `calls` の辺のうち、候補の属性を持たないものの一覧を含めなければならない（SHALL）。
入力が上限を超える場合は、その一覧をパッケージの組ごとの件数と例にまとめてよい（summarization の「モジュール要約の入力の上限」）。

#### Scenario: パッケージをまたぐ呼び出し

- **WHEN** `cmd/app#main` が `internal/core#Run` を直接呼んでいる
- **THEN** モジュール要約の入力に、`cmd/app#main` から `internal/core#Run` への呼び出しが含まれる
