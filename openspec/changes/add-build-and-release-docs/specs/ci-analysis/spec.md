# Spec Delta

## ADDED Requirements

### Requirement: ステップからビルドの設定への辺

ステップの `run` のコマンドが `make <ターゲット>` を含めば、そのステップから Makefile のターゲットへの辺を入れなければならない（SHALL）。
`docker build`、`docker/build-push-action`、`goreleaser`、`goreleaser/goreleaser-action` を含めば、ステップから Dockerfile または GoReleaser の設定のノードへの辺を入れなければならない（SHALL）。

#### Scenario: make test を呼ぶステップ

- **WHEN** ステップの `run` が `make test` である
- **THEN** そのステップから Makefile の `test` のターゲットへの辺がある
