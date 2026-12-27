# analyze-sql-schema（1 回目）

ソース：[internal/analyze/sql/schema.go](../../../../../internal/analyze/sql/schema.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 9 ブロック

## ブロック 8：細かい矛盾

```text
Alterations keep dependent definitions in step. Dropping a column removes the constraints that use it and clears a primary key containing it, and renaming a column updates the primary key and constraints. For MySQL, these changes also reach indexes, and renaming a column or table updates the foreign keys that reference it.
```

判定の理由：「列の削除でその列を使う制約を消し、改名で制約も更新する」は CHECK 制約では成り立たない。列定義の CHECK は Columns を持たず Expr だけで保存され、削除も改名も Columns しか見ないため、CHECK 付きの列を削除または改名すると古い式の制約が残る。

```go
	if def.Check != "" {
		t.constraints = append(t.constraints, graph.Constraint{Kind: "check", Expr: def.Check})
	}
```

## ブロック 1：正しい

```text
This file turns a repository's migrations or schema definitions into graph nodes for tables, columns and indexes, plus foreign-key edges. It keeps an in-memory model of the table state, replays parsed DDL statements against it in order, and then writes the final state into the graph.
```

判定の理由：Analyze がソースごとに model を作り、文を順に apply し、emit でテーブル、列、インデックスのノードと外部キーの辺を書き込むため、記述どおり。

## ブロック 2：正しい

```text
When no SQL source is found, Analyze builds tables from the struct tags (gorm, db) of Go types in the graph. In both cases it adds maps-to edges from ORM models and sqlc-generated types to tables, and foreign-key edges inferred from column names.
```

判定の理由：specs が空のときだけ ormTables を呼び、mapTypes と inferForeignKeys はどちらの場合も呼ばれる。タグや sqlc の説明も Analyze のコメントと一致する。

## ブロック 3：正しい

```text
Each source gets its own model. If Options.Parser is nil, Analyze uses the PostgreSQL parser, but switches the whole source to the MySQL parser and MySQL semantics if any of its files looks like MySQL. A caller-supplied parser does not turn on the MySQL semantics.
```

判定の理由：Parser が nil のときだけ isMySQL で判定し、1 ファイルでも該当すればソース全体を MySQLParser と m.mysql=true に切り替える。呼び出し側がパーサを渡した場合、m.mysql は false のまま。

## ブロック 4：正しい

```text
The Result lists one Source per schema origin, with its applied files, the number of tables built, and the statements that could not be interpreted, each tagged with file and line. Files is empty for ORM models.
```

判定の理由：Source の Files、Tables、Skipped(ファイルと行付き)の内容と、ORM では Files が空という説明が、型の定義と Analyze の処理に一致する。

## ブロック 5：正しい

```text
Applying statements is lenient. Alterations, index creations and comments that name an unknown table are ignored. A repeated CREATE TABLE is ignored with IF NOT EXISTS and otherwise replaces the earlier definition while keeping its original order. Dropping a table also removes its indexes.
```

判定の理由：未知のテーブルへの ALTER、CREATE INDEX、COMMENT は return で無視される。CREATE TABLE の再実行は IF NOT EXISTS なら無視、それ以外は順序を保って置き換え、DROP TABLE はインデックスも削除する。

## ブロック 6：正しい

```text
Tables are keyed by schema and name, and an unqualified name falls in the public schema. In MySQL sources, a foreign-key target without a schema instead refers to the referencing table's own schema, and column names are matched case-insensitively and normalized to their defined spelling.
```

判定の理由：key と schemaOf は既定で public を使い、MySQL では ref が参照元テーブルのスキーマを補う。col の EqualFold と canon により、列名の照合と綴りの正規化も記述どおり。

## ブロック 7：正しい

```text
MySQL index names are unique only within a table and are case-insensitive. An unnamed index takes its first column's name (or functional_index for an expression), with a numeric suffix from _2 on collision. An unnamed PostgreSQL index gets a name built from the table name, column identifiers and an idx suffix.
```

判定の理由：indexKey はテーブル名と小文字化した名前を鍵にし、addIndex は先頭列名か functional_index に _2 からの番号を付ける。PostgreSQL の無名インデックスは「テーブル名_識別子_idx」となり、記述どおり。

## ブロック 9：正しい

```text
Emission adds table and column nodes in table creation order, then index nodes in sorted key order, then foreign-key edges. Primary-key columns are forced to NOT NULL. A foreign key without referenced columns uses the target's primary key, and edges are added only when both column nodes exist.
```

判定の理由：emit は m.order 順にテーブルと列、sortedIndexes の鍵順にインデックス、最後に外部キーの辺を追加する。主キー列の NotNull 強制、参照列省略時の ref.pk の使用、両端ノードの存在確認も記述どおり。

