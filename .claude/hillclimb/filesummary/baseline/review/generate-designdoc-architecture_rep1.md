# generate-designdoc-architecture（2 回目）

ソース：[internal/generate/designdoc/architecture.go](../../../../../internal/generate/designdoc/architecture.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 8 ブロック

## ブロック 5：細かい矛盾

```text
When there are more packages than the limit, the page picks one of two fallbacks. With components, it draws only the component diagram. Without components, it uses FoldByDirectory. That function removes directory levels one at a time, from the deepest, and returns the first grouping whose node count fits the limit. Folded units get a marker suffix on their label.
```

判定の理由：FoldByDirectoryが上限に収まる最初の段を返すという記述は、最上位ディレクトリの数がlimitを超える場合に成り立たない。その場合は上限を超えていても、深さ1の単位をそのまま返す。

```go
	for depth := maxDepth; depth > 1; depth-- {
		if us := group(depth); len(us) <= limit {
			return us
		}
	}
	return group(1)
```

## ブロック 1：正しい

```text
This file builds the architecture design page. It shows the repository's structure and the direction of dependencies, based on how packages import each other. It returns nil when the repository has no packages.
```

判定の理由：importの関係から構成と依存の向きを示すページを組み立て、対象パッケージが0件ならnilを返すという記述はコードと一致する。

## ブロック 2：正しい

```text
The page can contain a component-level dependency diagram, a package-level diagram, a per-component section with package links and descriptions, and a table of each package's imports. Components are only used when a component registry is supplied, so the no-LLM mode skips them.
```

判定の理由：コンポーネント図、パッケージ図、コンポーネントごとの節、importの表があり、in.Componentsがnilならコンポーネントを使わない点もコードどおりである。

## ブロック 3：正しい

```text
ArchitectureInput carries the graph, link helper, package-page resolver, optional component registry, per-component descriptions, an LLM-block converter and a node limit. A MaxNodes of 0 or less falls back to the default of 30.
```

判定の理由：ArchitectureInputのフィールドの説明は正しく、MaxNodesが0以下ならDefaultMaxNodes(30)になる。

## ブロック 4：正しい

```text
The diagram input is a unit, which groups packages into one diagram node. archPackages selects the packages to show and leaves out external test packages. packageDirLabel labels a package by its directory relative to the repository root, using a dot for the root.
```

判定の理由：unitの役割、archPackagesがXTestを除くこと、packageDirLabelがルートを"."とすることはいずれもコードと一致する。

## ブロック 6：正しい

```text
shortenPathLabels shortens each path-like label to the shortest trailing path segments that stay unique among all units. The comments say this is because GitHub truncates Mermaid node names at about 17 characters, which makes long paths with a shared prefix hard to tell apart. The root label and the fold marker are preserved.
```

判定の理由：ほかの単位と区別できる最短の末尾にすること、コメントにある17文字前後で切られるという理由、ルートと畳んだ印の扱いはコードと一致する。

## ブロック 7：正しい

```text
dependencyDiagram builds a left-to-right flowchart. An arrow from A to B is drawn only if some package in A imports a package in B, and self-edges are skipped. It returns the diagram together with the member package IDs as evidence, and it can attach a description page to each node.
```

判定の理由：LRのフローチャートで、importがあるときだけ矢印を描き、自己辺を除く。メンバーのIDを根拠として返し、pageOfでページを付けられる点も正しい。

## ブロック 8：正しい

```text
Components come from the registry units, restricted to packages that appear in the diagram. Packages that belong to no unit and are not excluded are collected into an unsorted component. Components are then sorted by ID.
```

判定の理由：レジストリの単位をbyIDにあるパッケージに絞り、どの単位にも属さず除外もされていないものを未分類にまとめ、IDの順に並べる処理はコードどおりである。

