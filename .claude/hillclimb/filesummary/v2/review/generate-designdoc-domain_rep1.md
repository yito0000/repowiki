# generate-designdoc-domain（2 回目）

ソース：[internal/generate/designdoc/domain.go](../../../../../internal/generate/designdoc/domain.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 6 ブロック

## ブロック 3：細かい矛盾

```text
DomainCandidates chooses the candidate types the LLM may pick from. A type qualifies if it is referenced from two or more packages, has methods, or maps to a table. Generated and test files are excluded, and handler input/output types with I/O-style name suffixes are dropped. Results are ordered by reference count, then by ID.
```

判定の理由：「二つ以上のパッケージから参照される」という条件が不正確である。pkgs は型自身のパッケージで初期化されるため、メソッドもテーブル対応もなく、自パッケージ内で参照されない型でも、他の一つのパッケージから参照されるだけで候補になる。

```go
		pkgs := map[string]bool{dd.Package: true}
```

## ブロック 1：正しい

```text
This file builds the domain model page of the design doc. It selects the central domain types from the LLM-curated registry, draws them as a class diagram, and lists each type's package, definition, references, and matching table.
```

判定の理由：Domain は registry の members から型を取り、クラス図と、型ごとのパッケージ・定義・参照する型・対応テーブルを出力しており、記述どおりである。

## ブロック 2：正しい

```text
DomainHeader returns the comment written at the top of domain.yaml, which tells users that edits to the file become the input of the next generation. DomainPath and DomainKey name the output page and the YAML key for the domain type list.
```

判定の理由：DomainHeader のコメント文の内容と、DomainPath・DomainKey の役割はコードと一致する。

## ブロック 4：正しい

```text
DomainTypes turns the members listed in the domain registry into a deduplicated list of type or interface node IDs that exist in the graph. A nil registry yields nothing, and Domain returns nil when no types remain, so no page is produced.
```

判定の理由：DomainTypes は nil の registry に nil を返し、実在する型かインターフェースの ID だけを重複なしで返す。Domain は型が 0 件なら nil を返す。

## ブロック 5：正しい

```text
The class diagram orders types by how many domain-to-domain references they have and caps the drawn set at a limit, defaulting to 30. Types beyond the limit are listed below the diagram instead of being drawn. Relations are shown with arrows for field and method-signature references and a diamond for embedding.
```

判定の理由：ドメイン型どうしの参照数による並び、既定 30 の上限、超過分の図の下への列挙、矢印とひし形の説明は、いずれもコードと一致する。

## ブロック 6：正しい

```text
DomainInput carries the graph, the registry, optional LLM-written descriptions per type, and callbacks that produce links to package and table pages. When a callback is nil, the corresponding links are left out, so the page can be built without them.
```

判定の理由：DomainInput のフィールドは記述どおりで、PackagePage や TablePage が nil のときは nil チェックにより該当するリンクが省かれ、ページは組み立てられる。

