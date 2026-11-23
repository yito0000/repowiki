# Spec Delta

## ADDED Requirements

### Requirement: html サブコマンド

`repowiki html <リポジトリのパス> --out <wiki の出力先> --dest <HTML の出力先>` は、生成済みの wiki から閲覧用の HTML を書き出さなければならない（SHALL）。
`--out` か `--dest` を省略した場合は、使い方を示して終了コード 2 で終わらなければならない（SHALL）。
wiki の出力先に `.evidence.json` がない場合は、`generate` の実行を求めて終了コード 1 で終わらなければならない（SHALL）。

#### Scenario: 生成直後に書き出す

- **WHEN** `repowiki generate ./repo --out wiki --no-llm` の直後に `repowiki html ./repo --out wiki --dest site` を実行する
- **THEN** `site/` に HTML が書き出され、終了コードは 0 になる

#### Scenario: HTML の出力先の指定がない

- **WHEN** `repowiki html ./repo --out wiki` を実行する
- **THEN** 使い方が標準エラーに出て、終了コードは 2 になる

#### Scenario: 生成していない出力先

- **WHEN** `.evidence.json` のないディレクトリを `--out` に指定して `repowiki html` を実行する
- **THEN** `generate` の実行を求める文言が標準エラーに出て、終了コードは 1 になる

### Requirement: html のソースの URL の指定

`html` は `--source-url <URL>` を受け付けなければならない（SHALL）。
`http://` か `https://` で始まらない値が渡された場合は、受け付ける値を示して終了コード 2 で終わらなければならない（SHALL）。

#### Scenario: 不正なソースの URL

- **WHEN** `repowiki html ./repo --out wiki --dest site --source-url github.com/o/r` を実行する
- **THEN** URL は `http://` か `https://` で始める必要があることが標準エラーに出て、終了コードは 2 になる

### Requirement: 使い方の一覧に html を載せる

引数なしで実行した場合と未知のサブコマンドの場合に示すサブコマンドの一覧には、`html` を含めなければならない（SHALL）。

#### Scenario: 引数なしで実行する

- **WHEN** `repowiki` を引数なしで実行する
- **THEN** 標準エラーのサブコマンドの一覧に `generate`、`check`、`html` が載る
