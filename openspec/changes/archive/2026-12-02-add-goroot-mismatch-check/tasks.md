# Tasks

## 1. 版の比較

- [x] 1.1 `internal/analyze/golang/env.go` に、`GOROOT` の値と `go` コマンドの版を受け取って `$GOROOT/VERSION` と比べる関数を足す。完了の判定：1.3 のテストが通る
- [x] 1.2 `internal/analyze/golang/analyze.go` の `Analyze` を更新し、`goEnvVersion` の直後に 1.1 の関数を呼ぶ。完了の判定：1.4 のテストが通る
- [x] 1.3 `internal/analyze/golang/env_test.go` を新設し、1.1 の関数を一時ディレクトリの `VERSION` でテストする。完了の判定：`go test ./internal/analyze/golang/...` が通る
  - 版が違えば、`GOROOT` のパス、二つの版、直し方を含み、改行を含まないエラーを返す
  - 版が同じならエラーを返さない（`VERSION` の二行めは版に含めない）
  - `GOVERSION` に `X:` の実験の指定が続いても、同じ版ならエラーを返さない
  - `GOROOT` が空、`VERSION` がない、一行めが `go` の版でない場合は、エラーを返さない
- [x] 1.4 `internal/analyze/golang/env_test.go` に、`Analyze` を通したテストを足す。完了の判定：`go test ./internal/analyze/golang/...` が通る
  - 別の版の `VERSION` を持つ一時ディレクトリを `GOROOT` にすると、パッケージの読み込みの前に 1.1 のエラーになる
- [x] 1.5 `README.md` の Go のツールチェーンの説明に、`GOROOT` の食い違いのエラーと直し方を足す。完了の判定：目視

## 2. テストの確認

- [x] 2.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 2.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 2.3 ビルドした repowiki を、`GOROOT` だけ別の版のツールチェーンに向けて実行する。完了の判定：終了コード 1 で、標準エラー出力が一行になる
- [x] 2.4 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0
