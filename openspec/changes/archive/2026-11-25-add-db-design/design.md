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

## 実装の記録（2026-11-19）

- 1〜3 と 5 を実装した。4（PostgreSQL に適用した正解との比較、公開リポジトリでの割合、閾値 15 の見直し）は、
  手元に PostgreSQL がなく、公開リポジトリの取得も要るため未実施である。WebAssembly 版への差し替えの判断と閾値は、4 を行うまで暫定とする
- パーサが読まない文は二つに分けた。テーブルの形に関わらない文（`BEGIN`、`SET`、`CREATE EXTENSION`、`CREATE TYPE`、`INSERT` など）は数えずに読み飛ばし、
  関数、トリガー、ビュー、`DO` ブロックと、`ALTER TABLE` の未知の操作は飛ばした文として数える。
  `CREATE TYPE` の列挙型は列の型の名前として残るだけで、値の一覧は載せない
- `ALTER TABLE` の一部の操作だけを解釈できなかった場合は、解釈できた操作を適用したうえで、その文を飛ばした文として数える
- golang-migrate と goose の両方が一つのディレクトリにあれば golang-migrate を採る。マイグレーションのディレクトリが一つでもあれば、ほかの `.sql` はスキーマ定義として読まない
- ORM のモデルの列は、gorm では gorm の命名の規則（スネークケース、テーブル名は複数形）に従う。`db` のタグのモデルは、タグのある列だけにする
- ER 図のエンティティには、主キーと外部キーの列だけを属性として描く。型の名前の空白と括弧は `_` にする（Mermaid の属性の型に使えないため）
- インデックスの ID は `db:<出どころ>#index:<スキーマ>.<名前>` にした。`<スキーマ>@index.<名前>` の形はメールアドレスに見え、gitleaks が秘密情報として止めるため

### 評価のスクリプト（4.1、2026-11-19）

- `scripts/eval/ddl/` に評価のスクリプトを置いた。出どころごとに使い捨てのコンテナの PostgreSQL 17 に新しいデータベースを作り、ファイルを順に `psql -v ON_ERROR_STOP=1` で適用する
- 正解は `pg_dump --schema-only` の出力ではなく、カタログ（`pg_attribute`、`pg_attrdef`、`pg_constraint`、`pg_index`）から JSON で読む。
  `pg_dump` の SQL を比べる形にすると、その SQL を読み直すのに評価の対象のパーサを使うことになり、正解が評価の対象に依存するため
- 比べる観点は、列の集合、型、NULL の可否、既定値、主キー、一意制約、外部キー（列と参照先のテーブル）、CHECK 制約の数、制約に属さないインデックス（列と一意か）である。
  CHECK の式は書き方の違いをそろえられないので、数だけを比べる
- 型は別名（`int` と `integer`、`varchar` と `character varying`、`serial` と `integer` など）をそろえ、既定値は型の変換（`::text`）と外側の括弧を外し、
  連番（`nextval(...)` と識別列）と現在時刻（`now()` と `CURRENT_TIMESTAMP`）を一つの書き方にしてから比べる
- PostgreSQL に適用できなかった出どころ（拡張がない、PostgreSQL 向けでない SQL など）は、正解を作れないので割合から外し、理由を表に出す
- 比較の規則は `go test ./scripts/eval/ddl/` で確かめる（PostgreSQL を使わない）。手元の PostgreSQL での実行は、Podman の仮想マシンを作ってから行う
- 4.1 として、`go-shiori/shiori`（コミット aebb402）で流した（2026-11-19、Podman の仮想マシンの PostgreSQL 17）。
  PostgreSQL 向けの `internal/database/migrations/postgres`（golang-migrate、3 ファイル）は 5 テーブルすべてが正解と一致し、形を誤ったテーブルは 0 だった。
  同じリポジトリの MySQL 向けと SQLite 向けのディレクトリも repowiki は出どころとして読むが、PostgreSQL に適用できないので割合から外れた

### 公開リポジトリでの形を誤ったテーブルの割合（4.2、4.3、2026-11-20）

`scripts/eval/ddl` を六つの公開リポジトリで流した。PostgreSQL 向けの出どころだけが比べる対象になる（MySQL 向けと SQLite 向けは PostgreSQL に適用できず、割合から外れる）。

| リポジトリ（コミット） | 出どころ | 形 | テーブル | 誤り |
| --- | --- | --- | --- | --- |
| go-shiori/shiori（aebb402） | `internal/database/migrations/postgres` | golang-migrate、3 ファイル | 5 | 0 |
| usememos/memos（c10ef18） | `store/migration/postgres/LATEST.sql` | スキーマ定義 | 13 | 0 |
| openfga/openfga（7981498） | `assets/migrations/postgres` | goose、6 ファイル | 5 | 0 |
| knadh/listmonk（e735e0b） | `schema.sql` | スキーマ定義 | 16 | 0 |
| hatchet-dev/hatchet（0242dfb） | `cmd/hatchet-migrate/migrate/migrations` | goose、275 ファイルのうち最初の 181 | 126 | 6 |
| authelia/authelia（d3890cc） | `internal/storage/migrations/postgres` | スキーマ定義として読まれた 19 ファイルのうち最初の 1 | 8 | 0 |

合計で 173 テーブルのうち 6（3.5%）の形を誤った。誤りはすべて hatchet にあり、原因は次の五つの構文である。

- `ALTER TYPE ... RENAME TO`（型の名前の変更を追わないので、列の型が変更前の名前のまま残る。2 テーブル）
- `ALTER TABLE ... ADD CONSTRAINT ... PRIMARY KEY USING INDEX`（主キーとして読まず、一意のインデックスのまま残る）
- `GENERATED ALWAYS AS IDENTITY`（識別列が暗に持つ NOT NULL を付けない）
- `DO` ブロックの中での作り直し（`ALTER TABLE v1_events_olap_new RENAME TO v1_events_olap`。`DO` は飛ばした文として数えるだけなので、作り直す前の主キーが残る）
- 名前を付けずに書いた CHECK 制約を、PostgreSQL が自動で付けた名前（`v1_payload_check`）で消す文（自動の名前を持たないので消せず、CHECK が二つ残る）

4.3 として、割合は 5% 以下なので WebAssembly 版の libpg_query には差し替えない。
上の五つは、どれも特定の構文に偏った誤りなので、必要になれば規則を足して直せる（識別列の NOT NULL と、自動の制約名の付け方は小さな変更で済む）。
今回は直していない。

比べられた範囲には限りがある。hatchet は途中に goose の Go のマイグレーション（12 ファイル）を挟み、最初の 181 ファイルより先は SQL だけでは再現できないので、両方の側でそこまでを比べた。
authelia も同じく最初の 1 ファイルまでしか比べられていない。

評価の途中で、比べる側のそろえ方の不足を四つ直した（インデックスの列の `COLLATE` と演算子クラス、引用符で囲んだ型への変換、生成列の式、識別列）。
あわせて、マイグレーションのツールと同じく各ファイルを一つのトランザクションで適用するようにした（goose の `NO TRANSACTION` は除く）。

評価で見つかった、パーサの外の問題が二つある。どちらも、DB 設計のページの中身に響く。

- authelia の `V0001.Initial_Schema.up.sql` のような命名は golang-migrate の形（数字で始まる）に当てはまらないので、repowiki はスキーマ定義として読み、
  `.down.sql` も名前の順に混ぜて適用してしまう。出力のテーブルは、マイグレーションを最後まで適用した状態と合わない
- 一つのリポジトリに MySQL 向けと SQLite 向けのディレクトリがあると、それらも別のデータベースの出どころとしてページに載る（shiori、memos、openfga、authelia）

### ページを分けるテーブル数の見直し（4.4、2026-11-25）

閾値 15 の前後にある二つの公開リポジトリで `generate --no-llm` を実行し、出力を読んだ。

| リポジトリ（コミット） | テーブル | 出力の形 | 行数 |
| --- | --- | --- | --- |
| usememos/memos（c10ef18） | 13（PostgreSQL 向け） | 一つのページ（ER 図とテーブル定義書） | 346 |
| knadh/listmonk（e735e0b） | 16 | `database.md`（ER 図と目次、約 110 行）とテーブルごとの 16 ページ | 18〜52（合計 436） |

memos の 346 行のページは、テーブルごとの見出し（`###`）で区切られており、GitHub の見出しの一覧から目的のテーブルへ移れる。一つのページで読むのに困らない。
listmonk は 15 を一つ超えただけでテーブルごとに分かれ、半数のページが 25 行に満たない。
`campaigns` から `templates` へ外部キーを辿るだけでもページを移る必要があり、分けない場合の一つのページ（閾値を 30 にしたあとの実測で 547 行）より読みにくい。
126 テーブルの hatchet（4.2）は一つのページにすると数千行になるので、分ける仕組み自体は要る。

結論として、15 は小さすぎる。新しい値は 30 とする。
テーブル一つあたりの行数は memos で約 23 行、listmonk で約 27 行なので、30 テーブルで一つのページは 800 行ほどになり、
見出しの一覧で移れる範囲に収まる。クラス図の上限 `diagram_max_nodes` の既定 30 とそろうことも理由である。
この記録に続けて、`internal/designdoc/database.go` の `SplitTables` を 30 にし、spec、README、`docs/design/` の値を合わせた。golden は 30 を超えるテーブルを含まないので変わらない。
