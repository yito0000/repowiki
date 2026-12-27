# generate-designdoc-architecture（1 回目）

ソース：[internal/generate/designdoc/architecture.go](../../../../../internal/generate/designdoc/architecture.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 2・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 3：重い矛盾

```text
Architecture returns nil when the graph has no packages. Otherwise it writes an introduction, a component dependency diagram and per-component sections when components exist, a package dependency diagram, and a table listing the in-repository packages each package imports.
```

判定の理由：パッケージの依存図を常に書くように述べているが、パッケージの数が上限（既定 30）を超え、かつコンポーネントがある場合は、図を描かず説明の段落だけを出す。上限超過は大きめのリポジトリで普通に起こる条件である。

```go
	case len(comps) > 0:
		p.para(lang.T("パッケージの数が図の上限を超えるので、コンポーネントの単位の図だけを載せる。"), all...)
```

## ブロック 5：重い矛盾

```text
The package diagram depends on size. Within the limit, every package is a node labeled with its relative directory and, when a page function is given, linked to its package page. Above the limit, the page shows only the component diagram if components exist; otherwise it folds packages by directory.
```

判定の理由：上限以内のときノードの名前が相対ディレクトリになるという主張が誤り。実際は shortenPathLabels を通すので、ほかと区別できる最短の末尾（例：internal/generate/designdoc は designdoc）になる。入れ子のディレクトリにあるパッケージという普通の条件で外れる。

```go
		src, ev := dependencyDiagram(g, shortenPathLabels(units), func(id string) string {
```

## ブロック 1：正しい

```text
This file builds the architecture design page of the wiki. It uses package import relationships to show how the repository is structured and which way dependencies point.
```

判定の理由：Architecture がパッケージの import の関係から、構成と依存の向きを示すページを組み立てており、記述どおり。

## ブロック 2：正しい

```text
ArchitectureInput carries the code graph, link helpers and a function that gives each package page's path. It also carries an optional component registry with per-component LLM descriptions and a converter for them, plus a node limit per diagram. A nil registry, as in --no-llm runs, disables component grouping, and a limit of zero or less falls back to DefaultMaxNodes (30).
```

判定の理由：ArchitectureInput の各フィールドと、limit <= 0 のとき DefaultMaxNodes(30) を使う処理、Components が nil なら束ねを使わない処理に一致する。

## ブロック 4：正しい

```text
Components come from the registry's units, keeping only members that are known packages and dropping empty units. Packages that are neither assigned to a unit nor excluded are collected into an unsorted component, and the components are ordered by ID.
```

判定の理由：既知のパッケージだけを残して空の単位を除き、未割り当てかつ除外されていないものを未分類にまとめ、ID 順に並べる処理と一致する。

## ブロック 6：正しい

```text
archPackages selects the package nodes that appear in the page, leaving out external test packages. packageDirLabel names a package by its directory relative to the repository root, using "." for the root.
```

判定の理由：archPackages は XTest のパッケージを除き、packageDirLabel は相対ディレクトリを返してルートでは "." を返すので、記述どおり。

## ブロック 7：正しい

```text
FoldByDirectory groups packages into units by directory prefix, dropping one level at a time from the deepest until the unit count fits the limit. If no depth above one fits, it returns the top-level grouping, which may still exceed the limit. Units that hide deeper directories get a trailing fold mark.
```

判定の理由：最深の段から一段ずつ減らして limit 以下になった段を返し、なければ limit を確かめずに group(1) を返す。深い階層を畳んだ単位には foldMark が付き、記述どおり。

## ブロック 8：正しい

```text
shortenPathLabels cuts each path-like label to the shortest trailing segments that distinguish it from the other units, keeping the fold mark and leaving the root "." unchanged. The reason is that GitHub truncates Mermaid node names at around 17 characters, which makes long paths with a shared prefix indistinguishable.
```

判定の理由：最短の区別できる末尾への短縮、畳んだ印の付け直し、"." を変えない処理、GitHub の 17 文字前後での切り詰めという理由が、コードとコメントに一致する。

## ブロック 9：正しい

```text
dependencyDiagram draws a left-to-right flowchart of units, with an arrow from one unit to another only when a package in the first imports a package in the second. Imports within a unit are omitted, and the member package IDs are returned as evidence for the diagram.
```

判定の理由："LR" のフローチャートで、別の単位への import だけを矢印にし、メンバーのパッケージ ID を根拠として返しており、記述どおり。

