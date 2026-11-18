# Design

## Context

判断は [設計書ごとの抽出](../../../docs/design/design-docs.md) の「DB 設計」と「DB 設計の対応範囲」にある。
`pages.yaml` の記録と `--frozen` の扱いは `add-architecture-design` の仕組みを使う。
`pages.yaml` は今は独立したページにしたファイルの一覧（`files`）だけを持ち、`internal/render/summaries.go` が読み書きしている。

## Goals / Non-Goals

**Goals:**

- cgo を使わずに PostgreSQL の DDL を読む
- パーサを差し替えても、テーブルを組み立てる側を変えずに済むようにする

**Non-Goals:**

- PostgreSQL 以外の方言（MySQL、SQLite）
- Atlas の宣言的なスキーマ

## Decisions

### パーサはインターフェースの裏に置く

```go
type DDLParser interface {
    Parse(src []byte) (stmts []Stmt, skipped []Skipped)
}
```

`Stmt` は `CreateTable`、`AlterTable`、`CreateIndex`、`Comment` などの、repowiki が必要とする文だけの型にする。

**選択肢:**

- (a) `pg_query_go` — Pros: PostgreSQL 本体のパーサで正確 / Cons: cgo が要り、`go install` で入らない環境が出る
- (b) WebAssembly 版の libpg_query — Pros: 正確で cgo が要らない / Cons: バイナリが大きく、起動が遅いと見込まれる
- (c) 自前のパーサ ← 採用 — Pros: 依存が増えず速い / Cons: 構文の取りこぼしがある

**採用: (c)**。理由: 必要な文の種類が限られ、取りこぼしは評価で測れるため。
(b) へはインターフェースの裏で差し替えられるようにしておく。

### 差し替えの判断は形を誤ったテーブルの割合で行う

評価の手順は本体の外の `scripts/eval/ddl` に置く。
公開リポジトリ 5〜10 個のマイグレーションを PostgreSQL に適用し、`pg_dump --schema-only` で正解を作る。
自前のパーサの結果と比べ、列、型、NULL の可否、既定値、制約、インデックスのどれかが食い違うテーブルを数える。
割合が 5% を超えたら差し替える。
誤りが特定の構文に偏っていれば、差し替えの前にその構文を飛ばす規則を足す。
評価のときだけ PostgreSQL と `pg_dump` を使うのは、正解を手で作ると評価そのものが誤るからである。

### ページの分け方の記録は `pages.yaml` に `split_databases` を足す

**選択肢:**

- (a) `.repowiki/database.yaml` を新設する — Pros: 記録の意味が名前でわかる / Cons: `.repowiki/` のファイルが増え、`--frozen` で書き換えない対象も増える
- (b) `pages.yaml` に `split_databases` のキーを足す ← 採用 — Pros: ページの分け方の記録が一か所にまとまり、`--frozen` の扱いをそのまま使える / Cons: `pages.yaml` の読み書きの型が広がる

**採用: (b)**。理由: どちらも「一度分けたら戻さない」記録で、扱いが同じため。

### 推定の外部キーの設定は平らなキーにする

`.repowiki/config.yaml` の既存の項目（`diagram_max_nodes` など）は入れ子にしていないので、`infer_foreign_keys` も平らなキーにする。

### 呼び出し回数・費用・キャッシュキー

- 用途の説明は、DDL のコメントがないテーブルについてだけ、データベースごとに一回呼ぶ。テーブルが 50 を超えたら 50 ごとに分ける
- モデルは `page` の段階（既定 Opus）を使う。テーブル 15 程度なら入力は数千トークンに収まる
- キャッシュキーは、共通の部品に、そのデータベースのテーブルと列のノードの内容ハッシュを加えて作る。列を一つ足すと、そのデータベースの説明だけが作り直される
- 利用上限で止まったときは、残りの呼び出しの数に説明の分を足して出す
- `--no-llm` では用途の列を DDL のコメントだけで埋め、ない行は空にする

## Risks / Trade-offs

- [`ALTER TABLE` を一つ読み飛ばすだけでテーブルの形が変わる] → 解釈できなかった文の数をページに出し、評価では文の割合ではなくテーブルの割合で測る
- [WebAssembly 版はバイナリが大きく起動も遅いと見込まれる] → 必要になるまで入れない
- [列名からの外部キーの推定が誤る（`user_id` が別のテーブルを指す）] → 既定では描かず、有効にしたときも点線にして推定であることを示す
- [テーブル数 15 の閾値が大きなリポジトリで合わない] → 4.3 で公開リポジトリの出力を読んで見直す
