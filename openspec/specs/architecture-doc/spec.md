# architecture-doc Specification

## Purpose
設計書「アーキテクチャ設計」のページの中身を定める。
層やコンポーネントの分け方と依存の向きを、パッケージの import グラフとモジュール間の依存を根拠に示す。

## Requirements

### Requirement: アーキテクチャ設計のページ

`design/architecture.md` を作り、コンポーネントの一覧と、コンポーネントごとに属するパッケージと役割の説明を書かなければならない（SHALL）。
コンポーネントの単位は `.repowiki/components.yaml` に従わなければならない（SHALL）。

#### Scenario: 三つのコンポーネント

- **WHEN** `components.yaml` に三つのコンポーネントがある
- **THEN** ページには三つのコンポーネントが title で載り、それぞれに属するパッケージへのリンクがある

### Requirement: コンポーネント間の依存の図

コンポーネント間の依存をフローチャートで描かなければならない（SHALL）。
コンポーネント A から B への矢印は、A に属するパッケージのいずれかが B に属するパッケージを import している場合に限り描かなければならない（SHALL）。

#### Scenario: 依存のないコンポーネント

- **WHEN** コンポーネント `cli` のどのパッケージも、コンポーネント `storage` のパッケージを import していない
- **THEN** 図に `cli` から `storage` への矢印は描かれない

### Requirement: 図のノード数の上限

パッケージの単位で描いた図のノードが上限を超えたら、コンポーネントの単位で描かなければならない（SHALL）。
`components.yaml` がまだない場合は、ディレクトリの階層を一段ずつ上げて畳み、上限以下になった段で描かなければならない（SHALL）。
上限の初期値は 30 とし、`.repowiki/config.yaml` で変えられなければならない（SHALL）。

#### Scenario: パッケージが多いリポジトリ

- **WHEN** パッケージが 80 あり、`components.yaml` に 8 つのコンポーネントがある
- **THEN** 図はコンポーネントの単位で 8 つのノードで描かれる

#### Scenario: components.yaml がない

- **WHEN** `--no-llm` で、パッケージが 80 あるリポジトリを生成する
- **THEN** 図はディレクトリの階層を上げて畳んだ単位で、30 以下のノードで描かれる

### Requirement: --no-llm でのページ

`--no-llm` の場合は、コンポーネントの束ねを行わず、ディレクトリの階層で畳んだ依存の図と、パッケージ間の import の一覧だけを書かなければならない（SHALL）。

#### Scenario: LLM を使わない

- **WHEN** `generate --no-llm` を実行する
- **THEN** `design/architecture.md` は依存の図と import の一覧だけで作られ、`components.yaml` は作られない
