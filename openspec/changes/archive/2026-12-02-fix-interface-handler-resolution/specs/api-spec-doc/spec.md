# Spec Delta

## ADDED Requirements

### Requirement: インターフェースを通したハンドラ

実装を一つに決められないインターフェースのメソッドは、ハンドラの列に、インターフェースの宣言へのリンクと「（インターフェース）」を付けて載せなければならない（SHALL）。
備考には、実装を一つに決められなかったことと、候補があればその名前を書かなければならない（SHALL）。
この行を外部のハンドラとして書いてはならず（MUST NOT）、入出力を LLM に説明させてはならない（MUST NOT）。

#### Scenario: 候補が二つある

- **WHEN** `POST /items` のハンドラがインターフェースのメソッド `api.Handler.PostItem` で、候補が `handlerA.PostItem` と `handlerB.PostItem` である
- **THEN** ハンドラの列に `api.Handler.PostItem`（インターフェース）が載り、備考に二つの候補が載り、「外部の」という語は載らない

#### Scenario: 実装が一つに決まる

- **WHEN** `POST /items` のハンドラの実装が `handler.PostItem` に決まっている
- **THEN** ハンドラの列に `handler.PostItem` へのリンクが載り、API 定義と結ばれていなければ、その実装が入出力の説明の根拠になる
