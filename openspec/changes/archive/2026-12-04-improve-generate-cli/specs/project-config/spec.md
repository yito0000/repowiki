# Spec Delta

## ADDED Requirements

### Requirement: 呼び出しグラフ、並列度、利用上限の設定

`.repowiki/config.yaml` の `callgraph`（`vta` か `cha`）、`concurrency`（1 以上の整数）、`usage_limit`（1 から 100 の整数）を、
対応するフラグ `--callgraph`、`--concurrency`、`--usage-limit` の既定値として使わなければならない（SHALL）。
フラグを指定した場合は、フラグの値を使わなければならない（SHALL）。
範囲外の値や受け付けない値が書かれている場合は、ファイルと項目名と受け付ける値を示して終了コード 2 で終わらなければならない（SHALL）。

#### Scenario: 設定ファイルで呼び出しグラフを固定する

- **WHEN** `.repowiki/config.yaml` に `callgraph: cha` と書かれ、`--callgraph` を指定せずに生成する
- **THEN** CHA で呼び出しグラフが作られる

#### Scenario: フラグで並列度を上書きする

- **WHEN** `.repowiki/config.yaml` に `concurrency: 8` と書かれ、`--concurrency 2` を指定して生成する
- **THEN** 同時に動かす呼び出しの数は 2 になる

#### Scenario: 範囲外の利用上限

- **WHEN** `.repowiki/config.yaml` に `usage_limit: 150` と書かれている
- **THEN** ファイルと `usage_limit` と範囲が標準エラーに出て、終了コードは 2 になる

### Requirement: 従量課金の許可は設定ファイルに書けない

`.repowiki/config.yaml` に `allow_credits` が書かれていても、従量課金に進んではならない（MUST NOT）。
その場合は、設定ファイルでは許可できず `--allow-credits` を使う必要があることを警告し、生成は続けなければならない（SHALL）。

#### Scenario: 設定ファイルで従量課金を許可しようとする

- **WHEN** `.repowiki/config.yaml` に `allow_credits: true` と書かれ、`--allow-credits` を指定せずに生成する
- **THEN** `--allow-credits` を使うよう警告が出て、使用率が `--usage-limit` に達した時点で止まる
