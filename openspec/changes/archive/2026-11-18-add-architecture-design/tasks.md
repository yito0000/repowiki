# Tasks

## 1. 呼び出しグラフ

- [x] 1.1 リポジトリ内のパッケージを SSA に変換し、CHA と VTA で `calls` の辺を作る処理を `internal/analyze/golang` に実装し、直接の呼び出しの `testdata` で辺を確かめる
- [x] 1.2 インターフェース越しの辺に候補の属性を付け、実装が二つあるインターフェースの `testdata` で確かめる
- [x] 1.3 `--callgraph` と SSA の関数の数による CHA への切り替え、ログの出力、キャッシュキーへの追加を実装し、テストで確かめる
- [x] 1.4 パッケージ数が百を超える公開リポジトリで、ビルドタグ `callgraphprobe` のテスト（`internal/analyze/golang/callgraph_probe_test.go`）を使い、SSA と VTA の時間とメモリを測る。完了の判定：SSA の関数の数、各段階の時間、ヒープの最大が design.md にある
- [x] 1.5 `internal/analyze/golang/calls.go` を更新し、1.4 の結果から `VTAFunctionLimit` を決める。完了の判定：`go test ./internal/analyze/golang/...` が通り、決めた理由が design.md にある

## 2. 単位の一覧

- [x] 2.1 slug、title、members、excluded の読み書きと、予約した slug の検査を実装し、テストで確かめる
- [x] 2.2 消えたノード ID の警告を実装し、一覧から自動で消えないテストを書く
- [x] 2.3 初回の束ねと、二回目以降に新しいノードだけを LLM に渡す処理を実装し、偽の LLM の実装で渡される入力を検査するテストを書く
- [x] 2.4 `--frozen`（一覧と `pages.yaml` を書き換えない、未分類、警告、終了コード 0）を実装し、各 Scenario をテストにする

## 3. アーキテクチャ設計のページ

- [x] 3.1 コンポーネント間の依存の図（import の辺からの集約）と、ディレクトリの畳み方を実装し、ノード数の上限のテストを書く
- [x] 3.2 コンポーネントごとの説明を LLM で書かせ、`design/architecture.md` を組み立てる。ゴールデンファイルのテストを書く
- [x] 3.3 `--no-llm` の場合のページ（畳んだ図と import の一覧）を実装し、`components.yaml` が作られないテストを書く
- [x] 3.4 モジュール要約の入力にパッケージをまたぐ呼び出しの一覧を足し、キャッシュキーに反映されることをテストで確かめる

## 4. 結合の確認

- [x] 4.1 このリポジトリ自身と、1.4 で使ったリポジトリで `generate` を実行し、`design/architecture.md` の図を GitHub の表示で見る。完了の判定：目視（読めるかと、読めなくなる境目がノード数と辺の数のどちらで決まるかを design.md に書く）
- [x] 4.2 `components.yaml` を書き換えて再生成し、その内容がページに反映されることと、`--frozen` で一覧が変わらないことを確かめる（偽の LLM を使う CLI のテストで確認）
- [x] 4.3 `internal/config/config.go` を更新し、4.1 の結果に合わせて `diagram_max_nodes` の既定値（`DefaultDiagramNodes`）を見直す（変えない場合は、理由を design.md に書く。辺の数で決めるべきと分かった場合は、設定の項目が変わるので spec を先に直す）。完了の判定：`go test ./internal/config/... ./internal/designdoc/...` が通る
- [x] 4.4 `internal/designdoc/architecture.go` を更新し、パッケージの単位で描く図のノードの名前を、import パスからリポジトリのルートからの相対ディレクトリ（畳んで描く図と同じ）に変える（4.1 で、完全な import パスが GitHub の描画で切れて見分けられなかったため）。完了の判定：`go test ./internal/designdoc/...` が通る
- [x] 4.5 `go test ./internal/designdoc/... -update` で `internal/designdoc/testdata/architecture.md` を再生成する。完了の判定：`git diff internal/designdoc/testdata` の差分がノードの名前の変化だけである
- [x] 4.6 `internal/designdoc/architecture.go` を更新し、パッケージの単位の図と畳んだ図のノードの名前を、図の中のほかのノードと区別できる最短の末尾（`/` で区切った要素の単位）にする。畳んだ印の `/…` は残す（4.4 のあとも、GitHub の描画が 17 文字前後で名前を切り、`internal/analyze` が三つ並んだため）。テストのケースを `internal/designdoc/architecture_test.go` に足す
  - 末尾の要素が重ならない名前は、最後の要素だけになる
  - 末尾の要素が重なる名前は、重ならなくなるまで要素を足す
  - `/…` の付いた名前は、印を除いて縮め、印を付け直す
  - ルートの `.` は変えない
  完了の判定：`go test ./internal/designdoc/...` が通る
- [x] 4.7 `go test ./internal/designdoc/... ./internal/render/... -update` で golden を再生成する。完了の判定：`git diff --ignore-cr-at-eol` の差分がノードの名前と、それに伴う `.evidence.json` のハッシュの変化だけである

## 5. テストの確認

- [x] 5.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 5.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 5.3 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0 で、ページが書き出される
