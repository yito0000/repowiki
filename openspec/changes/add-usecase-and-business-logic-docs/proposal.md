# Proposal

## Why

ユースケースは利用者から見た操作の単位で、入口から呼び出しグラフを辿って書ける。
ビジネスロジックはその途中で適用される規則で、複数のユースケースから共有されることがある（[生成する文書](../../../docs/design/documents.md)）。
両者を分けて書くには、入口のノード（`add-entrypoint-config-extraction`）、呼び出しグラフ（`add-architecture-design`）、ドメインの型（`add-domain-model-doc`）がそろっている必要がある。
roadmap の七番めの項目のうち、LLM の判断の比重が大きいものにあたる。

## What Changes

- 入口（`main`、HTTP のエンドポイント、CLI のサブコマンド、gRPC のメソッド）ごとに、呼び出しグラフを辿ってユースケースを組み立てる
- `design/usecases.md` を作る。ユースケースごとに処理の流れの説明と、入口からの呼び出しのシーケンス図を載せる
- シーケンス図は、候補の辺を点線で描き、外部パッケージの関数は呼び出しの矢印一つで止め、呼び出しの深さの上限（初期値 5）で「以下省略」として止める
- ドメインの型のメソッドと、それを引数に取る関数のうち、条件分岐やエラーを返す検証を持つものをビジネスロジックの候補にし、LLM に規則を選ばせる
- `design/business-logic.md` を作る。規則ごとに内容、根拠の関数、その規則を通るユースケースを載せる

## Capabilities

### New Capabilities

- `usecase-doc`: 入口からの呼び出しの流れを、設計書「ユースケース」として示す
- `business-logic-doc`: ユースケースの途中で適用される規則と不変条件を、設計書「ビジネスロジック」として示す

### Modified Capabilities

なし

## Impact

- `internal/designdoc`：ユースケースとビジネスロジックを足す
- 前提：`add-entrypoint-config-extraction`、`add-architecture-design`、`add-domain-model-doc`
