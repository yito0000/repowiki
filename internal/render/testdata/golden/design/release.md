# 構成管理とリリース

ブランチの運用、リリースの手順、バージョニングを、CI の定義、git のタグ、リリースの設定から読み取れる事実と、リポジトリ内の文書の記載に分けて示す。ブランチ戦略の名前と手作業の手順は、文書に書かれている場合だけ載せる。

## ブランチの運用

| ワークフロー | イベント | ブランチ | デプロイするジョブ |
| --- | --- | --- | --- |
| [CI](../../.github/workflows/ci.yml) | `push` | `main` | `release`（`production`） |

## リリースの手順

| ワークフロー | きっかけ | リリースを行うステップ |
| --- | --- | --- |
| [Release](../../.github/workflows/release.yml) | `push` のタグ `v*` | ジョブ `goreleaser` の `goreleaser/goreleaser-action` |

- GoReleaser の設定 [`.goreleaser.yaml`](../../.goreleaser.yaml) がリリースの成果物を作る（詳細は[ビルドとデプロイ](build-deploy.md)）

## バージョニング

クローンにタグが一つもないため、タグの形式を判定できなかった。浅いクローン（`actions/checkout` の既定）ではタグが取得されないので、`fetch-depth: 0` で取得してから生成するとタグの形式が載る。

- モジュール `example.com/mod` のパスはメジャーバージョンの接尾辞（`/v2` など）を持たない

- モジュール `example.com/mod/tools` のパスはメジャーバージョンの接尾辞（`/v2` など）を持たない
