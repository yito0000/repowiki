# Proposal

## Why

縦切りの工程 4 では、`claude -p` でファイル要約とパッケージ要約を作り、根拠をノード ID で受け取ってリンクに変換する（[未決事項と最初の縦切り](../../../docs/design/roadmap.md)）。
根拠をブロックごとに返させる応答のスキーマ、`render`、`check` の三つは互いに依存しており、ここで LLM の経路を通さないと食い違いが表に出ない。
あわせて、呼び出しの回数と費用を測る未決事項（初回の呼び出し回数、並列度の既定値、小さなファイルをまとめる行数）も、この経路ができて初めて測れる。

## What Changes

- `internal/llm` のインターフェースと、Claude Code の非対話モードを子プロセスとして呼ぶ `internal/llm/claudecode` を実装する
- 子プロセスは空の一時ディレクトリで動かし、ツール、MCP サーバ、利用者の `~/.claude` の設定を読み込ませない
- 応答は、種類、節、本文、根拠の種類、根拠のノード ID を持つブロックの配列とし、根拠の ID を入力に含めた ID の集合に限る
- ファイル要約（小さなファイルはまとめて一回で呼ぶ）、パッケージ要約（import の DAG のトポロジカル順）、モジュール要約を作る
- 大きなファイルを独立したページにし、その記録を `.repowiki/pages.yaml` に残す
- 入力から計算したキャッシュキーで要約を `.repowiki/cache/` に保存し、差分更新と途中からの再開を可能にする
- 失敗した呼び出しは再試行し、なお失敗すれば欠けたものとして生成を続け、最後に 0 以外の終了コードで終える
- サブスクリプションのログインで動かす場合に、`stream-json` の出力に流れる `rate_limit_event` から利用上限の使用率を読み、`--usage-limit`（既定 50%）に達したら新しい呼び出しを始めずに止まる。止まった回はページを書き出さず、キャッシュから後日再開できるようにする。`--allow-credits` を付けない限り usage credits（上限を超えた分の従量課金）には進まない
- repowiki は認証情報を読み書きせず、利用者が自分でログインした `claude` をそのまま呼ぶだけにする
- `.repowiki/config.yaml` に出力の言語、生成の指示、段階ごとのモデル（ファイル要約とパッケージ要約の `summary`、それ以外の `page`）を足し、`--concurrency`、`--user-settings`、`--usage-limit`、`--allow-credits` を足す

## Capabilities

### New Capabilities

- `llm-invocation`: LLM の呼び出し方。子プロセスの隔離、応答の形、段階ごとのモデルと費用の指定、再試行、並列度、認証の引き継ぎ、利用上限での停止を扱う
- `summarization`: ファイル、パッケージ、モジュールの要約の作り方と順序、根拠の制約、ファイルの独立したページを扱う
- `generation-cache`: 要約のキャッシュキー、保存先、差分更新、途中からの再開を扱う

### Modified Capabilities

- `project-config`: 出力の言語、生成の指示、段階ごとのモデルの項目を足す（`add-code-structure-pages` で導入）
- `wiki-output`: LLM のブロックの見せ方（根拠と出典のリンク）を足す（`add-code-structure-pages` で導入）
- `cli`: `--concurrency`、`--user-settings`、`--usage-limit`、`--allow-credits` を足し、失敗した呼び出しがあるときと利用上限で止まったときに 0 以外で終わるようにする（`add-code-structure-pages` で導入）

## Impact

- 新規パッケージ：`internal/llm`、`internal/llm/claudecode`、`internal/summarize`、`internal/cache`
- 実行環境：LLM を使う生成には Claude Code（`claude` コマンド）が要る。`--no-llm` では要らない
- 利用者の Claude の利用上限：ログインで動かすと、対話で使う場合と同じサブスクリプションの上限から差し引かれる。既定では上限の 50% で止まる
- 利用者向けの文書：小さなリポジトリと手元での試用にはログインを、大きなリポジトリの初回と CI には API キーを案内し、規約と上限について確認した日付を添える
- 解析対象のリポジトリへの書き込み：`.repowiki/cache/`、`.repowiki/.gitignore`、`.repowiki/pages.yaml`、初回の `.repowiki/config.yaml`
- 前提：`add-go-structure-graph`、`add-code-structure-pages`
