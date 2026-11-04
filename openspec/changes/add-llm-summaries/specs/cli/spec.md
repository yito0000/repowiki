# Spec Delta

## ADDED Requirements

### Requirement: 呼び出しの失敗と終了コード

`generate` は、失敗が確定した LLM の呼び出しがあっても最後まで生成を続け、失敗した呼び出しの一覧をログに出して、0 以外の終了コードで終わらなければならない（SHALL）。

#### Scenario: 一つの要約が失敗する

- **WHEN** 生成の途中で一つのファイル要約の失敗が確定する
- **THEN** 残りのページは書き出され、失敗した要約がログに一覧で出て、終了コードは 1 になる

### Requirement: 並列度と利用者の設定のフラグ

`generate` は `--concurrency <数>` と `--user-settings` を受け付けなければならない（SHALL）。
`--concurrency` に 1 未満の値が渡された場合は、0 以外の終了コードで終わらなければならない（SHALL）。

#### Scenario: 並列度に 0 を渡す

- **WHEN** `--concurrency 0` を指定する
- **THEN** 値の範囲が標準エラーに出て、終了コードは 2 になる
