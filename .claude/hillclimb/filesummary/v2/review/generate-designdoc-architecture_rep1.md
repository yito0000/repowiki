# generate-designdoc-architecture（2 回目）

ソース：[internal/generate/designdoc/architecture.go](../../../../../internal/generate/designdoc/architecture.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 8 ブロック

## ブロック 5：細かい矛盾

```text
Folding by directory starts at the deepest level and collapses one level at a time until the node count fits the limit. Folded nodes are marked with an ellipsis.
```

判定の理由：「ノード数が上限に収まるまで畳む」は常には成り立たない。最上位のディレクトリの数が上限を超えるまれな場合、深さ 1 で止まり、上限を超えたままの単位を返す。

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
Builds the architecture design page from the repository's package import graph. It returns nil when there are no packages to show.
```

判定の理由：Architecture は import の関係からページを組み立て、archPackages の結果が空なら nil を返すので、記述どおりである。

## ブロック 2：正しい

```text
Packages are taken from the graph in ID order, excluding external test packages.
```

判定の理由：archPackages は KindPackage のノードを順に取り、XTest のパッケージを除いて返す。ID の順であることもコメントと一致する。

## ブロック 3：正しい

```text
When a component registry is given, packages are grouped into components, with unclassified packages collected under an 'unsorted' group. Without a registry (for example with --no-llm), no grouping is done.
```

判定の理由：Components があればコンポーネントの単位を作り、どの単位にも属さず除外もされていないパッケージを registry.Unsorted にまとめる。nil ならコンポーネントの束ねは行わない。

## ブロック 4：正しい

```text
The package diagram is limited to a maximum node count, defaulting to 30. If there are more packages, the page shows a component-level diagram when components exist, or otherwise a diagram with packages folded by directory.
```

判定の理由：上限の初期値は 30 で、超えた場合は comps があればコンポーネントの図だけを載せ、なければディレクトリで畳んだ図を描く。switch の分岐と一致する。

## ブロック 6：正しい

```text
Diagram labels are shortened to the shortest trailing path segments that stay unique among the nodes. This is done because the GitHub renderer truncates long Mermaid node names, which would make paths with a common prefix indistinguishable.
```

判定の理由：shortenPathLabels は、ほかの単位と重ならない最短の末尾の要素まで名前を縮める。GitHub の描画が長い名前を切るという理由もコメントに書かれている。

## ブロック 7：正しい

```text
Dependency edges are drawn only from one unit to another when a package in the first imports a package in the second. Self-edges are not drawn.
```

判定の理由：dependencyDiagram は単位のメンバーの import の辺をたどり、行き先が別の単位（to != u.id）のときだけ矢印を加えるので、自己辺は描かれない。

## ブロック 8：正しい

```text
The page ends with an import table listing each package and the in-repository packages it imports, with links to their package pages.
```

判定の理由：ページの最後は「import の一覧」の表で、各パッケージと、それが import するリポジトリ内のパッケージを pkgLink でページへのリンクにして並べる。

