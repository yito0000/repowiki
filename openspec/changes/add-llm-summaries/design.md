# Design

## Context

判断は [LLM の使い方](../../../docs/design/llm.md)、[処理の流れと構成要素](../../../docs/design/pipeline.md)、[生成する文書](../../../docs/design/documents.md) の「ファイル解説と独立したページ」にある。
ブロックの型と `.evidence.json` の形は `add-code-structure-pages` で決めたものをそのまま使う。

## Goals / Non-Goals

**Goals:**

- `internal/llm` のインターフェースを、後から Anthropic API を直接呼ぶ実装を足せる形にする
- 要約の依存関係を DAG として持ち、並列度の制御とキャッシュの判定を一か所で行う

**Non-Goals:**

- 機能の束ね、設計書、プロダクト概要の生成は扱わない
- 用語集はこの change では渡さない（ファイル要約とパッケージ要約には渡さない方針のため）

## Decisions

### `internal/llm` のインターフェース

```go
type Request struct {
    Model    string
    Prompt   string
    Schema   json.RawMessage // ブロックの配列のスキーマ
    Allowed  []string        // 返してよい根拠の ID
    Budget   float64
}
type Response struct {
    Blocks []Block
    Cost   float64
}
type Client interface {
    Complete(ctx context.Context, r Request) (Response, error)
}
```

`Allowed` が小さければスキーマの `enum` に埋め込み、大きければ応答の受け取り後に照合する。
境界の件数は実装時に決め、どちらでも振る舞い（集合の外の ID が捨てられること）は変わらない。

### 子プロセスの起動の構成

既定の起動は `claude -p --model <m> --output-format stream-json --verbose --json-schema <s> --max-budget-usd <b> --tools "" --strict-mcp-config --setting-sources <利用者を除く>` とし、作業ディレクトリは呼び出しごとの一時ディレクトリにする。
1.1 の確認で作業ディレクトリの祖先の `CLAUDE.md` が入り込んだため、既定の起動に `--safe-mode` を足した（「起動の構成の確認の結果」の節）。
`stream-json` の行を一つずつ読み、`rate_limit_event` は使用率の監視に渡し、最後の `result` から `structured_output` と `total_cost_usd` を取り出す。
未決事項（[未決事項と最初の縦切り](../../../docs/design/roadmap.md)）の推奨どおり、目印の CLAUDE.md とフックを置いた確認のテストを先に書き、目印が出力に現れたら `--bare` と `ANTHROPIC_API_KEY` の構成に切り替える。
どちらの構成でも spec の振る舞いは変わらないので、切り替えは `internal/llm/claudecode` の中に閉じる。
ただし `--bare` ではログインが使えなくなり、利用上限で止める仕組みも働かなくなる（使用率が流れないため）。
切り替えた場合は README の案内をログインから API キーに改める。

### 段階ごとのモデルの割り当て

設計の文書は `summary` をファイル要約とパッケージ要約に、`page` をページの本文と単位の束ねに使うとしており、モジュール要約がどちらに入るかは書いていない。
この change では、呼び出し回数の大半を占めるファイル要約とパッケージ要約だけを `summary` にし、モジュール要約は `page` に入れる。
モジュール要約は呼び出しの回数が少なく、複数のパッケージをまたぐ構成を書くので、ページの本文に近いためである。

### 使用率の監視

すべての子プロセスの `rate_limit_event` を一つの監視役に集め、最新の `utilization` と `resetsAt` を保持する。
DAG のスケジューラは、新しい呼び出しを始める前に監視役に問い合わせ、閾値を超えていれば新規の起動をやめて、実行中の呼び出しの終了を待つ。
止まったかどうかは生成全体の状態として持ち、`render` の書き出しの前に確かめて、止まっていれば書き出さずに終える。
終了コードは、引数の誤り（2）、呼び出しの失敗（1）と区別できるよう 3 にする。

実行中の見積もりは、最初の数回の呼び出しで伸びた使用率を呼び出し一回あたりに割って、閾値までに残る回数を出す。
入力の大きさで呼び出しごとの消費は変わるので、入力のトークン数で重みを付けて割る。

### 要約の実行は DAG のスケジューラで行う

ファイル要約の組、パッケージ要約、モジュール要約をノードとする DAG を作り、入力がそろったものから `--concurrency` の枠で実行する。
各ノードは実行前にキャッシュキーを計算し、キャッシュにあれば呼び出さずに完了にする。
欠けた要約は「欠け」の状態で完了にし、上位はその状態をキーに含める。

### キャッシュの形式

`.repowiki/cache/<キーの先頭 2 文字>/<キー>.json` に応答のブロックを保存する。
一つのファイルにまとめないのは、途中で止まっても書き込み済みの要約が壊れないようにするためである。

## Risks / Trade-offs

- [`--setting-sources` で利用者の設定を外せない] → `--bare` と API キーに切り替える。ログインだけでは動かなくなるので、README にその旨を書く
- [`rate_limit_event` が余裕のある状態では流れない] → `allowed_warning` を受け取った時点で止める形に切り替える。二つの上限が区別できなければ、受け取った使用率のうち大きいほうで判定する
- [止まる時点で、実行中の呼び出しの分だけ閾値を超える] → 超える量は `--concurrency` の数の呼び出しが上限なので受け入れ、README に書く
- [規約と上限の扱いが変わる] → 利用者向けの文書に確認した日付を添え、変わったら案内を改める
- [組の境界がファイルの追加でずれ、後ろの組が作り直しになる] → 費用だけの問題で出力の形は変わらないので受け入れる
- [費用の固定分が大きい] → 縦切りで固定分と比例分を分けて測り、固定分が半分を超えたら API を直接呼ぶ実装を前倒しする

## Open Questions

- `enum` に埋め込む ID の件数の境界（スキーマの大きさの制限を測って決める）
- ブロックの本文の長さの上限の値（縦切りの出力を読んで決める）
- `models.summary` と `models.page` の既定値（案は Sonnet と Opus。同じパッケージを両方の組み合わせで要約させて読み比べて決める）
- `rate_limit_event` の `utilization` の単位と、どちらの上限を指すか（tasks.md の 1.3 で確かめる。spec の振る舞いは変わらない）

## 実装時の記録

### ファイルの独立したページの割合（tasks.md の 6.3）

go1.27.0 の `GOROOT/src` のうち、テストと生成コードと `testdata`、`vendor` を除く 3,607 ファイルを数えた（2026-11-06）。
宣言は、関数、メソッド、型の数とした（構造グラフで宣言のノードになるもの）。

| 条件 | 独立したページになる割合 |
| --- | --- |
| 400 行を超えるか宣言が 20 を超える（初期値） | 24.8% |
| 800 行を超えるか宣言が 20 を超える | 18.6% |
| 宣言が 20 を超える（行数の条件なし） | 17.0% |
| 400 行を超える（宣言の条件なし） | 20.0% |

宣言の条件だけで 17% になるので、行数の閾値だけを動かしても 1 割には届かない。
推奨の手順（行数の閾値だけを動かす）は使えないので、初期値の 400 行と宣言 20 を据え置き、宣言の閾値を上げるかどうかを未決事項として残す。
宣言の閾値を上げる場合も、二つの閾値を同時に動かさず、宣言の閾値だけを動かして測り直す。

### 実装で決めたこと

- `enum` に埋め込む根拠の ID の件数の境界は 300 にした（`llm.EnumLimit`）。超えた場合は受け取り後の照合だけになる
- ブロックの本文の上限は 1,200 文字にした（`llm.MaxTextLen`）
- 一回の呼び出しの費用の上限は 2 USD にした。レート制限の待ち時間は 30 秒から倍にし、合計 15 分で失敗にする
- `models` の既定値は、案のとおり `summary` に `claude-sonnet-5-5`、`page` に `claude-opus-5-5` を仮に置いた（7.4 で見直す）
- `--setting-sources` には、既定で `project,local` を渡す（作業ディレクトリが空の一時ディレクトリなので、どちらも空になる）。`--user-settings` では `user,project,local` にする
- `rate_limit_event` の使用率は、`rate_limit_info.unifiedWindows` の上限の種類ごとの `utilization` から読み、種類ごとに監視役へ渡す。`unifiedWindows` がない形では直下の `utilization` を読む。単位は 0〜1 で、1 を超える値もそのまま扱う（1.3 で確かめた。確かめる前は 1 を超える値を百分率とみなしていたが、上限を超えた使用率を読み違えるので外した）
- 1.1〜1.3 の確認のテストは `internal/llm/claudecode/probe_test.go` に置き、ビルドタグ `claudeprobe` を付けたときだけ動くようにした。HOME と一時ディレクトリを差し替え、利用者の設定（`~/.claude/CLAUDE.md`、`~/.claude/settings.json` のフック、`~/.claude.json` の MCP サーバ）と作業ディレクトリの親（`CLAUDE.md`、`.claude/settings.json` のフック、`.mcp.json`）に目印を置く。フックと MCP サーバはテストのバイナリ自身で、起動されるとファイルを残す。`--user-settings` の構成を対照にして、目印の置き方が効いていることも確かめる。HOME を差し替えるので、ログインの代わりに `CLAUDE_CODE_OAUTH_TOKEN`（`claude setup-token` で作る）か `ANTHROPIC_API_KEY` を使う
- ファイル要約の組の応答は、ブロックの `target` でファイルに振り分け、ファイルごとに別のキーで保存する
- パッケージ要約とモジュール要約のキーは、入力のハッシュに下位の要約の実際のキー（欠けた下位は欠けを表す値）を足して作る。下位が欠けたまま作った上位は、下位がそろった次の回に作り直される
- 前回の生成の各呼び出しの入力のハッシュを `.repowiki/cache/manifest.json` に残し、入力が同じなのにキーが変わった呼び出しを「設定やモデルの変更でキャッシュが使えなくなった呼び出し」として数える
- モジュール要約の入力にするパッケージ間の参照のため、構造グラフに `references` の辺（ファイルから、別のパッケージの宣言へ）を足した
- 実行前のトークン数は、ファイル要約はプロンプトの文字数の 4 分の 1、パッケージ要約とモジュール要約は下位の要約一つあたり 400 として見積もる

### 起動の構成の確認の結果（tasks.md の 1.1）

Claude Code 2.1.317 と `claude-haiku-5-5` で、`CLAUDE_CODE_OAUTH_TOKEN` を使って確かめた（2026-11-09）。

- 既定の構成（`--setting-sources project,local`）では、作業ディレクトリの親に置いた `CLAUDE.md` の指示が応答に現れた。Claude Code は作業ディレクトリから上へ遡って `CLAUDE.md` を読むので、呼び出しごとの一時ディレクトリを空にしても、その祖先（Windows では `%TEMP%` の上にある利用者のホームなど）に置かれた `CLAUDE.md` は入り込みうる（どこまで遡るかは確かめていない）
- 利用者の設定（`~/.claude/CLAUDE.md`、`~/.claude/settings.json` のフック、`~/.claude.json` の MCP サーバ）と、親の `.claude/settings.json` のフック、親の `.mcp.json` は、どれも入り込まなかった
- 対照の `--user-settings`（`user,project,local`）では、利用者の `CLAUDE.md` の指示が応答に現れ、利用者のフックも起動された。目印の置き方は効いている

1.2 では、`--bare` の代わりに `--safe-mode` を試した。
`--safe-mode` は CLAUDE.md、スキル、フック、MCP サーバなどの個人設定を読まず、認証は通常どおり動く（`claude --help` の説明）。
既定の起動に `--safe-mode` を足すと、同じ確認のテストで目印も仕掛けも現れなくなった。
ログインを保てるので、`--bare` と API キーへの切り替えは行わず、README の案内もログインのまま変えない。
`--user-settings` を指定した場合は `--safe-mode` を付けないので、利用者の設定に加えて祖先の `CLAUDE.md` も読まれる。

### rate_limit_event の内容（tasks.md の 1.3）

サブスクリプションの認証と `--safe-mode` を付けた起動で、`claude-haiku-5-5` を 3 回呼んで確かめた（2026-11-09）。

- 5 時間ごとの上限の使用率が 14% と余裕のある状態でも、呼び出しごとに `rate_limit_event` が 1 行流れた。`--safe-mode` でも流れるので、利用上限で止める仕組みはそのまま使える
- 直下には `status`、`resetsAt`、`rateLimitType`（`five_hour`）があるが、`utilization` はない。使用率は `unifiedWindows` の下に、`five_hour` と `seven_day` の上限ごとに `utilization`、`resetsAt`、`status` の組で入る
- `utilization` の単位は 0〜1 だった（`five_hour` が 0.14、`seven_day` が 0.02）。`resetsAt` は Unix 時刻の秒
- このほか `overageStatus`、`overageDisabledReason`、`isUsingOverage` が入るが、判定には使わない

二つの上限は区別できるので、監視役には種類ごとに渡し、使用率の大きいほうで判定する（監視役の作りは変えていない）。

### 残っていること

- `language` は LLM が書く本文にだけ効き、`render` が書く見出しと表の列名はまだ日本語に固定している
- 7.1〜7.5 は、実際の `claude` とサブスクリプションのログインで確かめる必要があり、まだ行っていない
