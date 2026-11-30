# business-logic-doc Specification

## Purpose
ユースケースの中で適用される規則や不変条件を、設計書「ビジネスロジック」として示す。
規則は複数のユースケースから共有されうるので、ユースケースとは別のページにまとめる。

## Requirements

### Requirement: 規則の候補

ビジネスロジックの候補は、ドメインの型のメソッドと、ドメインの型を引数に取る関数のうち、条件分岐か、エラーを返す検証を持つものとしなければならない（SHALL）。
LLM には候補の関数のソースだけを渡して規則を選ばせなければならない（SHALL）。

#### Scenario: 注文の検証

- **WHEN** ドメインの型 `Order` のメソッド `Validate` が、明細が空ならエラーを返す
- **THEN** `Order.Validate` は規則の候補に入る

#### Scenario: 分岐のないメソッド

- **WHEN** `Order` のメソッド `ID` がフィールドを返すだけである
- **THEN** `Order.ID` は規則の候補に入らない

### Requirement: ビジネスロジックのページ

規則が一つ以上選ばれれば `design/business-logic.md` を作り、規則ごとに内容の説明と根拠の関数を書かなければならない（SHALL）。
`--no-llm` の場合と、ドメインの型がない場合は、このページを作ってはならない（MUST NOT）。

#### Scenario: ドメインの型がない

- **WHEN** `domain.yaml` にドメインの型が一つもない
- **THEN** `design/business-logic.md` は作られない

### Requirement: 規則を通るユースケース

規則ごとに、その根拠の関数に呼び出しグラフで到達するユースケースの一覧を事実として書き、ユースケースのページへのリンクを置かなければならない（SHALL）。
到達が候補の辺を経由する場合は、そのことを示さなければならない（SHALL）。

#### Scenario: 二つのユースケースから使われる検証

- **WHEN** `POST /orders` と `PUT /orders/{id}` のどちらからも `Order.Validate` に到達する
- **THEN** `Order.Validate` の規則に、二つのユースケースへのリンクが載る
