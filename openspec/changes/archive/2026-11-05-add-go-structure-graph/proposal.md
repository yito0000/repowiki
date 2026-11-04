# Proposal

## Why

repowiki のすべての記述は、構造グラフのノードを根拠に持つ（[目的と原則](../../../docs/design/overview.md)）。
ところが現在の `internal/graph` は、パッケージ、型、関数、インターフェースの四種類のノードと四種類の辺しか持たず、ノード ID の形式も、根拠の版にするハッシュも決まっていない。
最初の縦切り（[未決事項と最初の縦切り](../../../docs/design/roadmap.md)）の工程 1 にあたるこの土台がないと、後続の change はどれも根拠を付けられない。

## What Changes

- 構造グラフのノードと辺に、種類ごとの属性を型付きで持たせる仕組みを足す。汎用の `map` にはせず、同じ内容がいつも同じバイト列に直列化されるようにする
- ノード ID の形式を、対象ごとに慣用の名前に沿う形で決める（Go の宣言は `pkg#Type.Method`、モジュールは `mod:` を前に付けるなど）
- 根拠の版として、位置を含まないノード内容のハッシュを計算できるようにする
- Go の解析器 `internal/analyze/golang` を新設し、モジュール、パッケージ、ファイル、型、関数と、`contains` と `imports` の辺を構造グラフに入れる
- 解析の入力（作業ツリー、設定、Go のツールチェーンの版）と、`go list` に渡す環境変数の固定を決める。repowiki 自身の出力と `.repowiki/` は解析の対象から外す
- ビルド構成（`GOOS` と `GOARCH`）を一つに固定し、除外されたファイルを理由付きでノードとして残す

## Capabilities

### New Capabilities

- `structure-graph`: 言語に依存しない構造グラフのデータモデル。ノードと辺の種類、種類ごとの属性、ノード ID の形式、根拠の版にする内容ハッシュを扱う
- `go-analysis`: Go のリポジトリを型情報付きで読み、構造グラフに変換する。解析の入力の範囲、ツールチェーンの環境の固定、モジュールの探し方、ビルド構成の固定を扱う

### Modified Capabilities

なし

## Impact

- `internal/graph`：`Node` と `Edge` に属性の項目を足し、ノードと辺の種類を増やす。既存の `AddNode`、`AddEdge`、`Node`、`Outgoing` の呼び出し側は今のところテストだけである
- 新規パッケージ：`internal/analyze/golang`
- 依存：`golang.org/x/tools/go/packages` を追加する
- 実行環境：解析の実行に Go のツールチェーン（`go list`）が要る
