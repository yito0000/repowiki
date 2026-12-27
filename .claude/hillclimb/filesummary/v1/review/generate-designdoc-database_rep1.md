# generate-designdoc-database（2 回目）

ソース：[internal/generate/designdoc/database.go](../../../../../internal/generate/designdoc/database.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 8 ブロック

## ブロック 1：正しい

```text
This file builds the database design pages of the wiki from the table, column and index nodes in the graph. For each schema source it produces an ER diagram and table definitions.
```

判定の理由：Database と sourcePages がグラフのテーブル・列・インデックスのノードから、出どころごとに ER 図とテーブル定義を組み立てており、記述どおりである。

## ブロック 2：正しい

```text
Database groups tables by schema source and ignores sources without tables. It returns nil when no tables exist. With more than one source, it adds an index page listing each source with its origin and table count, and gives each source its own directory.
```

判定の理由：テーブルのない出どころは continue で飛ばし、一つもなければ nil, nil を返す。複数の出どころがあれば、種類とテーブル数を載せた一覧ページと出どころごとのディレクトリを作る。

## ブロック 3：正しい

```text
A source is split into one page per table when it has more than SplitTables (30) tables, unless the run is frozen. A source recorded as split before stays split even if its table count drops.
```

判定の理由：split の条件は recorded[s.ID] || (!in.Frozen && len(ts) > SplitTables) で、SplitTables は 30 なので、記述と一致する。

## ブロック 4：正しい

```text
DecideSplit returns the sources to split into per-table pages. It also returns the sources that were not split only because the run is frozen.
```

判定の理由：DecideSplit は分ける出どころ split と、閾値を超えたが frozen のために分けなかった held を返す。

## ブロック 5：正しい

```text
Each source page states how the schema was assembled, for example from migrations or from ORM struct tags. It also reports statements that were skipped as uninterpretable, linking to their source locations up to a listing limit.
```

判定の理由：sourcePages は出どころの種類に応じた組み立て方を書き、飛ばした文の数と、maxListed 件までのソース位置へのリンクを載せる。

## ブロック 6：正しい

```text
The ER diagram shows only primary key and foreign key columns. When tables exceed the node limit, those with the most foreign key references are drawn and the rest are listed below the diagram.
```

判定の理由：erDiagram は PK か FK のキーを持つ列だけを属性に加え、上限を超えると参照の多い順に載せて、残りを図の下に並べる。

## ブロック 7：正しい

```text
Inferred foreign keys are included only when InferForeignKeys is set. They are drawn as dotted relations and marked as inferred in the column table.
```

判定の理由：foreignKeys は infer が偽なら推定の辺を除く。図では Dotted: d.Inferred で点線になり、列の表では「（推定）」が付く。

## ブロック 8：正しい

```text
Each table section links to the definition and lists the mapped Go types, the columns in definition order, and the indexes and constraints. When LLM descriptions are available, it adds the table's purpose and the purpose of its columns.
```

判定の理由：tableSection は定義へのリンク、対応する型、Position 順の列、インデックスと制約を書き、LLM の説明があればテーブルと列の用途を加える。

