# Proposal

## Why

要約だけの出力では、DeepWiki などとの違いが見えない。
repowiki の価値は設計書の形に合わせた文書にあり、それを最初に確かめられるのが、事実だけで書けるビルドとデプロイのページである（[未決事項と最初の縦切り](../../../docs/design/roadmap.md)の工程 3）。
設定ファイルのノードを構造グラフに足す経路も、ここで一度通しておく。

## What Changes

- `internal/analyze/ci` を新設し、GitHub Actions のワークフロー、ジョブ、ステップ、ジョブの依存（`needs`）、トリガーを構造グラフに入れる
- CI のノードは GitHub Actions に固有の形ではなく、ワークフロー、ジョブ、依存、トリガーという CI に共通の形で持つ
- `design/build-deploy.md` を `--no-llm` の事実だけで出す。ワークフローごとのトリガー、ジョブの一覧、ジョブの依存のフローチャートを載せる
- 図は `render` が構造グラフから Mermaid で描き、ノードと辺を ID の順に並べる。この change で図の描き方の共通の規則を決める

## Capabilities

### New Capabilities

- `ci-analysis`: CI の定義を読み、ワークフロー、ジョブ、ステップ、依存、トリガーを構造グラフに入れる
- `build-deploy-doc`: 設計書「ビルドとデプロイ」のページの中身を扱う

### Modified Capabilities

- `wiki-output`: 図を構造グラフから描く規則（`add-code-structure-pages` で導入する capability に要件を足す）

## Impact

- 新規パッケージ：`internal/analyze/ci`、`internal/designdoc`
- `internal/graph`：CI のノードと辺の種類、属性の構造体を足す
- 依存：YAML の読み取り（`add-code-structure-pages` で入れたものを使う）
- 前提：`add-go-structure-graph`、`add-code-structure-pages`
