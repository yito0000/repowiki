# generate-designdoc-database（2 回目）

ソース：[internal/generate/designdoc/database.go](../../../../../internal/generate/designdoc/database.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 6 ブロック

## ブロック 6：細かい矛盾

```text
The source comments state that statements the parser could not interpret are skipped and listed on the page, since functions, triggers, views, and DO blocks are not reflected in the table definitions.
```

判定の理由：飛ばした文がページに列挙されるという主張は、件数が maxListed を超えると成り立たず、先頭の maxListed 件の場所だけを載せて残りは「ほか N 件」と件数で示す。また、この説明はソースのコメントではなく、ページに出力する文字列に書かれている。

```go
		for _, sk := range s.src.Skipped[:min(n, maxListed)] {
			where = append(where, mdLink(code(path.Base(sk.File)+":"+strconv.Itoa(sk.Line)), l.Source(p.Path, sk.File, sk.Line)))
		}
		list := lang.Join(where)
		if n > maxListed {
			list = lang.F("%s ほか %d 件", list, n-maxListed)
		}
```

## ブロック 1：正しい

```text
This file builds the database design page of the generated wiki. It turns the table definitions found in SQL schema sources into a page with an entity-relationship diagram and per-table definitions.
```

判定の理由：Database と sourcePages が、スキーマの出どころのテーブルから ER 図とテーブル定義を含む DB 設計のページを組み立てており、記述と一致する。

## ブロック 2：正しい

```text
Each schema source (migrations, schema files, or ORM models) gets its own table set. When there is more than one source, the page becomes an index that links to a page per source.
```

判定の理由：テーブルは td.Source ごとにまとめられ、出どころが 2 つ以上なら design/database.md は各出どころのページへのリンクを並べた表になる。

## ブロック 3：正しい

```text
The split decision is recorded so it stays stable across runs. A source is split into per-table pages when it was split before, or when it has more than SplitTables tables and the run is not frozen.
```

判定の理由：split の条件は recorded[s.ID] || (!in.Frozen && len(ts) > SplitTables) であり、分けた出どころは戻り値として返され、記録されるとコメントにもある。

## ブロック 4：正しい

```text
The entity-relationship diagram keeps the most referenced tables up to a node limit and lists the remaining tables below the diagram. Foreign keys inferred from column names are drawn as dotted relations, and only when inference is enabled.
```

判定の理由：erDiagram は外部キーの参照の多い順に上限までテーブルを載せ、残りを図の下に並べる。推定の外部キーは InferForeignKeys のときだけ含まれ、Dotted で描かれる。

## ブロック 5：正しい

```text
Each table section lists its source location, comment, mapped Go types, columns with nullability, defaults and keys, and indexes and constraints. Descriptions from the LLM are attached to the table or to individual columns.
```

判定の理由：tableSection は定義の場所、コメント、対応する型、列（NULL、既定値、キー）、インデックスと制約を出力し、LLM の説明を Target に応じてテーブルか列に付ける。

