# Tasks

## 1. 機能の束ね

- [x] 1.1 `internal/reference/targets.go` を新設し、束ねる対象（入口、設定のキー、公開 API の宣言）を集める。完了の判定：1.2 のテストが通る
- [x] 1.2 `internal/reference/targets_test.go` を新設する。完了の判定：`go test ./internal/reference/...` が通る
  - 入口も設定のキーも持たないライブラリでは、公開された関数と型だけが対象になる
  - `internal/core` の公開された関数 `Run` は対象に含まれない
  - `main` のパッケージの関数は対象に含まれない
- [x] 1.3 `internal/registry/registry.go` を更新し、members のパッケージの ID をそのパッケージの公開 API の宣言すべてに展開する関数を足す。完了の判定：1.4 のテストが通る
- [x] 1.4 `internal/registry/registry_test.go` にテストを足す。完了の判定：`go test ./internal/registry/...` が通る
  - パッケージの ID を書くと、そのパッケージの公開された関数と型がすべてその機能に属する
  - 同じ宣言をパッケージの ID と個別の ID の両方で書いても、一度だけ数える
- [x] 1.5 `internal/summarize/features.go` を新設し、パッケージ要約とモジュール要約を手がかりにした束ねの呼び出しを作る。完了の判定：1.6 のテストが通る
- [x] 1.6 `internal/summarize/summarize_test.go` に、偽の LLM の実装で束ねを確かめるテストを足す。完了の判定：`go test ./internal/summarize/...` が通る
  - 二回目は一覧にないノードだけが渡される
  - 既存の機能の slug と title は書き換えられない
- [x] 1.7 `cmd/repowiki/llm.go` を更新し、`features.yaml` の読み書きと束ねの呼び出しを足し、`--frozen` では書き換えずに未分類にする。完了の判定：`go test ./cmd/repowiki/...` が通る

## 2. 機能のページ

- [x] 2.1 `internal/summarize/glossary.go` を新設し、機能とコンポーネントの slug と title の対から用語集を作る。完了の判定：2.2 のテストが通る
- [x] 2.2 `internal/summarize/summarize_test.go` に、キャッシュキーのテストを足す。完了の判定：`go test ./internal/summarize/...` が通る
  - 一つの機能に属するフラグを変えると、その機能のページだけが作り直される
  - 機能の表示名を変えると、用語集を使う呼び出しがすべて作り直される
- [x] 2.3 `internal/summarize/prompt.go` と `internal/summarize/components.go` を更新し、使う人向けの書き方の指示と用語集をプロンプトに入れる。完了の判定：2.4 のテストが通る
- [x] 2.4 `go test ./internal/summarize/... -update` でプロンプトのテンプレートの golden を再生成する。完了の判定：`git diff internal/summarize/testdata` の差分が用語集と書き方の指示の追加だけである
- [x] 2.5 `internal/reference/pages.go` を新設し、機能のページの節（目的、使い方、設定項目、例、注意点）、`reference/index.md`、`reference/unsorted.md` を組み立てる。完了の判定：2.6 のテストが通る
- [x] 2.6 `internal/reference/pages_test.go` を新設する。完了の判定：`go test ./internal/reference/...` が通る
  - 設定のキーが一つも属さない機能では、設定項目の節が現れない
  - struct タグの設定の行で、キー、型、既定値が事実になり、意味の列が判断になる
  - `Example` 関数があると、例の節の先頭にそのソースとリンクが載る
  - `testdata` の設定ファイルと文書のコードブロックが、`Example` 関数の後に載る
  - `--frozen` で一覧にないノードは `reference/unsorted.md` に載る
- [x] 2.7 `internal/render/site.go` を更新し、`reference/` のページを足す。完了の判定：`go build ./...` が通る

## 3. リファレンスの分け方

- [x] 3.1 `internal/reference/release.go` を新設し、タグからリリースの単位を判定する。完了の判定：3.2 のテストが通る
- [x] 3.2 `internal/reference/release_test.go` を新設する。完了の判定：`go test ./internal/reference/...` が通る
  - モジュールが一つなら、リファレンスは一つになる
  - `v1.2.0` と `sub/v1.2.0` が同じコミットに付いていれば、リファレンスは一つになる
  - `v1.4.0` と `sub/v0.3.0` が別々のコミットに付いていれば、モジュールごとに分かれる
  - タグがなければ一つにし、判定できなかったことが記録される
- [x] 3.3 `internal/render/summaries.go` を更新し、`pages.yaml` の `split_reference` を読み書きする。完了の判定：`go test ./internal/render/...` が通る
- [x] 3.4 `internal/reference/pages.go` を更新し、モジュールごとのリファレンスのパスと、`require` で依存するモジュールの連携の節を足す。完了の判定：3.5 のテストが通る
- [x] 3.5 `internal/reference/pages_test.go` にテストを足す。完了の判定：`go test ./internal/reference/...` が通る
  - `sub` がルートを `require` していると、`sub` のリファレンスに連携の節とルートへのリンクがある
  - 前回分けたリファレンスは、条件を満たさなくなっても分けたまま出る
- [x] 3.6 `cmd/repowiki/main.go` を更新し、初めて分けた実行で URL が変わったページの一覧をログに出す。完了の判定：`cmd/repowiki/main_test.go` に足したテストが通る

## 4. 検査

- [x] 4.1 `internal/verify/verify.go` を更新し、入口、設定のキー、公開 API の宣言のうちどのページの根拠にもなっていないものを報告する。`features.yaml` の `excluded` は報告しない。完了の判定：4.2 のテストが通る
- [x] 4.2 `internal/verify/verify_test.go` にテストを足す。完了の判定：`go test ./internal/verify/...` が通る
  - フラグを足して `generate` し直さずに `check` すると、そのフラグが報告される
  - `excluded` にある `DebugDump` は報告されない
- [x] 4.3 `cmd/repowiki/check.go` を更新し、報告の表示と終了コードを足す。完了の判定：`go test ./cmd/repowiki/...` が通る
- [x] 4.4 `go test ./internal/verify/... ./internal/render/... -update` で golden を再生成する。完了の判定：`git diff internal/verify/testdata internal/render/testdata` の差分が報告の種類の追加と `reference/` のページの追加だけである
- [x] 4.5 `README.md` の構成の一覧に `internal/reference` を、`features.yaml` の説明、`reference/` のページ、`check` の報告の種類を足す。完了の判定：目視

## 5. 結合の確認

- [x] 5.1 このリポジトリ自身で `generate` を実行する。完了の判定：`generate` と `check` のフラグがすべて、どれかの機能のページに載る
- [x] 5.2 ライブラリの公開リポジトリで `generate` を実行する。完了の判定：公開 API の宣言だけで機能別リファレンスができ、目視で機能の名前が使う人から探せる名前になっているかを確かめて design.md に記録する

## 6. テストの確認

- [x] 6.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 6.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 6.3 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0 で、`reference/` のページが作られない
