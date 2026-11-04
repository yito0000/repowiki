# Proposal

## Why

三系統の文書（機能別リファレンス、設計書、コードの構造に沿う文書）には、共通の入口が要る（[生成する文書](../../../docs/design/documents.md)）。
プロダクト概要は、モジュール要約、機能の一覧、設計書を入力に最後に書くので、それらが出そろったこの位置に置く（[処理の流れと構成要素](../../../docs/design/pipeline.md)の工程 10）。

## What Changes

- 出力先の `index.md` にプロダクト概要を作る。何のためのものか、どんな入口（コマンド、サーバ、ライブラリとしての公開 API）を持つかを書く
- 機能別リファレンス、各設計書、モジュールのページへの目次を、実際に作られたページだけで組み立てる
- モジュール間の依存（`require` と `replace`）を図で載せる
- リファレンスをモジュールごとに分けた場合は、各リファレンスへの入口にする。タグがなく分け方を判定できなかった場合は、そのことを書く
- `--no-llm` では、目次、モジュールの一覧、依存の図だけを書く

## Capabilities

### New Capabilities

- `product-overview`: 出力のトップページであるプロダクト概要の中身を扱う

### Modified Capabilities

- `generation-cache`: プロダクト概要のキャッシュキーを足す（`add-llm-summaries` で導入）

## Impact

- `internal/designdoc` または `internal/render`：プロダクト概要の組み立てを足す
- 前提：`add-llm-summaries`（モジュール要約）。`add-feature-reference` と各設計書の change があれば、その分だけ目次と入力が増える
