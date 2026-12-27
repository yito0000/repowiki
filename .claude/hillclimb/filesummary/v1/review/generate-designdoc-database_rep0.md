# generate-designdoc-database（1 回目）

ソース：[internal/generate/designdoc/database.go](../../../../../internal/generate/designdoc/database.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 8 ブロック

## ブロック 1：正しい

```text
This file builds the database design pages of the wiki from the tables in the code graph. It produces an ER diagram and table definitions for each schema source, meaning each database.
```

判定の理由：Database と sourcePages が、グラフのテーブルから出どころごとに ER 図とテーブル定義を組み立てており、記述と一致する。

## ブロック 2：正しい

```text
Database groups tables by their schema source, ignores sources without tables, and returns nil when there are no tables. With more than one source, it writes an index page that lists each source, and gives each source its own directory with a unique slug. It also returns the sorted IDs of the sources that were split into per-table pages.
```

判定の理由：テーブルのない出どころは読み飛ばし、一つもなければ nil を返す。複数なら一覧ページと一意なスラッグのディレクトリを作り、分けた出どころの ID をソートして返す。

## ブロック 3：正しい

```text
A source is split into one page per table if it was recorded as split before, or if it has more than 30 tables and the run is not frozen. A previously split source stays split even when its table count drops.
```

判定の理由：split の条件は recorded[s.ID] || (!in.Frozen && len(ts) > SplitTables) で、SplitTables は 30 なので記述どおりである。

## ブロック 4：正しい

```text
DecideSplit returns the sources to split into per-table pages. As a second result, it returns the sources that exceed the threshold but were held back because the run is frozen.
```

判定の理由：DecideSplit は分ける出どころ split と、閾値を超えたが frozen のために分けなかった held を返す。

## ブロック 5：正しい

```text
Each source page states where its schema came from, such as migrations, a schema file or ORM models. It also reports statements that could not be parsed and were skipped, linking to them in the source up to a listing limit. Table definitions appear on the same page, or on separate pages linked from a table list when the source is split.
```

判定の理由：sourcePages は出どころの種類を示し、飛ばした文を maxListed 件までリンクする。テーブル定義は同じページか、分割時は一覧からリンクした別ページに置く。

## ブロック 6：正しい

```text
The ER diagram shows only primary key and foreign key columns. When there are more tables than the node limit, it keeps those with the most foreign key references and lists the rest below the diagram.
```

判定の理由：erDiagram は PK か FK のキーがある列だけを属性に加える。上限を超えると参照の多い順に残し、残りを図の下に並べる。

## ブロック 7：正しい

```text
Inferred foreign keys are included only when inference is enabled. They are drawn as dotted lines in the diagram and marked as inferred in the column table.
```

判定の理由：foreignKeys は infer が偽なら推定の辺を除く。図では Dotted に d.Inferred を渡し、列の表では「（推定）」を付ける。

## ブロック 8：正しい

```text
Each table section links to the definition and lists the Go types mapped to the table. It then shows its columns, indexes and constraints. LLM-written descriptions of the table and its columns are added when available; without them, only the schema comments appear.
```

判定の理由：tableSection は定義へのリンク、対応する型、列、インデックスと制約を書く。LLM の説明は Descriptions と LLMBlock があるときだけ加わり、なければコメントだけになる。

