# project-config Specification

## Purpose

解析対象のリポジトリに置く `.repowiki/config.yaml` を読み、生成の設定をリポジトリと一緒に管理できるようにする。
同じコミットから手元と CI で同じ文書ができるように、設定の出どころを限る。

## Requirements

### Requirement: 設定ファイルの読み取り

repowiki は、解析対象のリポジトリの `.repowiki/config.yaml` があれば読み、`goos`、`goarch`、`pkgsite` の指定を使わなければならない（SHALL）。
ファイルがなければ既定値で動かなければならない（SHALL）。

#### Scenario: 設定ファイルでビルド構成を変える

- **WHEN** `.repowiki/config.yaml` に `goos: windows` と書かれ、コマンドラインで `--goos` を指定しない
- **THEN** `GOOS=windows` で解析される

### Requirement: コマンドラインの指定の優先

コマンドラインの指定と `.repowiki/config.yaml` の指定が食い違う場合は、コマンドラインの指定を使わなければならない（SHALL）。

#### Scenario: 両方で指定する

- **WHEN** `.repowiki/config.yaml` に `goos: windows` と書かれ、コマンドラインで `--goos darwin` を指定する
- **THEN** `GOOS=darwin` で解析される

### Requirement: 未知の項目と不正な値

設定ファイルに未知の項目がある場合は、項目名を示して警告し、生成は続けなければならない（SHALL）。
既知の項目の値が不正な場合は、ファイルと項目名を示して 0 以外の終了コードで終わらなければならない（SHALL）。

#### Scenario: 項目名を誤る

- **WHEN** `.repowiki/config.yaml` に `goarc: arm64` と書かれている
- **THEN** `goarc` が未知の項目であることが警告され、生成は既定の `amd64` で続く

### Requirement: 環境からの設定の排除

出力を変えうる設定を、実行する人のロケールや環境変数（`GOOS`、`GOARCH`、`GOPRIVATE` など）から決めてはならない（MUST NOT）。

#### Scenario: 環境変数の GOOS

- **WHEN** 環境変数 `GOOS=darwin` が設定された状態で、設定ファイルにもコマンドラインにも指定がない
- **THEN** 既定の `linux` で解析される

### Requirement: 出力の言語

`.repowiki/config.yaml` の `language` で、LLM が書く本文と、`render` が書く固定の文言（見出し、表の列名）の言語を指定できなければならない（SHALL）。
既定値は英語としなければならない（SHALL）。
実行する人のロケールから言語を決めてはならない（MUST NOT）。

#### Scenario: 日本語を指定する

- **WHEN** `.repowiki/config.yaml` に `language: ja` と書いて生成する
- **THEN** 要約の本文と、パッケージのページの見出しと表の列名が日本語で書かれる

### Requirement: 初回の設定ファイルの書き出し

LLM を使う生成で `.repowiki/config.yaml` がなければ、`language` の行を既定値で明示した設定ファイルを書き出さなければならない（SHALL）。

#### Scenario: 設定ファイルのないリポジトリ

- **WHEN** `.repowiki/config.yaml` のないリポジトリで LLM を使う生成を行う
- **THEN** `.repowiki/config.yaml` が作られ、`language: en` の行が書かれている

### Requirement: 段階ごとのモデルの指定

`.repowiki/config.yaml` の `models` に、ファイル要約とパッケージ要約に使う `summary` と、それ以外の呼び出しに使う `page` を指定できなければならない（SHALL）。
指定がない段階には、repowiki の既定のモデルを使わなければならない（SHALL）。

#### Scenario: summary だけを指定する

- **WHEN** `.repowiki/config.yaml` に `models: {summary: <モデル名>}` だけが書かれている
- **THEN** ファイル要約とパッケージ要約には指定のモデルが、それ以外には既定の `page` のモデルが使われる

### Requirement: 生成の指示

`.repowiki/config.yaml` に書いた生成の指示（文体や訳語の好み）を、すべての LLM の呼び出しのプロンプトに含めなければならない（SHALL）。

#### Scenario: 常体で書かせる

- **WHEN** 生成の指示に「常体で書く」と書いて生成する
- **THEN** すべての呼び出しのプロンプトに、その指示が含まれる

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
