# release-doc Specification

## Purpose
設計書「構成管理とリリース」のページの中身を定める。
ブランチの運用、リリースの手順、バージョニングを、リポジトリから読み取れる範囲に限って書き、推測で補わない。

## Requirements

### Requirement: 構成管理とリリースのページ

CI のトリガー、git のタグ、リリース自動化の設定、CHANGELOG、これらについての文書の記載のいずれかがあれば、`design/release.md` を作らなければならない（SHALL）。
どれもなければ、このページを作ってはならない（MUST NOT）。

#### Scenario: 何も根拠のないリポジトリ

- **WHEN** CI もタグもリリースの設定も CHANGELOG もないリポジトリで生成する
- **THEN** `design/release.md` は作られない

### Requirement: ブランチの運用

CI のトリガーに書かれたブランチ名とパターンを、事実として書かなければならない（SHALL）。
ブランチ戦略の名前（GitHub Flow、Git Flow など）は、文書の記載に書かれている場合に限り、その節を出典にして書かなければならない（SHALL）。
文書に書かれていないブランチ戦略の名前を書いてはならない（MUST NOT）。

#### Scenario: main への push でデプロイする

- **WHEN** CI のデプロイのワークフローが `main` への push で動き、ブランチ戦略についての文書がない
- **THEN** ページには `main` への push でデプロイのワークフローが動くことが事実として載り、GitHub Flow などの名前は現れない

#### Scenario: CONTRIBUTING にブランチ戦略が書かれている

- **WHEN** `CONTRIBUTING.md` の節に「GitHub Flow で運用する」と書かれている
- **THEN** ページのブランチの運用の節に、その節を出典とする段落が載る

### Requirement: リリースの手順

タグのトリガーで動くワークフローと、リリース自動化の設定（GoReleaser、release-please など）を事実として書かなければならない（SHALL）。
手作業の手順は、文書の記載がある場合に限り書かなければならない（SHALL）。

#### Scenario: タグで GoReleaser を動かす

- **WHEN** `v*` のタグの push で GoReleaser を実行するワークフローがある
- **THEN** ページのリリースの手順の節に、そのワークフローと GoReleaser の配布先が載る

### Requirement: バージョニング

git のタグの形式（`v1.2.3` の形か）、Go のメジャーバージョンのパス（`/v2`）、CHANGELOG の見出しを事実として書かなければならない（SHALL）。
互換性の方針は、文書の記載がある場合に限り書かなければならない（SHALL）。

#### Scenario: v2 のモジュール

- **WHEN** モジュールパスが `example.com/mod/v2` で、タグが `v2.0.0` と `v2.1.0` である
- **THEN** ページにタグが semver の形であることと、メジャーバージョンのパスが `/v2` であることが載る

### Requirement: タグのないクローン

クローンにタグが一つもない場合は、バージョニングの節に、タグを取得できず判定できなかったことを書かなければならない（SHALL）。

#### Scenario: 浅いクローンで生成する

- **WHEN** タグのないクローンで生成する
- **THEN** バージョニングの節に、タグがないため判定できなかったことが書かれる
