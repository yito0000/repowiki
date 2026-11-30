# Proposal

## Why

ユースケースは利用者から見た操作の単位で、入口から呼び出しグラフを辿って書ける。
ビジネスロジックはその途中で適用される規則で、複数のユースケースから共有されることがある（[生成する文書](../../../docs/design/documents.md)）。
両者を分けて書くには、入口のノード（`add-entrypoint-config-extraction`）、呼び出しグラフ（`add-architecture-design`）、
ドメインの型（`add-domain-model-doc`）がそろっている必要がある。
roadmap の七番めの項目のうち、LLM の判断の比重が大きいものにあたる。

## What Changes

- 入口（`main`、HTTP のエンドポイント、CLI のサブコマンド、gRPC のメソッド）ごとに、呼び出しグラフを辿ってユースケースを組み立てる
- `design/usecases.md` を作る。ユースケースごとに処理の流れの説明と、入口からの呼び出しのシーケンス図を載せる
- シーケンス図は、候補の辺を点線で描き、外部パッケージの関数は呼び出しの矢印一つで止める。
  呼び出しの深さの上限（`.repowiki/config.yaml` の `sequence_max_depth`、既定 5）で「以下省略」として止める
- ドメインの型のメソッドと、それを引数に取る関数のうち、条件分岐やエラーを返す検証を持つものをビジネスロジックの候補にし、LLM に規則を選ばせる
- `design/business-logic.md` を作る。規則ごとに内容、根拠の関数、その規則を通るユースケースを載せる

## Non-goals

- 実行時のトレースや、テストの実行で得た呼び出しの記録を使うこと。静的な呼び出しグラフだけを使う
- 候補の辺の先のどの実装が呼ばれるかを断定すること
- ユースケースを利用者の目的の単位（複数の入口をまとめたもの）に束ねること。入口ごとに一つとする
- 規則の一覧を `.repowiki/` に固定すること。規則は候補の関数から毎回選ばせ、キャッシュで安定させる
- ユースケースをページごとに分けること。一つのページに収まらなくなったら別の change で分け方を決める

## Capabilities

### New Capabilities

- `usecase-doc`: 入口からの呼び出しの流れを、設計書「ユースケース」として示す
- `business-logic-doc`: ユースケースの途中で適用される規則と不変条件を、設計書「ビジネスロジック」として示す

### Modified Capabilities

なし

## Impact

- 新設ファイル:
  - `internal/designdoc/usecase.go`（起点の決め方、呼び出しの辿り方、シーケンス図、ページ）と `internal/designdoc/usecase_test.go`
  - `internal/designdoc/businesslogic.go`（規則の候補、到達するユースケース、ページ）と `internal/designdoc/businesslogic_test.go`
  - `internal/designdoc/testdata/usecase/`（8 段の呼び出し、実装が二つあるインターフェース）
  - `internal/summarize/usecase.go`（流れの説明と規則の選択の呼び出し）
- 更新ファイル:
  - `internal/render/mermaid/mermaid.go`（`sequenceDiagram` の描画と点線の矢印）
  - `internal/config/config.go`（`sequence_max_depth`、既定 5）
  - `cmd/repowiki/llm.go`（説明と選択の呼び出し）、`internal/render/site.go`（二つのページを足す）
  - `README.md`（設定の例と出力されるページ）
- golden の再生成:
  - `internal/designdoc/testdata/usecases.md`、`internal/designdoc/testdata/business-logic.md` を新設する
  - `internal/summarize/testdata/usecase_prompt.golden` を新設する（流れの説明のプロンプト）
- 出力・設定の形の変更:
  - wiki に `design/usecases.md` と `design/business-logic.md` が増える
  - `.repowiki/config.yaml` に `sequence_max_depth` が増える
- 後続 proposal への引き継ぎ:
  - 深さの上限 5 は 3.1 の結果で見直し、変えた場合は `internal/config/config.go` の既定値と `docs/design/roadmap.md` を更新する
  - `add-product-overview` は、二つのページが作られた場合に目次へ載せる
- 前提：`add-entrypoint-config-extraction`、`add-architecture-design`（実装済み）、`add-domain-model-doc`
