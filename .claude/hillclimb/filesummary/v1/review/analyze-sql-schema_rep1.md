# analyze-sql-schema（2 回目）

ソース：[internal/analyze/sql/schema.go](../../../../../internal/analyze/sql/schema.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
This file turns parsed DDL into the structural graph. It replays the statements of each schema source in order onto an in-memory model of tables and indexes, then writes table, column and index nodes plus containment and foreign-key edges.
```

判定の理由：Analyze が出どころごとに文を順に model.apply へ渡し、emit がテーブル・列・インデックスのノードと contains・外部キーの辺を足しており、記述どおり。

## ブロック 2：正しい

```text
Analyze reads the repository's migrations or schema definitions and adds tables, columns, indexes and foreign keys to the graph. If there is no SQL, it builds tables from the struct tags (gorm, db) of Go types in the graph. In both cases it adds maps-to edges from ORM models and sqlc-generated types to tables, and foreign-key edges inferred from column names.
```

判定の理由：findSources の結果が空のときだけ ormTables を呼び、どちらの場合も mapTypes と inferForeignKeys を呼ぶ。内容は Analyze のコードとコメントに一致する。

## ブロック 3：正しい

```text
When Options.Parser is nil, Analyze picks a parser per source. It defaults to PGParser and switches to MySQLParser, marking the model as MySQL, if any file of the source looks like MySQL. The files are judged together because dialect-specific syntax may appear in only some migrations.
```

判定の理由：Parser が nil なら PGParser を既定とし、出どころのいずれかのファイルで isMySQL が真なら MySQLParser に切り替えて m.mysql を true にする。理由もコメントのとおり。

## ブロック 4：正しい

```text
Result lists one Source per schema origin, with its ID, origin, files in application order, number of tables and skipped statements. Each SkippedAt records the file, line and text of a statement the parser could not interpret. Files is empty for ORM models.
```

判定の理由：Result、Source、SkippedAt のフィールドとコメントに一致し、Files が ORM のモデルでは空であることも明記されている。

## ブロック 5：正しい

```text
model.apply handles table creation, alteration and dropping, index creation and dropping, and comments. Statements that alter, index or comment on an unknown table are ignored. A repeated CREATE TABLE is ignored with IF NOT EXISTS and otherwise replaces the table definition. A table with no schema name belongs to the public schema.
```

判定の理由：apply は未知のテーブルへの ALTER、CREATE INDEX、COMMENT を無視し、既存テーブルの CREATE は IF NOT EXISTS なら無視、そうでなければ定義を置き換える。スキーマ省略時は public になる。

## ブロック 6：正しい

```text
model.alter applies each ALTER TABLE action, covering columns, constraints, indexes, the primary key, comments and renames. Dropping a column also removes the constraints that include it and clears the primary key if it was part of it. Renaming a table moves its indexes along, and for MySQL also repoints foreign keys that reference it.
```

判定の理由：DropColumn は列を含む制約を除き、主キーに含まれれば pk を nil にする。RenameTable はインデックスのテーブル名を更新し、MySQL では参照元の外部キーの RefTable も書き換える。

## ブロック 7：正しい

```text
MySQL sources follow their own rules. Column names match case-insensitively and are normalized to the spelling in the column definition. A foreign-key target without a schema refers to the referencing table's schema, and FIRST and AFTER control column position.
```

判定の理由：col の EqualFold、canon による綴りの統一、ref による同じスキーマの補完、place による FIRST/AFTER の処理と一致する。

## ブロック 8：正しい

```text
Index identity depends on the dialect. MySQL index names are unique within a table and case-insensitive; an unnamed index takes its first column's name (functional_index for an expression), with a numeric suffix from _2 on collision. Otherwise indexes are keyed by schema and name, and an unnamed one is named from the table and column identifiers with an _idx suffix.
```

判定の理由：addIndex と indexKey の命名と鍵の規則、および MySQL 以外での <スキーマ>.<名前> の鍵と、テーブル名と identParts に _idx を付ける既定名に一致する。

## ブロック 9：正しい

```text
model.emit outputs tables in creation order and indexes in sorted key order, and marks primary-key columns as not null. A foreign key that lists no referenced columns uses the target's primary key. An edge is added only when both column nodes exist.
```

判定の理由：emit は m.order の順にテーブルを、sortedIndexes の順にインデックスを出し、主キー列を NotNull にする。参照列がなければ ref.pk を使い、両端の列ノードがあるときだけ外部キーの辺を張る。

