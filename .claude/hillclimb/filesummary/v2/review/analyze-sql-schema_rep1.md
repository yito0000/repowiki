# analyze-sql-schema（2 回目）

ソース：[internal/analyze/sql/schema.go](../../../../../internal/analyze/sql/schema.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
schema.go is the core of the SQL analyzer: it replays parsed DDL statements in order against an in-memory model of tables, columns, and indexes, then writes the result into the repository graph as table, column, and index nodes with foreign-key edges.
```

判定の理由：apply と alter が文を順にメモリ上の model に適用し、emit がテーブル、列、インデックスのノードと外部キーの辺をグラフに足しており、記述と一致する。

## ブロック 2：正しい

```text
Analyze is the entry point. It finds migration sources, picks a parser per source (PostgreSQL by default, MySQL when the files look like MySQL), and falls back to ORM struct tags when no SQL is found.
```

判定の理由：findSources で出どころを探し、既定は PGParser、isMySQL が真のファイルがあれば MySQLParser を選び、出どころがなければ ormTables を使うので正しい。

## ブロック 3：正しい

```text
Analyze replays each statement of a source file by file, then calls emit. If no migration sources exist, it reads ORM tables from the graph, then applies type mapping and foreign-key inference to the whole graph.
```

判定の理由：ファイルごとに文を apply してから emit を呼び、specs が空なら ormTables を呼び、最後に mapTypes と inferForeignKeys を g に対して実行しており、記述と一致する。

## ブロック 4：正しい

```text
The model keeps tables keyed by schema and name, with a declared order, and a separate index map. For MySQL, index keys include the table name and are case-insensitive, and column names are matched case-insensitively. Dropped tables take their indexes with them.
```

判定の理由：tables、order、indexes の構成、MySQL の indexKey のテーブル名と小文字化、col の EqualFold、DropTable でのインデックス削除のいずれもコードで確認できる。

## ブロック 5：正しい

```text
ALTER TABLE actions are applied to the model rather than the graph. They cover adding, dropping, modifying, and renaming columns, constraints, and indexes, and MySQL-specific rules such as removing dropped columns from indexes and renaming references in other tables.
```

判定の理由：alter は model だけを変更し、列、制約、インデックスに対する追加、削除、変更、改名の各操作を扱う。MySQL での消した列のインデックスからの除去と、他テーブルの参照の改名も実装されている。

## ブロック 6：正しい

```text
Column placement honors FIRST and AFTER clauses, and index names are generated when missing: MySQL uses the first column name with numeric suffixes for collisions, and PostgreSQL uses table_columns_idx. Functional indexes without a plain leading column get a fallback name.
```

判定の理由：place が FIRST と AFTER を処理し、名前のないインデックスは MySQL では先頭列名と _2 からの番号、PostgreSQL では テーブル名_列名_idx になる。先頭が式の場合の functional_index もコードにある。

## ブロック 7：正しい

```text
emit writes table nodes with their columns (contained by the table) and index nodes, using deterministic ordering. It adds foreign-key edges only when both the referencing and referenced column nodes exist, so dangling references are skipped silently.
```

判定の理由：emit は m.order と sortedIndexes の決まった順でノードを足し、外部キーの辺は両端の列ノードがあるときだけ張り、なければ continue で黙って飛ばす。

