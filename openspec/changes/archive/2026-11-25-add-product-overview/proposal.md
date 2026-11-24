# Proposal

## Why

三系統の文書（機能別リファレンス、設計書、コードの構造に沿う文書）には、共通の入口が要る（[生成する文書](../../../docs/design/documents.md)）。
プロダクト概要は、モジュール要約、機能の一覧、設計書を入力に最後に書くので、それらが出そろったこの位置に置く
（[処理の流れと構成要素](../../../docs/design/pipeline.md)の工程 10）。

## What Changes

- 出力先の `index.md` にプロダクト概要を作る。何のためのものか、どんな入口（コマンド、サーバ、ライブラリとしての公開 API）を持つかを書く
- 機能別リファレンス、各設計書、モジュールのページへの目次を、実際に作られたページだけで組み立てる
- モジュール間の依存（`require` と `replace`）を図で載せる
- リファレンスをモジュールごとに分けた場合は、各リファレンスへの入口にする。タグがなく分け方を判定できなかった場合は、そのことを書く
- `--no-llm` では、目次、モジュールの一覧、依存の図だけを書く

## Non-goals

- README の内容をそのまま写すこと。README は文書の節として根拠に使うだけにする
- 利用者向けの導入手順（インストール、最初の一歩）の生成。機能別リファレンスの使い方の節に任せる
- 外部のリポジトリやサービスとの関係の図。リポジトリ内のモジュール間の依存だけを描く
- 目次の並び順を `.repowiki/` で設定できるようにすること

## Capabilities

### New Capabilities

- `product-overview`: 出力のトップページであるプロダクト概要の中身を扱う

### Modified Capabilities

- `generation-cache`: プロダクト概要のキャッシュキーを足す（`add-llm-summaries` で導入）

## Impact

- 新設ファイル:
  - `internal/render/overview.go`（目次、モジュールの一覧、依存の図、リファレンスの入口）と `internal/render/overview_test.go`
  - `internal/summarize/overview.go`（目的と入口の説明の呼び出し）
- 更新ファイル:
  - `internal/render/site.go`（ほかのページを組み立てた後に `index.md` を組み立てる。目次の材料になるページの一覧を渡す）
  - `internal/render/layout.go`（`index.md` のパス）
  - `cmd/repowiki/llm.go`（ほかの呼び出しの後にプロダクト概要の呼び出しを置く）
  - `README.md`（出力されるページに `index.md` を足す）
- golden の再生成:
  - `internal/render/testdata/golden/index.md`（`--no-llm` のプロダクト概要）を新設する
  - `internal/render/testdata/golden_llm/index.md`（偽の LLM の説明付き）を新設する
- 出力・設定の形の変更: wiki の直下に `index.md` が増える。`.repowiki/` の設定項目は増えない
- 後続 proposal への引き継ぎ:
  - 設計書を足す change は、目次の項目を `internal/render/overview.go` の一覧に足す
  - 目次の項目は、ページが作られたかどうかだけで決め、設計書ごとの条件を `overview.go` に持ち込まない
- 前提：`add-llm-summaries`（モジュール要約、実装済み）。
  `add-feature-reference` と各設計書の change があれば、その分だけ目次と入力が増える。なければ、ある分だけで組み立てる
