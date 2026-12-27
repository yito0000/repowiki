# generate-designdoc-domain（2 回目）

ソース：[internal/generate/designdoc/domain.go](../../../../../internal/generate/designdoc/domain.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 8 ブロック

## ブロック 2：細かい矛盾

```text
DomainCandidates returns types in the repository that are referenced from two or more packages, have methods, or are mapped to a table. They are ordered by reference count, then by ID.
```

判定の理由：「二つ以上のパッケージから参照される」という条件が不正確で、コードは定義元パッケージを参照の有無によらず最初から数えるため、他の一つのパッケージから参照されるだけで候補になる。定義元パッケージ内で一度も参照されず、メソッドもテーブル対応もない型が、他の一パッケージだけから参照される場合に外れる。

```go
		pkgs := map[string]bool{dd.Package: true}
```

## ブロック 1：正しい

```text
This file builds the "Domain model" design page. It picks candidate domain types statically from the graph, reads back the chosen types from a registry, and renders them as a class diagram followed by a section for each type.
```

判定の理由：DomainCandidates がグラフから候補を静的に絞り、DomainTypes が registry の members を読み、Domain がクラス図と型ごとの節を順に組み立てており、記述どおり。

## ブロック 3：正しい

```text
Types in generated code and test files are left out of the candidates. So are types treated as handler input or output: not mapped to a table, located in the same file as a handler, and named with a suffix such as Request, Response or DTO.
```

判定の理由：testOrGenerated による除外と、テーブル非対応・ハンドラと同じファイル・入出力の接尾辞という三条件での除外は、コードと一致する。

## ブロック 4：正しい

```text
testOrGenerated relies on the flags of the file node in the graph. When the graph has no node for the file, it only checks for the _test.go suffix.
```

判定の理由：ファイルのノードがあれば Test と Generated のフラグを見て、ノードがなければ _test.go の接尾辞だけを調べており、記述どおり。

## ブロック 5：正しい

```text
DomainHeader returns the comment written at the top of domain.yaml. It says that edits become input to the next generation, that members may hold only type node IDs, and that types listed in excluded are not passed to the LLM as candidates.
```

判定の理由：DomainHeader が返すコメントの文言は、次の生成の入力になること、members は型のノード ID だけであること、excluded の型は LLM に渡さないことを述べており、一致する。

## ブロック 6：正しい

```text
DomainTypes returns the registry members that exist in the graph as a type or interface, without duplicates and in registry order. It returns nothing when the registry is nil.
```

判定の理由：Units と Members の順にたどり、実在する型かインターフェースだけを重複なしで返し、registry が nil なら nil を返すため、記述どおり。

## ブロック 7：正しい

```text
Domain returns nil when there are no domain types. Otherwise the class diagram holds the types with the most references among domain types, up to MaxNodes (30 if unset), and any remaining types are listed as text below it.
```

判定の理由：型がなければ nil を返し、ドメインの型どうしの参照の多い順に上限（MaxNodes が 0 以下なら 30）まで図に載せ、残りを図の下に箇条書きするため、記述どおり。

## ブロック 8：正しい

```text
Each type section, sorted by node ID, shows the package when known and a source link for the definition. It adds LLM descriptions, referenced domain types and links to mapped tables when the corresponding data and callbacks are available.
```

判定の理由：型の節は ID 順に並び、DeclData があればパッケージを示し、定義へのリンク、LLM の説明、参照するドメインの型、対応するテーブルへのリンクを条件に応じて加えるため、記述どおり。

