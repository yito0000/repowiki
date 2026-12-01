# Spec Delta

## ADDED Requirements

### Requirement: GOROOT と go コマンドの版の比較

環境変数 `GOROOT` が設定されている場合、解析器はパッケージの読み込みを始める前に、`GOROOT` のツールチェーンの版と `go` コマンドの版を比べなければならない（SHALL）。
版が違えば、`GOROOT` のパス、両方の版、直し方（`GOROOT` を外すか、`$GOROOT/bin` を PATH の先頭に置く）を示す一行のエラーで終わらなければならない（SHALL）。
`GOROOT` のツールチェーンの版を読み取れなければ、比べずに解析を続けなければならない（SHALL）。

#### Scenario: 版が食い違う

- **WHEN** PATH の `go` が go1.27.0 で、`GOROOT` が go1.26.10 のツールチェーンを指す状態で `generate` を実行する
- **THEN** 終了コード 1 で、`GOROOT` のパスと二つの版と直し方を含む一行のエラーが出る

#### Scenario: 版が一致する

- **WHEN** `GOROOT` が PATH の `go` と同じ版のツールチェーンを指す
- **THEN** 解析はこれまでと同じように進む

#### Scenario: 版を読み取れない

- **WHEN** `GOROOT` がソースからビルドした開発版のツールチェーンを指し、版のファイルがない
- **THEN** 版を比べずに解析が進む
