# analyze-sql-schema（1 回目）

ソース：[internal/analyze/sql/schema.go](../../../../../internal/analyze/sql/schema.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 2・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 4：重い矛盾

```text
The model applies statements in order: CREATE TABLE, ALTER TABLE, CREATE INDEX, DROP TABLE, DROP INDEX, and COMMENT. Each ALTER action is handled by model.alter, which covers column add, drop, modify, rename, constraint changes, and table rename. Table, column, and index names are canonicalized case-insensitively for MySQL.
```

判定の理由：MySQL ではテーブル名も大文字と小文字を区別せずに正規化されるという主張が誤り。テーブルは key(q) の綴りのままの完全一致で引かれるため、MySQL のマイグレーションで CREATE TABLE と異なる大文字小文字でテーブルを参照すると、見つからず ALTER などが無視される。

```go
func key(q QName) string {
	if q.Schema == "" {
		q.Schema = DefaultSchema
	}
	return q.Schema + "." + q.Name
}
```

## ブロック 5：重い矛盾

```text
MySQL index names are scoped per table and compared case-insensitively. Unnamed MySQL indexes take the first column's name, with a numeric suffix on collision. Dropping a column also removes it from indexes, and an index left with no columns is deleted.
```

判定の理由：列の削除でインデックスからも列が外れ、空のインデックスが消えるという主張は、MySQL に限定せずに書かれているが、eachIndex は MySQL 以外では何もせずに戻る。PostgreSQL の出どころで DROP COLUMN すると、インデックスは消した列を含んだまま残る。

```go
func (m *model) eachIndex(t *mtable, fn func(key string, ix *mindex)) {
	if !m.mysql {
		return
	}
```

## ブロック 1：正しい

```text
schema.go is the entry point of the SQL schema analysis. Analyze reads migration or schema sources, replays their statements into an in-memory model, and adds table, column, index, and foreign-key nodes and edges to the structural graph.
```

判定の理由：Analyze は findSources で得た出どころの文を model に順に適用し、emit でテーブル・列・インデックスのノードと外部キーの辺をグラフに足しており、記述と一致する。

## ブロック 2：正しい

```text
When no SQL sources are found, Analyze falls back to building tables from ORM struct tags already in the graph, and then links ORM types to tables and infers foreign keys from column names.
```

判定の理由：specs が空のとき ormTables でテーブルを組み立て、その後 mapTypes と inferForeignKeys を呼ぶので、記述と一致する。

## ブロック 3：正しい

```text
Each source is parsed with a DDL parser. Options.Parser can be set explicitly; otherwise the parser defaults to PostgreSQL and switches to MySQL when any file in the source looks like MySQL. The result records per-source table counts and skipped statements with file and line.
```

判定の理由：opts.Parser が nil なら PGParser を既定とし、出どころのいずれかのファイルが isMySQL なら MySQLParser に切り替える。Source にテーブル数と、ファイル・行付きの飛ばした文が記録される。

## ブロック 6：正しい

```text
model.emit writes the final state into the graph: tables first, then columns as contained children, then indexes, and finally foreign-key edges that connect referencing columns to referenced columns. Foreign-key edges are skipped when either endpoint column is missing from the graph.
```

判定の理由：emit はテーブルとその列（contains の辺付き）、インデックス、外部キーの辺の順に足し、両端の列ノードのどちらかがグラフになければ外部キーの辺を張らないので、記述と一致する。

