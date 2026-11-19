# Tasks

## 1. 型の参照の辺

- [x] 1.1 `internal/graph/graph.go` と `internal/graph/data.go` を更新し、辺の種類 `type-ref` と、フィールド、埋め込み、シグネチャの別の属性を足す。完了の判定：`go build ./...` が通る
- [x] 1.2 `internal/analyze/golang/typerefs.go` を新設し、リポジトリ内の型のフィールド、埋め込み、メソッドのシグネチャから `type-ref` の辺を張る。完了の判定：1.4 のテストが通る
- [x] 1.3 `internal/analyze/golang/analyze.go` を更新し、1.2 の処理を呼ぶ。完了の判定：`go build ./...` が通る
- [x] 1.4 `internal/analyze/golang/typerefs_test.go` を新設し、`internal/analyze/golang/testdata/typerefs/` でテーブル駆動テストを書く。完了の判定：`go test ./internal/analyze/golang/...` が通る
  - `Items []*Item` のフィールドから、フィールドの属性を持つ `Order` から `Item` への辺がある
  - マップの値とチャネルの要素の型にも辺がある
  - 埋め込んだ型には、埋め込みの属性を持つ辺がある
  - メソッドの引数と戻り値の型には、シグネチャの属性を持つ辺がある
  - 標準ライブラリの型（`time.Time`）への辺はない

## 2. 候補の絞り込みと選択

- [x] 2.1 `internal/designdoc/domain.go` を新設し、候補の型の絞り込みを実装する。完了の判定：2.2 のテストが通る
- [x] 2.2 `internal/designdoc/domain_test.go` を新設する。完了の判定：`go test ./internal/designdoc/...` が通る
  - ハンドラの中でリクエストの本文の読み取りにだけ使われる `createOrderRequest` は候補に入らない
  - `orders` のテーブルと対応づいた `Order` は候補に入る
  - 生成コードの型とテストファイルの型は候補に入らない
- [x] 2.3 `cmd/repowiki/main.go` を更新し、`domain.yaml` を `registry.Load`（キー `domain`、種類は型）で解析の前に読む。完了の判定：`go build ./...` が通る
- [x] 2.4 `internal/summarize/domain.go` を新設し、候補を渡して中心の型を選ばせる呼び出しと、型ごとの説明の呼び出しを作る。完了の判定：2.5 のテストが通る
- [x] 2.5 `internal/summarize/summarize_test.go` に、偽の LLM の実装のテストを足す。完了の判定：`go test ./internal/summarize/...` が通る
  - 候補の外の型が返ると捨てられ、ログに出る
  - 二回目は `domain.yaml` にない候補だけが渡される
  - ドメインの型のフィールドを変えると、説明が作り直される
- [x] 2.6 `cmd/repowiki/llm.go` を更新し、選択と説明の呼び出し、`domain.yaml` の書き出し、型以外のノードの警告、`--frozen` で書き換えない扱いを足す。完了の判定：2.7 のテストが通る
- [x] 2.7 `cmd/repowiki/llm_test.go` にテストを足す。完了の判定：`go test ./cmd/repowiki/...` が通る
  - `domain.yaml` の members に関数の ID を書くと、型ではないことが警告され、その ID は使われない
  - `--frozen` では `domain.yaml` が書き換えられない

## 3. ドメインモデルのページ

- [x] 3.1 `internal/designdoc/domain.go` を更新し、クラス図の描画、上限による畳み方、型ごとの説明、DB 設計へのリンクを書く。完了の判定：3.2 のテストが通る
- [x] 3.2 `internal/designdoc/domain_test.go` にテストを足し、golden を `internal/designdoc/testdata/domain-model.md` に置く。完了の判定：`go test ./internal/designdoc/...` が通る
  - `Order` のフィールドの型が `Customer` なら、クラス図に関係が描かれる
  - 型の数が上限を超えると、参照の多い順に上限まで描かれ、残りが図の下に一覧で載る
  - `Order` の項には、DB 設計のページの `orders` へのリンクだけが置かれる
  - ドメインの型がなければ、ページが作られない
  - `--no-llm` では、ページが作られない
- [x] 3.3 `internal/render/site.go` を更新し、ドメインモデルのページを足す。完了の判定：`go build ./...` が通る
- [x] 3.4 `go test ./internal/designdoc/... ./internal/render/... -update` で golden を再生成する。完了の判定：`git diff internal/designdoc/testdata internal/render/testdata` の差分が `domain-model.md` の追加だけである
- [x] 3.5 `README.md` に `domain.yaml` の説明と `design/domain-model.md` を足す。完了の判定：目視

## 4. 結合の確認

- [ ] 4.1 ドメインの型が明確な公開リポジトリ（業務アプリケーション）と、ライブラリの二つで `generate` を実行する。完了の判定：終了コード 0 で、業務アプリケーションでは `design/domain-model.md` が書き出される
- [ ] 4.2 4.1 で選ばれた型を読む。完了の判定：目視で妥当かを確かめ、候補の絞り込みの規則の見直しを design.md に記録する

## 5. テストの確認

- [x] 5.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 5.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 5.3 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0 で、`design/domain-model.md` が作られない
