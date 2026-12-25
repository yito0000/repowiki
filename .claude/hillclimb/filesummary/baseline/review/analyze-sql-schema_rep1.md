# analyze-sql-schema（2 回目）

ソース：[internal/analyze/sql/schema.go](../../../../../internal/analyze/sql/schema.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 1・確かめられない 0・全 8 ブロック

## ブロック 5：重い矛盾

```text
The alter method applies each ALTER action to a table. It covers adding, dropping, modifying and renaming columns, changing type, default or nullability, adding and dropping constraints and primary keys, table and index renames, and table comments. Column renames also update primary keys, constraints, indexes and referencing foreign keys.
```

判定の理由：「列名の変更はインデックスと参照元の外部キーも更新する」が誤り。それは MySQL の場合だけで、既定の PostgreSQL では eachIndex が何もせずに戻り、renameColumn も参照元の RefColumns を更新する前に戻るため、古い列名が残る。

```go
	if !m.mysql {
		return
	}
	for _, o := range m.tables {
		for i := range o.constraints {
			c := &o.constraints[i]
			for j, rc := range c.RefColumns {
				if c.RefTable == t.schema+"."+t.name && strings.EqualFold(rc, old) {
					c.RefColumns[j] = name
```

## ブロック 4：細かい矛盾

```text
The model type replays parsed statements in order and keeps the current state of tables, creation order and indexes. Its apply method handles CREATE TABLE, ALTER TABLE, CREATE INDEX, DROP TABLE, DROP INDEX and COMMENT. Unqualified names go into the default schema, public.
```

判定の理由：「スキーマのない名前は public に入る」は常には正しくない。public 以外のスキーマのテーブルに対する CREATE INDEX では、インデックス名はテーブルのスキーマに入る(MySQL の外部キーの参照先も同様)。public のテーブルだけを使う通常の場合は正しい。

```go
		m.indexes[t.schema+"."+name] = &mindex{IndexData: graph.IndexData{Name: name, Columns: s.Columns, Unique: s.Unique, Method: s.Method, Where: s.Where}, schema: t.schema, table: t.name, file: file, line: s.Line}
```

## ブロック 1：正しい

```text
schema.go builds a table, column, index and foreign-key model of the repository's database schema and adds it to the structural graph. Its entry point is Analyze, which reads migrations or schema definitions, applies their statements in order, and emits graph nodes and edges.
```

判定の理由：Analyze が出どころのファイルを順に解析して model に適用し、emit でノードと辺をグラフに足すという説明はコードと一致する。

## ブロック 2：正しい

```text
If no SQL sources are found, Analyze falls back to building tables from struct tags on Go types (gorm, db). In both cases it then links ORM models and sqlc types to tables with maps-to edges and adds foreign keys inferred from column names.
```

判定の理由：specs が空のときだけ ormTables を呼び、その後どちらの場合も mapTypes と inferForeignKeys を呼ぶので、コードとコメントに一致する。

## ブロック 3：正しい

```text
Options carries the repo root, the output directory and an optional DDLParser. When no parser is given, Analyze uses PGParser, and switches to MySQLParser if any source file looks like MySQL. The Result lists one Source per schema origin, with the files applied, the table count and the skipped statements, each tagged with file and line (SkippedAt).
```

判定の理由：Options の項目、Parser が nil のときの PGParser から MySQLParser への切り替え、Source と SkippedAt の内容はいずれもコードと一致する。

## ブロック 6：正しい

```text
MySQL needs special handling, which the model switches on with a mysql flag. Column names match case-insensitively and are restored to their defined spelling. Unqualified foreign-key targets resolve to the table's own schema. Index keys include the table name. Unnamed indexes are named after their first column, with numeric suffixes added on collision. FIRST and AFTER clauses reposition columns.
```

判定の理由：大文字と小文字を区別しない列名の照合、canon による綴りの復元、ref、indexKey、addIndex の命名と番号付け、place による位置の変更は、いずれもコードと一致する。

## ブロック 7：正しい

```text
The emit method writes the final model into the graph. It adds table nodes, column nodes and index nodes, each linked to its table by a contains edge. It then adds foreign-key edges between columns, using the referenced table's primary key when no referenced columns are given. Indexes are emitted in sorted key order so output is deterministic.
```

判定の理由：emit はテーブル、列、インデックスのノードと contains の辺を足し、参照列がなければ参照先の主キーを使って外部キーの辺を張る。インデックスは sortedIndexes で鍵の順に出力される。

## ブロック 8：正しい

```text
Column-level definitions are turned into table constraints by columnConstraints. This covers primary key, unique, foreign key and check. Helpers such as identParts and indexColumn derive default index names and column names from index column expressions.
```

判定の理由：columnConstraints は主キー、unique、外部キー、check を扱い、identParts は既定のインデックス名、indexColumn は列名を取り出すので、コードと一致する。

