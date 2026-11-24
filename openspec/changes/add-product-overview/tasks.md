# Tasks

## 1. プロダクト概要

- [x] 1.1 `internal/render/layout.go` を更新し、直下の `index.md` のパスを足す。完了の判定：`go build ./...` が通る
- [x] 1.2 `internal/render/overview.go` を新設し、組み立てたページの一覧から目次を組み立てる。完了の判定：1.4 のテストが通る
- [x] 1.3 `internal/render/overview.go` を更新し、`require` と `replace` からモジュール間の依存の図と、リファレンスの分け方の表示を足す。完了の判定：1.4 のテストが通る
- [x] 1.4 `internal/render/overview_test.go` を新設する。完了の判定：`go test ./internal/render/...` が通る
  - テーブルのないリポジトリでは、目次に DB 設計へのリンクが現れない
  - モジュールが一つなら、依存の図が描かれない
  - `tools` がルートを `require` し `replace` でリポジトリ内を指すと、`tools` からルートへの矢印が描かれる
  - リファレンスを分けた場合は、モジュールごとのリンクが並ぶ
  - タグのないクローンで複数のモジュールを持つと、分け方を判定できなかったことが書かれる
  - 目次の順が、機能別リファレンス、設計書、モジュールの順になる
- [x] 1.5 `internal/render/site.go` を更新し、ほかのページを組み立てた後に `index.md` を組み立てる。完了の判定：`go build ./...` が通る
- [x] 1.6 `internal/summarize/overview.go` を新設し、目的と入口の説明の呼び出しを作る。キャッシュキーは design.md のとおりにする。完了の判定：1.7 のテストが通る
- [x] 1.7 `internal/summarize/summarize_test.go` に、偽の LLM の実装のテストを足す。完了の判定：`go test ./internal/summarize/...` が通る
  - CLI のコマンドと公開 API を持つリポジトリで、両方の入口がそれぞれのノードを根拠に書かれる
  - DB 設計のページのキーが変わると、プロダクト概要が作り直される
  - どのキーも変わらなければ、作り直されない
- [x] 1.8 `cmd/repowiki/llm.go` を更新し、ほかの呼び出しの後にプロダクト概要の呼び出しを置き、利用上限で止まったときの残りの数に含める。完了の判定：`go test ./cmd/repowiki/...` が通る
- [x] 1.9 `go test ./internal/render/... -update` で golden を再生成する。完了の判定：`git diff internal/render/testdata` の差分が `golden/index.md` と `golden_llm/index.md` の追加と、`.evidence.json` の該当ブロックの追加だけである
- [x] 1.10 `README.md` の出力されるページに `index.md` を足す。完了の判定：目視

## 2. 結合の確認

- [ ] 2.1 このリポジトリ自身で `generate` を実行する。完了の判定：`index.md` から三系統のすべてのページに辿れる
- [ ] 2.2 2.1 の直後に `check` を実行する。完了の判定：報告が出ない

## 3. テストの確認

- [x] 3.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 3.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 3.3 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0 で、`index.md` が目次とモジュールの一覧だけでできている
