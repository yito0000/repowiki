# Proposal

## Why

ドメインモデルは、コードの中の中心となる概念（型）とその関係を示す設計書である（[生成する文書](../../../docs/design/documents.md)）。
どの型がドメインの中心かは LLM の判断になるが、すべての型を渡すと判断がぶれやすく費用もかさむので、静的に候補を絞ってから選ばせる（[LLM の使い方](../../../docs/design/llm.md)の「ドメインモデルの候補の絞り込み」）。
ここで選んだ型は、`add-usecase-and-business-logic-docs` のビジネスロジックの候補の起点にもなる。

## What Changes

- 型が別の型を参照する辺（フィールドの型、メソッドの引数と戻り値の型）を構造グラフに入れる
- 参照の多さ、メソッドの有無、テーブルとの対応で候補の型を絞り、HTTP ハンドラの入出力にしか現れない型を外す
- 候補から LLM にドメインの中心の型を選ばせ、`.repowiki/domain.yaml` に固定する
- `design/domain-model.md` を作る。型と参照関係のクラス図と、型ごとの説明を載せる
- クラス図の型の数が上限を超えたら、参照の多い順に上限まで載せ、残りを図の下に一覧で示す

## Capabilities

### New Capabilities

- `domain-model-doc`: ドメインの型の候補の絞り込み、選んだ型の固定、設計書「ドメインモデル」のページの中身を扱う

### Modified Capabilities

- `go-analysis`: 型が別の型を参照する辺を足す（`add-go-structure-graph` で導入）

## Impact

- `internal/analyze/golang`：型の参照の辺を足す
- `internal/designdoc`：ドメインモデルを足す
- 解析対象のリポジトリへの書き込み：`.repowiki/domain.yaml`
- 前提：`add-architecture-design`（単位の一覧の仕組み）、`add-entrypoint-config-extraction`（ハンドラの入出力の判定）。`add-db-design` があればテーブルとの対応を候補の手がかりに使う
