# generate-designdoc-database（2 回目）

ソース：[internal/generate/designdoc/database.go](../../../../../internal/generate/designdoc/database.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
This file builds the database design page of the design document. It turns table, column and index nodes from the graph into an ER diagram and table definitions. It returns no page when the graph has no tables.
```

判定の理由：Database はグラフのテーブル・列・インデックスのノードから ER 図とテーブル定義を組み立て、テーブルのある出どころがなければ nil を返すので、記述どおりである。

## ブロック 2：正しい

```text
Tables are grouped by schema source. With several sources, an index page lists them and each source gets its own page under a slug-named directory. With one source, the page is written at the default database path.
```

判定の理由：出どころが複数なら DatabasePath に一覧ページを置き、各出どころを design/database/<slug>/index.md に出す。一つなら DatabasePath に出すので、記述どおりである。

## ブロック 3：正しい

```text
A source is split into one page per table when it was recorded as split earlier, or when its table count exceeds the SplitTables threshold of 30 and frozen mode is off. Database returns the split source IDs so they can be recorded. DecideSplit makes the same decision from the graph and also returns the sources held back because of frozen mode.
```

判定の理由：分割の条件は「記録済み、または frozen でなくテーブル数が 30 を超える」で、Database は分けた出どころの ID を返す。DecideSplit も同じ条件で判定し、frozen のために分けなかった出どころを二つめの戻り値で返す。

## ブロック 4：正しい

```text
The per-source page states the origin: golang-migrate, goose, schema file or ORM model. It also reports how many migrations were applied and lists skipped statements with source links. The list is capped, and the rest is summarized as a count.
```

判定の理由：sourcePages は originLabel で出どころの種類を示し、マイグレーションの場合は本数を書く。飛ばした文はソースへのリンク付きで maxListed 件まで並べ、残りは件数で示す。

## ブロック 5：正しい

```text
The ER diagram keeps at most the node limit of tables, ordered by how often they appear in foreign keys. Tables left out are listed under the diagram. Column attributes are shown only for primary and foreign keys. Inferred foreign keys are drawn dotted, and only when inference is enabled.
```

判定の理由：erDiagram は外部キーの参照数の多い順に上限まで載せ、残りを図の下に並べる。属性は PK と FK の列だけで、推定の外部キーは InferForeignKeys のときだけ点線で描く。

## ブロック 6：正しい

```text
Each table section lists the definition location, the comment and the mapped Go types. It then lists columns with type, nullability, default and keys, and finally indexes and constraints. LLM-written descriptions are added only when provided. Without them, only comments appear.
```

判定の理由：tableSection は定義の場所、コメント、対応する型、列の表、インデックスと制約の順に書く。LLM の説明は Descriptions と LLMBlock が与えられたときだけ加わり、なければ説明はコメントだけになる。

