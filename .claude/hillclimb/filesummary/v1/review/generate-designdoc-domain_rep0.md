# generate-designdoc-domain（1 回目）

ソース：[internal/generate/designdoc/domain.go](../../../../../internal/generate/designdoc/domain.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 7 ブロック

## ブロック 2：細かい矛盾

```text
DomainCandidates returns types that are referenced from two or more packages, have methods, or are mapped to a table. They are ordered by reference count, then by ID.
```

判定の理由：「二つ以上のパッケージから参照される」という条件が不正確である。pkgs は型自身のパッケージを参照の有無によらず最初から含むため、自パッケージ内で参照されず他の一つのパッケージだけから参照される型も候補になり、この場合に主張が外れる。

```go
		pkgs := map[string]bool{dd.Package: true}
```

## ブロック 1：正しい

```text
This file builds the domain model page of the design wiki. It picks candidate domain types from the graph, resolves the types recorded in the domain registry, and renders a page with a class diagram and one section per type.
```

判定の理由：候補の選定(DomainCandidates)、registry の型の解決(DomainTypes)、クラス図と型ごとの節を持つページの組み立て(Domain)は、いずれもコードと一致する。

## ブロック 3：正しい

```text
Types in generated code and test files are excluded from the candidates. So are types treated as handler input or output: not mapped to a table, declared in the same file as a handler, and named with a suffix such as Request, Response or DTO.
```

判定の理由：testOrGenerated による除外と、テーブルに対応せずハンドラと同じファイルにあり入出力の末尾名を持つ型の除外は、コードのとおりである。

## ブロック 4：正しい

```text
DomainTypes reads the members of the registry and keeps only the IDs that exist in the graph as a type or interface, without duplicates. It returns nothing when the registry is nil.
```

判定の理由：DomainTypes は registry が nil なら nil を返し、members のうちグラフに実在する KindType か KindInterface の ID だけを重複なしで返す。

## ブロック 5：正しい

```text
Domain returns nil when there are no domain types. When there are more types than the diagram limit (MaxNodes, or 30 if unset), it draws those with the most references to and from other domain types and lists the rest below the diagram.
```

判定の理由：型がなければ nil を返す。上限は MaxNodes(0 以下なら 30)で、ドメイン型どうしの参照の多い順に描画し、残りは図の下に列挙する。

## ブロック 6：正しい

```text
Each type section gives the package and the source location of the definition, followed by any supplied descriptions and the other domain types it references. If a table page lookup is provided, it also links to the tables the type maps to.
```

判定の理由：各節はパッケージと定義位置、説明、参照するドメイン型の順に出力し、TablePage があれば対応するテーブルへのリンクも置く。

## ブロック 7：正しい

```text
DomainHeader returns the comment written at the top of domain.yaml. It says that editing the file changes the input of the next generation, that members may contain only type node IDs, and that types listed in excluded are not passed to the LLM as candidates.
```

判定の理由：DomainHeader が返すコメントの内容(書き換えが次の生成の入力になること、members は型のノード ID だけであること、excluded は候補として LLM に渡さないこと)と一致する。

