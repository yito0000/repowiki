# Spec Delta

## ADDED Requirements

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
