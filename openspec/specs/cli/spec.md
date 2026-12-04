# cli Specification

## Purpose

repowiki のコマンドラインの入口を定める。
手元と CI で同じ一つのコマンドとして動き、終了コードで成否を伝える。

## Requirements

### Requirement: generate サブコマンド

`repowiki generate <リポジトリのパス> --out <出力先>` は、リポジトリを解析してページを出力先に書き出さなければならない（SHALL）。
`--out` を省略した場合は、使い方を示して 0 以外の終了コードで終わらなければならない（SHALL）。

#### Scenario: 出力先を指定して生成する

- **WHEN** `repowiki generate ./repo --out wiki/ --no-llm` を実行する
- **THEN** `wiki/` にページと `.evidence.json` が書き出され、終了コードは 0 になる

#### Scenario: 出力先の指定がない

- **WHEN** `repowiki generate ./repo` を実行する
- **THEN** 使い方が標準エラーに出て、終了コードは 2 になる

### Requirement: --no-llm

`generate` に `--no-llm` を付けた場合、LLM を一度も呼ばずに、構造グラフの事実だけで書けるページとブロックを書き出さなければならない（SHALL）。

#### Scenario: Claude Code がない環境

- **WHEN** `claude` コマンドがない環境で `repowiki generate ./repo --out wiki/ --no-llm` を実行する
- **THEN** 生成は成功し、モジュールとパッケージのページが事実のブロックだけで書き出される

### Requirement: ビルド構成と pkg.go.dev の指定

`generate` は `--goos`、`--goarch`、`--pkgsite=auto|always|never|<URL>` を受け付けなければならない（SHALL）。
不正な値が渡された場合は、受け付ける値を示して 0 以外の終了コードで終わらなければならない（SHALL）。

#### Scenario: 不正な pkgsite の値

- **WHEN** `--pkgsite=sometimes` を指定する
- **THEN** 受け付ける値が標準エラーに出て、終了コードは 2 になる

### Requirement: 未知のサブコマンド

未知のサブコマンドが渡された場合は、利用できるサブコマンドを示して 0 以外の終了コードで終わらなければならない（SHALL）。

#### Scenario: 綴りを誤ったサブコマンド

- **WHEN** `repowiki genrate ./repo` を実行する
- **THEN** 利用できるサブコマンドの一覧が標準エラーに出て、終了コードは 2 になる

### Requirement: check サブコマンド

`repowiki check <リポジトリのパス> --out <出力先>` は、出力先の生成済みの文書を、リポジトリの現在の内容に照らして検査しなければならない（SHALL）。
`check` は `--goos`、`--goarch` を受け付け、`.repowiki/config.yaml` の指定を `generate` と同じ規則で使わなければならない（SHALL）。

#### Scenario: 生成直後に検査する

- **WHEN** `repowiki generate ./repo --out wiki/` の直後に `repowiki check ./repo --out wiki/` を実行する
- **THEN** 報告は一件も出ず、終了コードは 0 になる

### Requirement: 呼び出しの失敗と終了コード

`generate` は、失敗が確定した LLM の呼び出しがあっても最後まで生成を続け、失敗した呼び出しの一覧をログに出して、ページを書き出した後に終了コード 4 で終わらなければならない（SHALL）。
終了コード 1 は、ページを書き出さずに終わった失敗（認証の失敗、解析の失敗、出力先への書き込みの失敗など）にだけ使わなければならない（SHALL）。

#### Scenario: 一つの要約が失敗する

- **WHEN** 生成の途中で一つのファイル要約の失敗が確定する
- **THEN** 残りのページは書き出され、失敗した要約がログに一覧で出て、終了コードは 4 になる

#### Scenario: 認証に失敗する

- **WHEN** ログインの期限が切れた状態で LLM を使う生成を行う
- **THEN** ページは書き出されず、終了コードは 1 になる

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

### Requirement: 呼び出しグラフと固定のフラグ

`generate` は `--callgraph=vta|cha` と `--frozen` を受け付けなければならない（SHALL）。
`--callgraph` にほかの値が渡された場合は、受け付ける値を示して 0 以外の終了コードで終わらなければならない（SHALL）。

#### Scenario: RTA を指定する

- **WHEN** `--callgraph=rta` を指定する
- **THEN** 受け付ける値 `vta` と `cha` が標準エラーに出て、終了コードは 2 になる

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

### Requirement: --with-coverage

`generate` は `--with-coverage` を受け付け、指定された場合に限り解析対象のテストを実行しなければならない（SHALL）。
テストの実行が失敗した場合は、カバレッジを載せずに警告を出し、生成を続けなければならない（SHALL）。

#### Scenario: テストが失敗する

- **WHEN** `--with-coverage` を指定し、解析対象のテストの一つが失敗する
- **THEN** 警告が出て、カバレッジの数値は載らず、ほかのページは生成される

### Requirement: --dry-run

`generate` は `--dry-run` を受け付けなければならない（SHALL）。
`--dry-run` を付けた場合は、リポジトリを解析し、キャッシュにない呼び出しの数とその入力のトークン数、段階ごとの呼び出しの数の上限をログに出して、
LLM を一度も呼ばずに終了コード 0 で終わらなければならない（SHALL）。
`--dry-run` では、`--out` の下と `.repowiki/` の下のどのファイルも作ったり書き換えたりしてはならない（MUST NOT）。
`--dry-run` と `--no-llm` を同時に指定した場合は、両立しないことを示して終了コード 2 で終わらなければならない（SHALL）。

#### Scenario: 初回の見積もり

- **WHEN** `.repowiki/` のないリポジトリで `repowiki generate ./repo --out wiki --dry-run` を実行する
- **THEN** キャッシュにない呼び出しの数がログに出て、終了コードは 0 になり、`wiki/` と `.repowiki/` は作られない

#### Scenario: キャッシュがそろった後の見積もり

- **WHEN** 一度生成を終えたリポジトリを変えずに、`--dry-run` を付けて実行する
- **THEN** キャッシュにない呼び出しの数として 0 がログに出る

#### Scenario: --no-llm と同時に指定する

- **WHEN** `--dry-run` と `--no-llm` を同時に指定する
- **THEN** 両立しないことが標準エラーに出て、終了コードは 2 になる
