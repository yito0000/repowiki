# build-deploy-doc Specification

## Purpose
設計書「ビルドとデプロイ」のページの中身を定める。
CI のどのジョブがどの順に動き、何をきっかけに動くかを、構造グラフの事実から一枚で示す。

## Requirements

### Requirement: ビルドとデプロイのページ

CI のワークフローが一つ以上あれば、`design/build-deploy.md` を作り、ワークフローごとにトリガーとジョブの一覧を事実として書かなければならない（SHALL）。
CI のワークフローが一つもなければ、このページを作ってはならない（MUST NOT）。

#### Scenario: CI のないリポジトリ

- **WHEN** `.github/workflows/` を持たないリポジトリで生成する
- **THEN** `design/build-deploy.md` は作られない

#### Scenario: --no-llm で生成する

- **WHEN** ワークフローを二つ持つリポジトリで `generate --no-llm` を実行する
- **THEN** `design/build-deploy.md` に、二つのワークフローそれぞれのトリガーとジョブの一覧が載る

### Requirement: ジョブの依存の図

ワークフローごとに、ジョブとジョブの依存をフローチャートで描かなければならない（SHALL）。
図の各矢印は、構造グラフのジョブの依存の辺に対応しなければならない（SHALL）。

#### Scenario: 依存のあるジョブ

- **WHEN** `release` のジョブが `test` のジョブに依存する
- **THEN** 図には `test` から `release` への矢印が一本だけ描かれる
