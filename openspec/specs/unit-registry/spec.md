# unit-registry Specification

## Purpose
LLM が束ねて決めた単位（機能、コンポーネント、ドメインの型）を `.repowiki/` の YAML に固定し、次回以降の入力にする。
単位とページの URL を実行のたびに揺らさず、人が束ね方を直す手段にもする。

## Requirements

### Requirement: 単位の一覧の形

単位の一覧のファイルは、各単位を slug、title、members の組で持ち、どの単位にも入れないノードを `excluded` に持たなければならない（SHALL）。
slug は ASCII の文字に限り、ページの URL は slug から作らなければならない（SHALL）。

#### Scenario: 表示名を書き換える

- **WHEN** 利用者が `components.yaml` のある単位の `title` を書き換えて生成する
- **THEN** その単位の表示名は変わり、slug から作るページの URL とアンカーは変わらない

### Requirement: 初回の束ね

単位の一覧のファイルがなければ、LLM に対象のノードを束ねさせ、結果をファイルに書き出さなければならない（SHALL）。

#### Scenario: components.yaml がない

- **WHEN** `.repowiki/components.yaml` のないリポジトリで `--frozen` なしの生成を行う
- **THEN** LLM がパッケージをコンポーネントへ束ね、`.repowiki/components.yaml` が書き出される

### Requirement: 二回目以降の束ね

単位の一覧のファイルがあれば、その内容を固定の入力にし、どの単位にも `excluded` にも属さない新しいノードだけを LLM に渡して、既存の単位への振り分けか新しい単位の作成をさせ、結果をファイルに追記しなければならない（SHALL）。
既存の単位の members を LLM に組み替えさせてはならない（MUST NOT）。

#### Scenario: パッケージを一つ足す

- **WHEN** `components.yaml` がある状態でパッケージを一つ足して生成する
- **THEN** LLM には新しいパッケージだけが渡され、既存の単位の members は変わらない

### Requirement: 利用者の書き換え

利用者が書き換えた単位の一覧は、そのまま次回の入力にしなければならない（SHALL）。

#### Scenario: パッケージを別のコンポーネントに移す

- **WHEN** 利用者が `components.yaml` で、あるパッケージを別のコンポーネントの members に移す
- **THEN** 次の生成では、そのパッケージは移した先のコンポーネントとして扱われる

### Requirement: 消えたノードの警告

単位の一覧に書かれたノード ID がグラフに存在しなければ、ファイルと ID を示して警告し、一覧からは自動で消してはならない（MUST NOT）。

#### Scenario: パッケージを移動する

- **WHEN** `components.yaml` の members にある `example.com/mod/old` のパッケージを `example.com/mod/new` に移動する
- **THEN** `example.com/mod/old` が見つからないことが警告され、`components.yaml` からは消えない

### Requirement: --frozen

`--frozen` を指定した場合は、単位の一覧のファイルと `.repowiki/pages.yaml` を書き換えてはならない（MUST NOT）。
どの単位にも属さない新しいノードは LLM に振り分けさせず、slug `unsorted` の「未分類」として扱い、警告を出さなければならない（SHALL）。
ページを分ける条件を新たに満たしても、記録にある分け方のまま書き、警告を出さなければならない（SHALL）。
これらの警告だけであれば、終了コードは 0 としなければならない（SHALL）。

#### Scenario: CI でパッケージが増えている

- **WHEN** `components.yaml` にないパッケージがある状態で `generate --frozen` を実行する
- **THEN** `components.yaml` は変わらず、そのパッケージは未分類として出力され、警告が出て、終了コードは 0 になる

#### Scenario: CI でファイルが閾値を超える

- **WHEN** `pages.yaml` に記録のないファイルが閾値を超えた状態で `generate --frozen` を実行する
- **THEN** そのファイルは独立したページにならず、警告が出る

### Requirement: 予約した slug

slug `index` と `unsorted` は、利用者や LLM が単位に使ってはならない（MUST NOT）。
一覧にこれらの slug があれば、ファイルと slug を示して 0 以外の終了コードで終わらなければならない（SHALL）。

#### Scenario: index という slug を書く

- **WHEN** 利用者が `components.yaml` に slug `index` の単位を書く
- **THEN** 生成は始まらず、予約した slug であることを示すエラーで終わる
