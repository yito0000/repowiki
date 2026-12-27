# generate-designdoc-database（1 回目）

ソース：[internal/generate/designdoc/database.go](../../../../../internal/generate/designdoc/database.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 8 ブロック

## ブロック 1：正しい

```text
Database builds the DB design page of the design wiki from the table nodes in the graph. It returns nothing when no table exists. Otherwise it returns the pages and the list of sources that were split into per-table pages, which is recorded for the next run.
```

判定の理由：テーブルのある出どころがなければ nil, nil を返し、それ以外はページと分割した出どころの一覧を返す。記録については関数のコメントに pages.yaml の split_databases に記録するとある。

## ブロック 2：正しい

```text
Each schema source (migrations, schema files, or ORM models) gets its own page. When there is more than one source, a top-level index page lists them and each source gets a subdirectory with its own page.
```

判定の理由：テーブルのある出どころごとに sourcePages がページを作り、複数あれば design/database.md に一覧を置き、各出どころは design/database/<slug>/index.md になる。

## ブロック 3：正しい

```text
A source is split into one page per table when it has more than the SplitTables threshold of 30 tables, unless the run is frozen. Sources that were split before stay split even if their table count drops.
```

判定の理由：split は recorded[s.ID] || (!in.Frozen && len(ts) > SplitTables) で決まり、SplitTables は 30 なので記述どおりである。

## ブロック 4：正しい

```text
DecideSplit returns the sources to split: recorded sources that still have tables, plus sources over the threshold. When frozen, over-threshold sources that were not recorded are held back and returned as a second list instead of being split.
```

判定の理由：DecideSplit の switch は、テーブルのある記録済みの出どころと閾値超えの出どころを split に入れ、frozen で未記録の閾値超えは held として二つめの戻り値で返す。

## ブロック 5：正しい

```text
The ER diagram shows up to MaxNodes tables, or DefaultMaxNodes when unset. Tables are ranked by how many foreign-key references they have. The remaining tables are listed below the diagram, and inferred foreign keys are drawn as dotted lines only when inference is enabled.
```

判定の理由：erDiagram は上限（未設定なら DefaultMaxNodes）まで外部キー参照の多い順に載せ、残りを図の下に並べる。推定の外部キーは InferForeignKeys のときだけ含まれ、点線になる。

## ブロック 6：正しい

```text
tableSection writes the definition of one table: its source location, comment, the Go types mapped to it, a column table with nullability, defaults and keys, optional LLM-written descriptions, and a list of indexes and constraints. Column and index nodes are read from the graph's containment edges, with columns in definition order.
```

判定の理由：tableSection は定義の場所、コメント、対応する型、列の表、任意の LLM の説明、インデックスと制約を書く。列とインデックスは EdgeContains から取得し、列は Position の順に並べる。

## ブロック 7：正しい

```text
sourcePages notes how many SQL statements could not be interpreted, such as functions, triggers, views, and DO blocks, and lists up to a fixed number of them. It states that these statements are not reflected in the table definitions.
```

判定の理由：sourcePages は Skipped の件数と、最大 maxListed 件の場所を示し、関数、トリガー、ビュー、DO ブロックなどでテーブル定義書には反映していないと書く。

## ブロック 8：正しい

```text
Small helpers support the page: sourceSlug and uniqueSlug turn source IDs into unique directory names, dbSource.tablePagePath builds the per-table page path, originLabel maps a schema origin to a display label, and typeLabel formats a Go type as package and type name.
```

判定の理由：sourceSlug と uniqueSlug、tablePagePath、originLabel、typeLabel の実装は、いずれも記述どおりの働きをする。

