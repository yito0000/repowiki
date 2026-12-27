# generate-designdoc-database（1 回目）

ソース：[internal/generate/designdoc/database.go](../../../../../internal/generate/designdoc/database.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 2：重い矛盾

```text
Database groups tables by schema source. With one source, everything goes on a single page. With several sources, an index page links to one page per source. The second return value lists the sources that were split into per-table pages, so they can be recorded.
```

判定の理由：「出どころが一つなら全部が一つのページに載る」という主張が誤り。出どころが一つでも、テーブルが 30 を超える（frozen でない）か前回分割の記録がある場合は、sourcePages が索引のページに加えてテーブルごとのページを返す。

```go
	pages := []*Page{p}
	p.heading(2, lang.Plural("テーブル"))
	p.header(lang.T("テーブル"), lang.T("列の数"), lang.T("コメント"))
	for _, t := range s.tables {
		td, _ := graph.Data[*graph.TableData](t)
		tp := &Page{Path: s.tablePagePath(t)}
		tp.heading(1, td.DisplayName())
		tableSection(tp, in, t, 0)
		pages = append(pages, tp)
```

## ブロック 1：正しい

```text
This file builds the database design page of the design document. It turns the table, column and index nodes in the graph into an ER diagram and table definitions, and it returns no page when the repository has no tables.
```

判定の理由：テーブル・列・インデックスのノードから ER 図とテーブル定義を組み立て、テーブルがなければ Database は nil, nil を返すので、記述どおりである。

## ブロック 3：正しい

```text
A source is split into per-table pages if it was recorded as split earlier, or if it has more than SplitTables (30) tables and the frozen flag is off. DecideSplit makes this decision on its own. It returns the sources to split and the sources it held back because of frozen.
```

判定の理由：分割の条件（記録済み、または 30 超かつ frozen でない）と、DecideSplit が分割する出どころと frozen で保留した出どころを返すことは、コードと一致する。

## ブロック 4：正しい

```text
With several sources, each source gets a directory named from a slug of its ID. sourceSlug lowercases the ID and collapses non-alphanumeric runs into hyphens. uniqueSlug adds a numeric suffix when two slugs collide.
```

判定の理由：複数の出どころでは design/database/ の下に slug のディレクトリを使い、sourceSlug の小文字化とハイフンへの集約、uniqueSlug の連番付与もコードと一致する。

## ブロック 5：正しい

```text
sourcePages writes the page for one source. It gives an intro that depends on the origin: migrations, a schema file or ORM models. It lists statements that could not be parsed, with source links and a cap on how many are shown. Then it adds the ER diagram and either inline table sections or an index table that links to per-table pages.
```

判定の理由：出どころの種類に応じた導入文、maxListed までのリンク付きの飛ばした文の一覧、ER 図、その後のテーブル定義または索引表という構成は、sourcePages のとおりである。

## ブロック 6：正しい

```text
erDiagram collects foreign-key relations and ranks tables by how many references they have. It draws only the top tables up to the limit, which defaults to DefaultMaxNodes, and lists the remaining tables below the diagram. Only key columns (PK and FK) appear as attributes. Inferred foreign keys are drawn dotted, and only when inference is enabled.
```

判定の理由：参照数による順位付け、DefaultMaxNodes を既定とする上限、残りのテーブルの列挙、PK/FK の列だけの属性、推定の外部キーの点線表示は、いずれも erDiagram と foreignKeys のコードと一致する。

## ブロック 7：正しい

```text
tableSection writes one table's definition. It covers the defining source link, the comment, optional LLM-written descriptions, the Go types that map to the table, a column table, and a table of indexes and constraints. At level 0 it omits the heading, which is the per-table page case. Without LLM descriptions it shows only comments.
```

判定の理由：定義元のリンク、コメント、LLM の説明、対応する型、列の表、インデックスと制約の表を書き、level 0 でテーブルの見出しを省くことは tableSection のとおりである。LLM の説明がなければ、説明としてはコメントだけが載る。

