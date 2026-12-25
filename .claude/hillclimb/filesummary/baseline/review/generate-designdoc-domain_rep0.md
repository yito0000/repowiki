# generate-designdoc-domain（1 回目）

ソース：[internal/generate/designdoc/domain.go](../../../../../internal/generate/designdoc/domain.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 6 ブロック

## ブロック 2：細かい矛盾

```text
DomainCandidates returns type IDs ordered by reference count, with ties broken by ID. A type qualifies if two or more packages reference it, it has methods, or it maps to a table. Types in test or generated files are dropped. So are handler-file types with an input/output name suffix such as Request or Response that do not map to a table.
```

判定の理由：「二つ以上のパッケージから参照される」という条件が不正確で、コードは定義元パッケージを最初から pkgs に数えるため、他の一つのパッケージから参照されるだけで候補になる。定義元パッケージ内では参照されず、外部の一つのパッケージだけが参照する、メソッドもテーブル対応もない型の場合に主張が外れる。

```go
		pkgs := map[string]bool{dd.Package: true}
```

## ブロック 1：正しい

```text
This file builds the domain model page of the design document. It chooses candidate domain types statically from the code graph, reads the type list that was fixed in domain.yaml, and renders a class diagram plus a per-type description.
```

判定の理由：候補の静的な絞り込み、domain.yaml 由来の型一覧(Registry)の利用、クラス図と型ごとの説明の出力は、いずれもコードと一致する。

## ブロック 3：正しい

```text
DomainTypes keeps only the members listed in the domain registry that exist in the graph as a type or interface node. It removes duplicates and returns nil when no registry is given.
```

判定の理由：DomainTypes は、グラフに実在する KindType か KindInterface の members だけを重複なしで返し、registry が nil なら nil を返す。

## ブロック 4：正しい

```text
Domain returns nil when there are no domain types, for example under --no-llm. Otherwise it orders types by how many type-reference edges they share with other domain types. It draws at most MaxNodes of them, with a default of 30, and lists the rest as items under a note that the diagram limit was exceeded.
```

判定の理由：型がなければ nil を返し、ドメインの型どうしの参照の次数順に並べ、MaxNodes(0 以下なら 30)まで描いて残りを注記の下に項目として並べる点は、コードと一致する。

## ブロック 5：正しい

```text
For each type, the page gives its package, a source link to the definition, and any LLM-written description blocks supplied through DomainInput. It also lists the domain types it references and links to the DB design page of any table it maps to.
```

判定の理由：型ごとにパッケージ、定義へのリンク、LLM の説明ブロック、参照するドメインの型、対応するテーブルの DB 設計ページへのリンクを出しており、コードと一致する。

## ブロック 6：正しい

```text
DomainHeader supplies the comment written at the top of domain.yaml. It says the file holds the central types chosen by repowiki and that edits become input to the next generation.
```

判定の理由：DomainHeader が返すコメントは、repowiki が選んだ中心の型であることと、書き換えると次の生成の入力になることを述べており、記述と一致する。

