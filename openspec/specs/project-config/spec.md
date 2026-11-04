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
