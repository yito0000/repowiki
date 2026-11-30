# domain-model-doc Specification

## Purpose
ドメインの中心となる型を選び、その型と関係を設計書「ドメインモデル」として示す。
候補を静的に絞ってから LLM に選ばせ、選んだ結果を固定して図と URL を安定させる。

## Requirements

### Requirement: 候補の型の絞り込み

ドメインの型の候補は、リポジトリ内の型のうち、多くのパッケージから参照されている型、メソッドを持つ型、テーブルと対応づいた型のいずれかに当たるものとしなければならない（SHALL）。
HTTP ハンドラの引数や戻り値、またはハンドラの中でのリクエストの読み取りとレスポンスの書き出しにしか現れない型は、候補から外さなければならない（SHALL）。
生成コードの型と、テストファイルで定義された型は、候補にしてはならない（MUST NOT）。

#### Scenario: リクエストのための型

- **WHEN** 型 `createOrderRequest` がハンドラの中でリクエストの本文の読み取りにだけ使われている
- **THEN** `createOrderRequest` は候補に入らない

#### Scenario: テーブルと対応する型

- **WHEN** 型 `Order` が `orders` のテーブルと対応づいている
- **THEN** `Order` は候補に入る

### Requirement: ドメインの型の選択と固定

LLM には候補の型だけを渡して中心の型を選ばせ、結果を `.repowiki/domain.yaml` に単位の一覧の形で固定しなければならない（SHALL）。
members に入れてよいのは型のノードに限らなければならない（SHALL）。

#### Scenario: 関数の ID を書く

- **WHEN** 利用者が `domain.yaml` の members に関数の ID を書く
- **THEN** 関数は型ではないことが警告され、その ID はドメインの型として扱われない

### Requirement: ドメインモデルのページ

`domain.yaml` にドメインの型が一つ以上あれば `design/domain-model.md` を作り、型ごとの説明を書かなければならない（SHALL）。
`--no-llm` の場合と、ドメインの型が一つもない場合は、このページを作ってはならない（MUST NOT）。

#### Scenario: ライブラリで中心の型がない

- **WHEN** LLM が候補からドメインの型を一つも選ばない
- **THEN** `design/domain-model.md` は作られない

### Requirement: クラス図

ドメインの型と、それらの型のあいだの参照の辺をクラス図で描かなければならない（SHALL）。
図の型の数が上限を超えたら、参照の多い順に上限まで載せ、残りの型は図の下に一覧で示さなければならない（SHALL）。
上限の初期値は 30 としなければならない（SHALL）。

#### Scenario: Order が Customer を参照する

- **WHEN** ドメインの型 `Order` のフィールドの型が、ドメインの型 `Customer` である
- **THEN** クラス図に `Order` から `Customer` への関係が描かれる

### Requirement: テーブルとの対応はドメインモデルに書かない

ドメインの型と対応するテーブルの関係は、ドメインモデルのページではなく、DB 設計のページのテーブルごとの「対応する型」に書かなければならない（SHALL）。
ドメインモデルのページからは、DB 設計のページへのリンクだけを置かなければならない（SHALL）。

#### Scenario: Order と orders

- **WHEN** ドメインの型 `Order` が `orders` のテーブルと対応づいている
- **THEN** ドメインモデルのページの `Order` の項には、DB 設計のページの `orders` へのリンクだけが置かれる
