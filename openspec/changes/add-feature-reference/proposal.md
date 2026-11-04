# Proposal

## Why

使う人は機能から探し、パッケージの分け方は知らない（[生成する文書](../../../docs/design/documents.md)の「機能別リファレンス」）。
入口、設定のキー、公開 API の宣言は `add-entrypoint-config-extraction` で構造グラフに入ったが、それを機能へ束ねてページにする工程がまだない。
機能の束ねは LLM の判断が単位を決める唯一の工程なので、`add-architecture-design` で作った単位の固定の仕組みを使い、`features.yaml` に固定する。
roadmap の六番めの項目である。

## What Changes

- 入口（CLI、HTTP、gRPC）、設定のキー、公開 API の宣言（`main` でも `internal` 配下でもないパッケージの公開された関数と型）を、LLM に機能へ束ねさせ、`.repowiki/features.yaml` に固定する。members にはパッケージの ID も書けるようにする
- 機能ごとに `reference/<slug>.md` を作り、目的、使い方、設定項目、例、注意点の節を、根拠のあるものだけ書く。機能の一覧を `reference/index.md` に置く
- 設定項目の表のキー、型、既定値は事実から書き、意味の説明だけを LLM に書かせる
- 例の節のコードは、`Example` 関数のソース、`testdata` の設定ファイル、文書の節のコードブロックから事実として書き出す
- リリースの単位（独立したタグでリリースされるモジュール）ごとにリファレンスを分け、分けたことを `pages.yaml` に記録する
- 機能、コンポーネントの表示名を用語集として、機能別リファレンスと設計書のプロンプトに渡す
- `check` に、入口、設定のキー、公開 API の宣言のうちどのページの根拠にもなっていないものの報告を足す

## Capabilities

### New Capabilities

- `feature-reference`: 機能別リファレンスの機能の束ね方、ページの節と中身、リファレンスの分け方を扱う

### Modified Capabilities

- `evidence-check`: どのページにも載っていない入口、設定のキー、公開 API の宣言の報告を足す（`add-check-command` で導入）
- `generation-cache`: 機能の束ね、機能別リファレンス、用語集のキャッシュキーを足す（`add-llm-summaries` で導入）

## Impact

- 新規パッケージ：`internal/reference`
- 解析対象のリポジトリへの書き込み：`.repowiki/features.yaml`
- 前提：`add-entrypoint-config-extraction`、`add-architecture-design`、`add-build-and-release-docs`（タグと文書の節）
