# docs-analysis Specification

## Purpose
リポジトリ内の Markdown の文書を、見出しごとの節として構造グラフに入れる。
README や `docs/` に書かれた方針を「文書の記載」の根拠として引けるようにする。

## Requirements

### Requirement: 文書の節のノード

リポジトリ内の Markdown のファイルを見出しごとの節に分け、節のノードにしなければならない（SHALL）。
ID は `<ファイルのパス>#<祖先の見出しを / でつないだもの>` とし、祖先まで含めても重なる場合は、二つめ以降に `~2`、`~3` を付けなければならない（SHALL）。
節のノードの内容ハッシュは、節の本文から計算し、子の節の本文を含めてはならない（MUST NOT）。

#### Scenario: 同じ名前の見出しが二つある

- **WHEN** `docs/testing.md` の「テスト方針」の下に「例」が二つある
- **THEN** ID は `docs/testing.md#テスト方針/例` と `docs/testing.md#テスト方針/例~2` になる

#### Scenario: 子の節を変える

- **WHEN** 「テスト方針」の下の「境界値」の節の本文だけを変える
- **THEN** 「境界値」の節の内容ハッシュは変わり、「テスト方針」の節の内容ハッシュは変わらない

### Requirement: 節の中のコードブロック

節の中のコードブロックは、言語の指定と本文を節のノードの属性に持たせなければならない（SHALL）。

#### Scenario: README の使い方の例

- **WHEN** README の「使い方」の節に `bash` のコードブロックがある
- **THEN** 「使い方」の節のノードは、言語 `bash` とそのコードブロックの本文を属性に持つ

### Requirement: 対象から外す文書

`vendor/`、`testdata/`、`node_modules/` の配下の Markdown と、repowiki 自身の出力は、文書の節のノードにしてはならない（MUST NOT）。

#### Scenario: vendor 配下の README

- **WHEN** `vendor/github.com/x/y/README.md` がある
- **THEN** その文書の節のノードは作られない
