# Spec Delta

## ADDED Requirements

### Requirement: check サブコマンド

`repowiki check <リポジトリのパス> --out <出力先>` は、出力先の生成済みの文書を、リポジトリの現在の内容に照らして検査しなければならない（SHALL）。
`check` は `--goos`、`--goarch` を受け付け、`.repowiki/config.yaml` の指定を `generate` と同じ規則で使わなければならない（SHALL）。

#### Scenario: 生成直後に検査する

- **WHEN** `repowiki generate ./repo --out wiki/` の直後に `repowiki check ./repo --out wiki/` を実行する
- **THEN** 報告は一件も出ず、終了コードは 0 になる
