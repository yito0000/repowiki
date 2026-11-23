# ci-analysis Specification

## Purpose
CI の定義ファイルを読み、ワークフロー、ジョブ、ステップ、ジョブの依存、トリガーを構造グラフに入れる。
CI の種類に共通の形で持ち、対応する CI を足すときは変換部分だけを書けば済むようにする。

## Requirements

### Requirement: GitHub Actions のワークフローを読む

解析器は `.github/workflows/` 配下の `.yml` と `.yaml` を読み、ワークフロー、ジョブ、ステップのノードと、それらの `contains` の辺を構造グラフに入れなければならない（SHALL）。
ジョブの ID は `<ワークフローのファイルのパス>#jobs.<ジョブ ID>` としなければならない（SHALL）。

#### Scenario: テストとリリースのジョブ

- **WHEN** `.github/workflows/ci.yml` に `test` と `release` のジョブがある
- **THEN** グラフに `.github/workflows/ci.yml#jobs.test` と `.github/workflows/ci.yml#jobs.release` のジョブのノードがあり、ワークフローのノードから `contains` の辺で結ばれている

### Requirement: ジョブの依存

ジョブの `needs` を、依存するジョブから依存されるジョブへの辺として入れなければならない（SHALL）。
`needs` が存在しないジョブを指す場合は、警告を出して辺を作ってはならない（MUST NOT）。

#### Scenario: release が test に依存する

- **WHEN** `release` のジョブに `needs: [test]` がある
- **THEN** `release` のジョブから `test` のジョブへの依存の辺がある

### Requirement: トリガー

ワークフローの `on` に書かれたイベントと、その絞り込み（ブランチ、タグ、パスのパターン）を、ワークフローのノードの属性として持たなければならない（SHALL）。
絞り込みのパターンは書かれた文字列のまま持ち、展開してはならない（MUST NOT）。

#### Scenario: タグの push で動くワークフロー

- **WHEN** ワークフローに `on: push: tags: ['v*']` がある
- **THEN** ワークフローのノードの属性に、イベント `push` とタグのパターン `v*` が入る

### Requirement: ステップの中身

ステップのノードは、`uses` の参照（アクションと版）または `run` のコマンドを属性に持たなければならない（SHALL）。

#### Scenario: setup-go を使うステップ

- **WHEN** ステップに `uses: actions/setup-go@v5` がある
- **THEN** ステップのノードの属性に `actions/setup-go` と `v5` が入る

### Requirement: 読めない定義ファイル

YAML として読めないワークフローのファイルは、ファイルを示して警告し、ほかのファイルの解析は続けなければならない（SHALL）。

#### Scenario: 壊れたワークフロー

- **WHEN** `.github/workflows/broken.yml` が YAML として不正である
- **THEN** `broken.yml` を示す警告が出て、ほかのワークフローはグラフに入る

### Requirement: ステップからビルドの設定への辺

ステップの `run` のコマンドが `make <ターゲット>` を含めば、そのステップから Makefile のターゲットへの辺を入れなければならない（SHALL）。
`docker build`、`docker/build-push-action`、`goreleaser`、`goreleaser/goreleaser-action` を含めば、ステップから Dockerfile または GoReleaser の設定のノードへの辺を入れなければならない（SHALL）。

#### Scenario: make test を呼ぶステップ

- **WHEN** ステップの `run` が `make test` である
- **THEN** そのステップから Makefile の `test` のターゲットへの辺がある
