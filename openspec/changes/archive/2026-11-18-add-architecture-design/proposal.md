# Proposal

## Why

縦切りの後に最初に足す設計書は、import グラフだけで根拠がそろうアーキテクチャ設計である（[未決事項と最初の縦切り](../../../docs/design/roadmap.md)）。
パッケージをコンポーネントへまとめる判断は LLM が行うので、その結果を固定する仕組み（`.repowiki/components.yaml` と `--frozen`）がここで初めて要る。
呼び出しグラフの実装と VTA の費用の測定も、この段階まで遅らせてきたものである（[処理の流れと構成要素](../../../docs/design/pipeline.md)）。

## What Changes

- リポジトリ内のパッケージを SSA に変換し、VTA で呼び出しグラフを作って `calls` の辺を入れる。`--callgraph=vta|cha` と、SSA の関数の数による CHA への切り替えを足す
- インターフェース越しの呼び出しの辺に「候補」の属性を付ける
- LLM が決めた単位を `.repowiki/` の YAML（slug、title、members、excluded）に固定する共通の仕組みを作り、最初の利用者として `components.yaml` を使う
- `generate --frozen` を足す。単位の一覧とページの記録を書き換えず、どの単位にも属さないノードは「未分類」に載せる
- `design/architecture.md` を作る。コンポーネント間の依存の図と、コンポーネントごとの説明を載せる
- 図のノード数の上限（初期値 30）を設け、超えたらコンポーネントの単位に、`components.yaml` がなければディレクトリの階層を一段ずつ上げて畳む
- モジュール要約の入力に、パッケージ間で実際に呼ばれている関数の一覧を加える

## Capabilities

### New Capabilities

- `call-graph`: 型解決済みの呼び出しグラフの構築と、構築の段階の選び方を扱う
- `unit-registry`: LLM が決めた単位を `.repowiki/` の YAML に固定し、次回以降の入力にする仕組みと、`--frozen` の振る舞いを扱う
- `architecture-doc`: 設計書「アーキテクチャ設計」のページの中身を扱う

### Modified Capabilities

- `cli`: `--callgraph` と `--frozen` を足す（`add-code-structure-pages` で導入）
- `summarization`: モジュール要約の入力に、呼び出しグラフから取った関数の一覧を足す（`add-llm-summaries` で導入）

## Impact

- 新規パッケージ：`internal/designdoc` にアーキテクチャ設計を足す。単位の一覧の読み書きは `internal/registry`（仮）に置く
- 依存：`golang.org/x/tools/go/ssa`、`golang.org/x/tools/go/callgraph/cha`、`golang.org/x/tools/go/callgraph/vta`
- 解析対象のリポジトリへの書き込み：`.repowiki/components.yaml`
- 前提：縦切りの五つの change
