# analyze-sql-schema（1 回目）

ソース：[internal/analyze/sql/schema.go](../../../../../internal/analyze/sql/schema.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 11 ブロック

## ブロック 7：重い矛盾

```text
model.alter handles each ALTER action. These include adding, dropping, modifying and renaming columns, changing nullability, defaults and types, adding and dropping constraints and indexes, and renaming the table. A column rename updates the primary key, constraints, indexes and, for MySQL, foreign keys in other tables that reference the column.
```

判定の理由：列名の変更でインデックスも更新されるとしているが、renameColumn が使う eachIndex は MySQL 以外では何もせずに戻る。そのため PostgreSQL の出どころで RENAME COLUMN を適用すると、インデックスの列名は古いまま残る。

```go
func (m *model) eachIndex(t *mtable, fn func(key string, ix *mindex)) {
	if !m.mysql {
		return
	}
```

## ブロック 1：正しい

```text
schema.go is the entry point of the SQL schema analysis. It reads migrations or schema definitions from the repository, replays them into an in-memory model, and adds table, column and index nodes plus foreign-key edges to the structure graph.
```

判定の理由：Analyze がマイグレーションやスキーマ定義を読み、model に順に適用し、emit でテーブル、列、インデックスのノードと外部キーの辺を足しており、記述どおり。

## ブロック 2：正しい

```text
Analyze finds the sources, picks a parser for each one, applies every statement in file order, and emits the result. If no SQL sources exist, it falls back to building tables from ORM struct tags. In both cases it finishes by mapping Go types to tables and inferring foreign keys from column names.
```

判定の理由：出どころごとにパーサを選んでファイル順に文を適用し emit する。specs が空なら ormTables を使い、最後に必ず mapTypes と inferForeignKeys を呼ぶので正しい。

## ブロック 3：正しい

```text
Options holds the repository root, the output directory and an optional DDLParser. When no parser is given, Analyze defaults to PGParser. It switches to MySQLParser if any of the source's files looks like MySQL, so a dialect-specific syntax in just one migration is still detected.
```

判定の理由：Options のフィールドも、既定が PGParser で、いずれかのファイルが isMySQL なら MySQLParser に切り替える動作もコードと一致する。

## ブロック 4：正しい

```text
Result lists one Source per schema origin. Each Source records its ID, origin, the files in the order they were applied, the number of tables built, and the statements that were skipped. Each skipped statement carries its file and line.
```

判定の理由：Result、Source、SkippedAt のフィールドの説明は定義と一致する。

## ブロック 5：正しい

```text
The model keeps tables, their creation order and indexes as migrations are applied. Tables without a schema name go into the default schema, public. The mtable, mcol and mindex types wrap the graph data and also record the file and line each came from.
```

判定の理由：model は tables、order、indexes を持ち、スキーマの省略時は public になる。mtable、mcol、mindex はいずれもグラフのデータ型を含み、file と line を記録する。

## ブロック 6：正しい

```text
model.apply dispatches each parsed statement: CREATE TABLE, ALTER TABLE, CREATE INDEX, DROP TABLE, DROP INDEX and COMMENT. A CREATE TABLE IF NOT EXISTS leaves an existing table unchanged. Dropping a table also removes its indexes.
```

判定の理由：apply は記述の6種類の文を振り分ける。IF NOT EXISTS で既存のテーブルがあれば何もせず、DROP TABLE では該当テーブルのインデックスも削除する。

## ブロック 8：正しい

```text
MySQL differs from PostgreSQL in several ways, and the model handles each. Column names compare case-insensitively and are canonicalized to the spelling in the definition. Index names are unique per table, and an unnamed index takes its first column's name with a numeric suffix if needed. FIRST and AFTER reposition columns. A foreign key with no schema refers to the table's own schema.
```

判定の理由：大文字と小文字を区別しない列名の比較と canon、テーブル単位のインデックスの鍵、先頭列名と番号による命名、place による位置の変更、ref によるスキーマの補完は、いずれもコードと一致する。

## ブロック 9：正しい

```text
Inline column constraints (primary key, unique, references, check) are converted to table-level constraints. Foreign keys become graph constraints through fkConstraint, and table constraints are normalized by addConstraint.
```

判定の理由：columnConstraints が列の主キー、unique、参照、check をテーブルの pk と constraints に移す。外部キーは fkConstraint で変換され、テーブル制約は addConstraint が処理する。

## ブロック 10：正しい

```text
model.emit writes the model into the graph. It adds table nodes, column nodes with positions, and contains edges. It then adds index nodes in sorted order for stable output, and foreign-key edges between columns. A foreign key is linked only when both columns exist, and it defaults to the referenced table's primary key when no referenced columns are given.
```

判定の理由：emit はテーブル、位置付きの列、contains の辺、鍵順のインデックス、外部キーの辺の順に足す。両端の列ノードがある場合だけ辺を張り、参照列の省略時は参照先の主キーを使う。

## ブロック 11：正しい

```text
identParts and indexColumn are small helpers for index column specs. identParts extracts identifiers from column expressions to build default index names. indexColumn returns the bare column name from a spec such as a prefix length or sort order, and returns an empty string for an expression.
```

判定の理由：identParts は既定のインデックス名に使う識別子を取り出す。indexColumn は最初の括弧か空白の前までを列名として返し、括弧で始まる式なら空文字列を返す。

