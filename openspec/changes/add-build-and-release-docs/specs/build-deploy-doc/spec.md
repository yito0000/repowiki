# Spec Delta

## ADDED Requirements

### Requirement: ビルドの手順

Makefile、Dockerfile、GoReleaser の設定があれば、ビルドとデプロイのページに、Makefile のターゲットと依存、Dockerfile のステージの構成と最終イメージの成果物、GoReleaser の対象と成果物と配布先を事実として書かなければならない（SHALL）。

#### Scenario: Dockerfile と GoReleaser がある

- **WHEN** マルチステージの Dockerfile と GoReleaser の設定がある
- **THEN** ページにステージの構成、最終イメージの成果物、GoReleaser の対象の OS と配布先が載る

### Requirement: ジョブと成果物の結び付き

CI のジョブごとに、そのジョブのステップが呼んでいる Makefile のターゲット、Docker のビルド、GoReleaser の実行を事実として結び、何を作りどこへ出すかを説明する段落を書かなければならない（SHALL）。
説明の段落は、ジョブ、ステップ、結んだターゲットのノードを根拠に持たなければならない（SHALL）。

#### Scenario: release のジョブ

- **WHEN** `release` のジョブのステップが `goreleaser release` を実行する
- **THEN** ページの `release` のジョブの項に、GoReleaser の成果物と配布先を説明する段落が、ジョブと GoReleaser の設定のノードを根拠に載る

#### Scenario: --no-llm

- **WHEN** `generate --no-llm` を実行する
- **THEN** ジョブとターゲットの結び付きは事実の一覧として載り、説明の段落は載らない
