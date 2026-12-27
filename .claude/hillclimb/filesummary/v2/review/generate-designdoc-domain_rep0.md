# generate-designdoc-domain（1 回目）

ソース：[internal/generate/designdoc/domain.go](../../../../../internal/generate/designdoc/domain.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 2：重い矛盾

```text
DomainCandidates lists the types that may be offered to the LLM as domain types. A type qualifies if two or more packages reference it, it has methods, or it maps to a table. Generated and test types are excluded, as are input and output types of handlers that do not map to a table.
```

判定の理由：「二つ以上のパッケージから参照される」という条件が誤り。pkgs には型自身のパッケージが参照の有無に関係なく最初から入るため、メソッドもテーブル対応もない型が他の一つのパッケージだけから参照される場合でも候補になる。

```go
		pkgs := map[string]bool{dd.Package: true}
```

## ブロック 1：正しい

```text
This file builds the domain model page of the design wiki. It takes the domain types chosen for the repository, draws them in a class diagram, and gives each type its own section with its package, source link, description, referenced domain types, and linked database table.
```

判定の理由：Domain はクラス図と、型ごとのパッケージ・定義へのリンク・説明・参照するドメイン型・対応テーブルの節を組み立てており、記述どおりである。

## ブロック 3：正しい

```text
DomainTypes reads the members listed in the domain registry and keeps only those that exist in the graph as type or interface nodes. Duplicates are removed. If the registry is nil, it returns nothing.
```

判定の理由：DomainTypes は nil なら nil を返し、グラフに実在する KindType か KindInterface のメンバーだけを seen で重複を除いて返す。

## ブロック 4：正しい

```text
The class diagram orders types by how many references they have among the domain types. If there are more types than the node limit (30 by default), the extra types are left out of the diagram and listed as plain items with a note about the limit.
```

判定の理由：ドメイン型どうしの参照数 degree の多い順に並べ、上限(MaxNodes が 0 以下なら 30)を超えた型は図から外し、上限についての注記と箇条書きで示している。

## ブロック 5：正しい

```text
Each domain type gets a heading with its package, a link to its definition, the LLM-written description if one exists, a list of other domain types it references, and links to the database table pages it maps to when a table page resolver is provided.
```

判定の理由：型ごとの見出し、パッケージ、定義リンク、LLM の説明、参照するドメイン型、TablePage がある場合のテーブルページへのリンクは、いずれもコードと一致する。

## ブロック 6：正しい

```text
DomainHeader returns the comment placed at the top of the domain YAML file. It explains that edits to the file become input for the next generation, that members may only contain type node IDs, and that excluded types are not passed to the LLM as candidates.
```

判定の理由：DomainHeader の返すコメント文字列は、書き換えが次の生成の入力になること、members は型のノード ID だけであること、excluded の型は LLM に渡さないことを述べており、記述と一致する。

## ブロック 7：正しい

```text
Domain returns nil when no domain types exist, so no page is created in that case. The page is also skipped when the domain registry is absent, as with the no-LLM mode.
```

判定の理由：DomainTypes は registry が nil なら nil を返し、Domain は型が 0 件なら nil を返す。DomainInput のコメントも、nil は --no-llm の場合だとしている。

