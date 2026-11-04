# Design

## Context

判断は [設計書ごとの抽出](../../../docs/design/design-docs.md) の「DB 設計」と「DB 設計の対応範囲」にある。
`pages.yaml` の記録と `--frozen` の扱いは `add-architecture-design` の仕組みを使う。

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
自前のパーサと、WebAssembly 版の libpg_query の両方がこの型に変換する。
`pg_query_go` は cgo を必要とするので使わない。

### 差し替えの判断は形を誤ったテーブルの割合で行う

評価の手順は本体の外に置く（`scripts/eval/ddl` など）。
公開リポジトリ 5〜10 個のマイグレーションを PostgreSQL に適用して `pg_dump --schema-only` で正解を作り、自前のパーサの結果と比べて、列、型、NULL の可否、既定値、制約、インデックスのどれかが食い違うテーブルを数える。
割合が 5% を超えたら差し替える。
誤りが特定の構文に偏っていれば、差し替えの前にその構文を飛ばす規則を足す。

## Risks / Trade-offs

- [`ALTER TABLE` を一つ読み飛ばすだけでテーブルの形が変わる] → 解釈できなかった文の数をページに出し、評価では文の割合ではなくテーブルの割合で測る
- [WebAssembly 版はバイナリが大きく起動も遅いと見込まれる] → 必要になるまで入れない
