# Spec Delta

## ADDED Requirements

### Requirement: 呼び出しの失敗と終了コード

`generate` は、失敗が確定した LLM の呼び出しがあっても最後まで生成を続け、失敗した呼び出しの一覧をログに出して、0 以外の終了コードで終わらなければならない（SHALL）。

#### Scenario: 一つの要約が失敗する

- **WHEN** 生成の途中で一つのファイル要約の失敗が確定する
- **THEN** 残りのページは書き出され、失敗した要約がログに一覧で出て、終了コードは 1 になる

### Requirement: 利用上限で止まった回の出力

利用上限で止まった回は、`--out` のページと `.evidence.json` を書き出してはならず（MUST NOT）、済んだ呼び出しのキャッシュだけを残して、0 以外の終了コードで終わらなければならない（SHALL）。

#### Scenario: 前回のページが残る

- **WHEN** 前回の生成で作った `wiki/` がある状態で、利用上限で止まる生成を行う
- **THEN** `wiki/` のページと `.evidence.json` は前回のまま変わらず、終了コードは 3 になる

### Requirement: 利用上限のフラグ

`generate` は `--usage-limit <百分率>` と `--allow-credits` を受け付けなければならない（SHALL）。
`--usage-limit` に 1 から 100 の範囲外の値が渡された場合は、0 以外の終了コードで終わらなければならない（SHALL）。

#### Scenario: 範囲外の値

- **WHEN** `--usage-limit 150` を指定する
- **THEN** 値の範囲が標準エラーに出て、終了コードは 2 になる

### Requirement: 並列度と利用者の設定のフラグ

`generate` は `--concurrency <数>` と `--user-settings` を受け付けなければならない（SHALL）。
`--concurrency` に 1 未満の値が渡された場合は、0 以外の終了コードで終わらなければならない（SHALL）。

#### Scenario: 並列度に 0 を渡す

- **WHEN** `--concurrency 0` を指定する
- **THEN** 値の範囲が標準エラーに出て、終了コードは 2 になる
