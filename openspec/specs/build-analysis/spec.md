# build-analysis Specification

## Purpose
ビルドの手順を表す設定ファイル（Makefile、Dockerfile、GoReleaser）を読み、構造グラフに入れる。
CI のジョブが何を作り、どこへ出すかを結ぶための事実を用意する。

## Requirements

### Requirement: Makefile のターゲット

リポジトリのルートとサブディレクトリの `Makefile` のターゲットをノードにし、前提のターゲットへの依存の辺と、レシピのコマンドを属性に持たせなければならない（SHALL）。
変数の展開や `include` の中身は追ってはならず、書かれた文字列のまま持たなければならない（SHALL）。

#### Scenario: build が generate に依存する

- **WHEN** `Makefile` に `build: generate` と `generate:` のターゲットがある
- **THEN** `build` のターゲットから `generate` のターゲットへの依存の辺がある

### Requirement: Dockerfile のステージ

`Dockerfile` のステージ（`FROM ... AS <名前>`）をノードにし、ベースイメージ、`COPY --from` で別のステージから取り込む辺、最終ステージに含まれる成果物のパスを属性に持たせなければならない（SHALL）。

#### Scenario: マルチステージビルド

- **WHEN** `build` のステージで `go build -o /app` を実行し、最終ステージで `COPY --from=build /app /app` を行う
- **THEN** 最終ステージから `build` のステージへの取り込みの辺があり、最終ステージは成果物 `/app` を属性に持つ

### Requirement: GoReleaser の設定

`.goreleaser.yaml`（`.goreleaser.yml` を含む）があれば、ビルドの対象の OS とアーキテクチャ、成果物の形式、配布先（GitHub Releases、コンテナレジストリ、Homebrew の tap など）を属性に持つノードにしなければならない（SHALL）。

#### Scenario: 三つの OS に配る

- **WHEN** GoReleaser の設定の `goos` に `linux`、`darwin`、`windows` があり、`archives` と `brews` がある
- **THEN** GoReleaser のノードは三つの OS、アーカイブの形式、Homebrew の tap への配布を属性に持つ
