# generate-designdoc-domain（2 回目）

ソース：[internal/generate/designdoc/domain.go](../../../../../internal/generate/designdoc/domain.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 7 ブロック

## ブロック 2：細かい矛盾

```text
DomainCandidates returns candidate type IDs ordered by number of references, with ties broken by ID. A type qualifies if it is referenced from two or more packages, has methods, or maps to a table. Types in generated code or test files are dropped.
```

判定の理由：「二つ以上のパッケージから参照される」という条件が不正確。pkgs は型自身のパッケージで初期化されるため、自パッケージ内からの参照がなく、他の一つのパッケージだけから参照される型でも len(pkgs) >= 2 を満たして候補になる。

```go
		pkgs := map[string]bool{dd.Package: true}
```

## ブロック 1：正しい

```text
This file builds the domain model page of the design document. It selects candidate domain types statically, reads the types fixed in domain.yaml, and renders a class diagram plus a per-type section.
```

判定の理由：候補の静的な選定(DomainCandidates)、domain.yaml のレジストリからの型の取得(DomainTypes)、クラス図と型ごとの節の描画(Domain)は、いずれもコードと一致する。

## ブロック 3：正しい

```text
A type with no table mapping that lives in the same file as an endpoint handler and has an I/O-style name suffix such as Request, Response or DTO is excluded as a handler input/output type. The name must be longer than the suffix itself.
```

判定の理由：!table && handlerFiles[...] && hasIOSuffix(...) で除外され、hasIOSuffix は len(name) > len(s) を要求するので、記述どおりである。

## ブロック 4：正しい

```text
DomainTypes collects the members of the domain registry that exist in the graph as type or interface nodes, removing duplicates. It returns nil when the registry is nil.
```

判定の理由：DomainTypes は r が nil なら nil を返し、グラフに実在する KindType か KindInterface のメンバーだけを seen で重複を除いて集める。

## ブロック 5：正しい

```text
Domain returns nil when there are no domain types. Otherwise it orders types by how many type-reference edges connect them to other domain types, and caps the diagram at MaxNodes, defaulting to 30. Types over the cap are listed as items instead of being drawn.
```

判定の理由：型がなければ nil を返し、ドメインの型どうしの EdgeTypeRef の次数の多い順に並べ、MaxNodes(0 以下なら 30)で図を制限し、超えた型を箇条書きにする点がコードと一致する。

## ブロック 6：正しい

```text
Each type gets a section listing its package and definition link, any LLM-written descriptions, the domain types it references, and the tables it maps to. Table links appear only when TablePage returns a path.
```

判定の理由：型ごとの節にパッケージと定義リンク、LLM の説明、参照するドメインの型、対応するテーブルを出し、TablePage が空のパスを返すとテーブルの項目を出さない点がコードと一致する。

## ブロック 7：正しい

```text
DomainHeader supplies the comment written at the top of domain.yaml. It says the file holds the central types repowiki chose from candidates, that edits feed the next generation, and that excluded types are not passed to the LLM as candidates.
```

判定の理由：DomainHeader が返すコメントの文面は、候補から選んだ中心の型であること、書き換えが次の生成の入力になること、excluded の型を候補として LLM に渡さないことを述べており、記述と一致する。

