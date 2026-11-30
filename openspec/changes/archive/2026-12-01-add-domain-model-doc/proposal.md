# Proposal

## Why

ドメインモデルは、コードの中の中心となる概念（型）とその関係を示す設計書である（[生成する文書](../../../docs/design/documents.md)）。
どの型がドメインの中心かは LLM の判断になる。
すべての型を渡すと判断がぶれやすく費用もかさむので、静的に候補を絞ってから選ばせる
（[LLM の使い方](../../../docs/design/llm.md)の「ドメインモデルの候補の絞り込み」）。
ここで選んだ型は、`add-usecase-and-business-logic-docs` のビジネスロジックの候補の起点にもなる。

## What Changes

- 型が別の型を参照する辺（フィールドの型、埋め込み、メソッドの引数と戻り値の型）を構造グラフに入れる
- 参照の多さ、メソッドの有無、テーブルとの対応で候補の型を絞り、HTTP ハンドラの入出力にしか現れない型を外す
- 候補から LLM にドメインの中心の型を選ばせ、`.repowiki/domain.yaml` に固定する
- `design/domain-model.md` を作る。型と参照関係のクラス図と、型ごとの説明を載せる
- クラス図の型の数が上限（`diagram_max_nodes`、既定 30）を超えたら、参照の多い順に上限まで載せ、残りを図の下に一覧で示す

## Non-goals

- 境界づけられたコンテキストや集約の境界の判定。型の一覧と参照関係までにする
- 型のフィールドの一覧の表（パッケージのページと pkg.go.dev が担う）
- テーブルとの対応をドメインモデルのページに書くこと（DB 設計のページに書き、リンクだけを置く）
- 生成コードの型と、テストファイルで定義された型の扱い（候補にしない）
- `--no-llm` でのページの生成。中心の型は LLM の判断なので作らない

## Capabilities

### New Capabilities

- `domain-model-doc`: ドメインの型の候補の絞り込み、選んだ型の固定、設計書「ドメインモデル」のページの中身を扱う

### Modified Capabilities

- `go-analysis`: 型が別の型を参照する辺を足す（`add-go-structure-graph` で導入）

## Impact

- 新設ファイル:
  - `internal/analyze/golang/typerefs.go`（型の参照の辺）と `internal/analyze/golang/typerefs_test.go`、`internal/analyze/golang/testdata/typerefs/`
  - `internal/designdoc/domain.go`（候補の絞り込みとドメインモデルのページ）と `internal/designdoc/domain_test.go`
  - `internal/summarize/domain.go`（中心の型の選択と型ごとの説明の呼び出し）
- 更新ファイル:
  - `internal/graph/graph.go`、`internal/graph/data.go`（辺の種類 `type-ref` と、フィールド、埋め込み、シグネチャの別の属性）
  - `internal/analyze/golang/analyze.go`（型の参照の辺を張る処理を呼ぶ）
  - `cmd/repowiki/llm.go`（`domain.yaml` の読み書きと呼び出し）、`cmd/repowiki/main.go`（`domain.yaml` を解析の前に読み、`--frozen` で書き換えない）
  - `internal/render/site.go`（`domain-model.md` を足す）
  - `README.md`（`domain.yaml` の説明と出力されるページ）
- golden の再生成:
  - `internal/designdoc/testdata/domain-model.md` を新設する
  - `internal/render/testdata/golden` と `golden_llm` の `.evidence.json` は、型の参照の辺が根拠に使われないので変わらない
- 出力・設定の形の変更:
  - wiki に `design/domain-model.md` が増える
  - `.repowiki/domain.yaml`（単位の一覧の形。キーは `domain`、members は型のノードだけ）を新たに書き出す
- 後続 proposal への引き継ぎ:
  - `domain.yaml` の型は `add-usecase-and-business-logic-docs` がビジネスロジックの候補の起点に使う
  - 候補の絞り込みの規則は 4.2 の結果で見直し、変えた場合は spec を先に直す
- 前提：`add-architecture-design`（単位の一覧の仕組み）と `add-entrypoint-config-extraction`（ハンドラの入出力の判定）は実装済み。
  `add-db-design` があればテーブルとの対応（`maps-to` の辺）を候補の手がかりに使い、なければその条件を使わない
