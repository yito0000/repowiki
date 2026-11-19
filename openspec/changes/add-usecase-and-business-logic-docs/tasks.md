# Tasks

## 1. ユースケース

- [x] 1.1 `internal/config/config.go` を更新し、`sequence_max_depth`（既定 5）を読む。完了の判定：`internal/config/config_test.go` に足したテストが通る
- [x] 1.2 `internal/designdoc/usecase.go` を新設し、入口の種類ごとに起点の関数を決め、呼び出しグラフを深さの上限まで辿る。完了の判定：1.3 のテストが通る
- [x] 1.3 `internal/designdoc/usecase_test.go` を新設し、`internal/designdoc/testdata/usecase/` でテストする。完了の判定：`go test ./internal/designdoc/...` が通る
  - `POST /orders` のハンドラから `OrderService.Create`、`Store.Save` まで辿られる
  - 8 段の呼び出しで、5 段めまでが辿られる
  - ほかの入口を持つ `main` は起点にならない
  - 入口がなければ、ユースケースがない
- [x] 1.4 `internal/render/mermaid/mermaid.go` を更新し、`sequenceDiagram` の描画と点線の矢印を足す。完了の判定：`internal/render/mermaid/mermaid_test.go` に足したテストが通る
- [x] 1.5 `internal/designdoc/usecase.go` を更新し、シーケンス図（候補の辺の点線、外部の関数で止める、「以下省略」）とページを書く。完了の判定：1.6 のテストが通る
- [x] 1.6 `internal/designdoc/usecase_test.go` にテストを足し、golden を `internal/designdoc/testdata/usecases.md` に置く。完了の判定：`go test ./internal/designdoc/...` が通る
  - `Store` の実装が二つあると、二つの実装への呼び出しが点線で描かれる
  - `(*sql.DB).ExecContext` への矢印が一つ描かれ、その先は描かれない
  - 5 段めの関数に「以下省略」が添えられる
  - `--no-llm` では、説明がなくシーケンス図だけが載る
- [x] 1.7 `internal/summarize/usecase.go` を新設し、流れの説明の呼び出しを作る。候補の辺を候補として渡し、断定しない指示を入れる。完了の判定：1.8 のテストが通る
- [x] 1.8 `internal/summarize/summarize_test.go` にテストを足し、プロンプトの golden を `internal/summarize/testdata/usecase_prompt.golden` に置く。完了の判定：`go test ./internal/summarize/...` が通る
  - `memStore` と `sqlStore` への辺が候補として示される
  - 説明の指示に、どちらかを断定しないことが含まれる
  - `sequence_max_depth` を変えると、説明が作り直される

## 2. ビジネスロジック

- [x] 2.1 `internal/designdoc/businesslogic.go` を新設し、規則の候補の抽出と、規則に到達するユースケースの一覧を実装する。完了の判定：2.2 のテストが通る
- [x] 2.2 `internal/designdoc/businesslogic_test.go` を新設する。完了の判定：`go test ./internal/designdoc/...` が通る
  - 明細が空ならエラーを返す `Order.Validate` は候補に入る
  - フィールドを返すだけの `Order.ID` は候補に入らない
  - `POST /orders` と `PUT /orders/{id}` から `Order.Validate` に到達すると、二つのユースケースへのリンクが載る
  - 候補の辺を経由した到達は、そのことが示される
- [x] 2.3 `internal/summarize/usecase.go` を更新し、候補から規則を選ばせる呼び出しを足す。完了の判定：2.4 のテストが通る
- [x] 2.4 `internal/summarize/summarize_test.go` に、偽の LLM の実装のテストを足す。完了の判定：`go test ./internal/summarize/...` が通る
  - 候補の外の関数が返ると捨てられる
- [x] 2.5 `internal/designdoc/businesslogic.go` を更新し、ページを書く。golden を `internal/designdoc/testdata/business-logic.md` に置く。完了の判定：2.6 のテストが通る
- [x] 2.6 `internal/designdoc/businesslogic_test.go` にテストを足す。完了の判定：`go test ./internal/designdoc/...` が通る
  - `domain.yaml` にドメインの型がなければ、ページが作られない
  - `--no-llm` では、ページが作られない
- [x] 2.7 `cmd/repowiki/llm.go` を更新し、説明と選択の呼び出しを足し、利用上限で止まったときの残りの数に含める。完了の判定：`go test ./cmd/repowiki/...` が通る
- [x] 2.8 `internal/render/site.go` を更新し、二つのページを足す。完了の判定：`go build ./...` が通る
- [x] 2.9 `go test ./internal/designdoc/... ./internal/summarize/... ./internal/render/... -update` で golden を再生成する。完了の判定：`git diff internal/designdoc/testdata internal/summarize/testdata internal/render/testdata` の差分が新設したファイルだけである
- [x] 2.10 `README.md` に `sequence_max_depth` の設定と、`design/usecases.md`、`design/business-logic.md` を足す。完了の判定：目視

## 3. 結合の確認

- [ ] 3.1 HTTP のサーバを持つ業務アプリケーションの公開リポジトリで `generate` を実行し、シーケンス図を GitHub の表示で見る。完了の判定：目視で読めるかと、深さの上限 5 が妥当かを design.md に記録する
- [ ] 3.2 3.1 のユースケースの説明を読む。完了の判定：目視で、候補の辺の先の実装を断定した記述がないことを確かめ、見つけたものを design.md に記録する

## 4. テストの確認

- [x] 4.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 4.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 4.3 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0 で、`design/usecases.md` にシーケンス図だけが載り、`design/business-logic.md` が作られない
