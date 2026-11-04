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

既定の起動は `claude -p --model <m> --output-format json --json-schema <s> --max-budget-usd <b> --tools "" --strict-mcp-config --setting-sources <利用者を除く>` とし、作業ディレクトリは呼び出しごとの一時ディレクトリにする。
未決事項（[未決事項と最初の縦切り](../../../docs/design/roadmap.md)）の推奨どおり、目印の CLAUDE.md とフックを置いた確認のテストを先に書き、目印が出力に現れたら `--bare` と `ANTHROPIC_API_KEY` の構成に切り替える。
どちらの構成でも spec の振る舞いは変わらないので、切り替えは `internal/llm/claudecode` の中に閉じる。

### 要約の実行は DAG のスケジューラで行う

ファイル要約の組、パッケージ要約、モジュール要約をノードとする DAG を作り、入力がそろったものから `--concurrency` の枠で実行する。
各ノードは実行前にキャッシュキーを計算し、キャッシュにあれば呼び出さずに完了にする。
欠けた要約は「欠け」の状態で完了にし、上位はその状態をキーに含める。

### キャッシュの形式

`.repowiki/cache/<キーの先頭 2 文字>/<キー>.json` に応答のブロックを保存する。
一つのファイルにまとめないのは、途中で止まっても書き込み済みの要約が壊れないようにするためである。

## Risks / Trade-offs

- [`--setting-sources` で利用者の設定を外せない] → `--bare` と API キーに切り替える。ログインだけでは動かなくなるので、README にその旨を書く
- [組の境界がファイルの追加でずれ、後ろの組が作り直しになる] → 費用だけの問題で出力の形は変わらないので受け入れる
- [費用の固定分が大きい] → 縦切りで固定分と比例分を分けて測り、固定分が半分を超えたら API を直接呼ぶ実装を前倒しする

## Open Questions

- `enum` に埋め込む ID の件数の境界（スキーマの大きさの制限を測って決める）
- ブロックの本文の長さの上限の値（縦切りの出力を読んで決める）
