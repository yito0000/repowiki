# generate-designdoc-architecture（1 回目）

ソース：[internal/generate/designdoc/architecture.go](../../../../../internal/generate/designdoc/architecture.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 10 ブロック

## ブロック 6：細かい矛盾

```text
FoldByDirectory collapses packages by directory depth, starting from the deepest level and moving up one level at a time, and returns the first grouping whose unit count fits within the limit.
```

判定の理由：「上限に収まる最初の段を返す」という主張は、最上位の段まで畳んでも単位の数が limit を超える場合に成り立たない。その場合は上限を確かめずに group(1) を返す。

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
This file builds the architecture design page, which shows how the repository's packages depend on each other through their import relationships.
```

判定の理由：Architecture が import の辺からパッケージ間の依存を示すページを組み立てており、記述どおりである。

## ブロック 2：正しい

```text
The page is titled as the architecture design document and states that it shows the repository structure and dependency direction from package imports.
```

判定の理由：見出し「アーキテクチャ設計」と、import の関係から構成と依存の向きを示すという段落がコードにある。

## ブロック 3：正しい

```text
Architecture returns nil when the graph contains no packages, excluding external test packages, and otherwise assembles the page.
```

判定の理由：archPackages が XTest のパッケージを除き、結果が空なら Architecture は nil を返す。

## ブロック 4：正しい

```text
When component groupings are supplied, the page draws a component-level dependency diagram first; without them (no-LLM mode), it skips grouping and only shows packages.
```

判定の理由：Components があり単位ができればコンポーネント間の図を先に描き、nil なら束ねを使わずパッケージ側の節だけを出す。

## ブロック 5：正しい

```text
If the package count is within the node limit, the package diagram uses short relative directory labels; above the limit, it uses component units if available or folds packages by directory depth.
```

判定の理由：上限以内なら短縮した相対ディレクトリ名で描き、超えればコンポーネントの単位の図だけを載せるか、ディレクトリの階層で畳む。switch の分岐と一致する。

## ブロック 7：正しい

```text
shortenPathLabels shortens path-style labels to the shortest unique trailing segments, because the diagram renderer truncates long names and identical prefixes would become indistinguishable.
```

判定の理由：末尾の要素を一つずつ増やし、ほかの単位と区別できる最短の末尾を名前にしている。理由もコメントの説明と一致する。

## ブロック 8：正しい

```text
dependencyDiagram draws an arrow from one unit to another only when a package in the first unit imports a package in the second, and it builds a left-to-right flowchart.
```

判定の理由：メンバーの import の辺が別の単位に向くときだけ矢印を加え、FlowchartDiagram を "LR" で呼んでいる。

## ブロック 9：正しい

```text
The import list table at the end of the page lists each package with the other in-repository packages it imports, with links to their package pages.
```

判定の理由：最後の節で各パッケージと、それが import するリポジトリ内のパッケージを、pkgLink によるページへのリンク付きで表にしている。

## ブロック 10：正しい

```text
The file defines the unit type, a diagram node grouping one or more packages, and the input struct that carries the graph, links, page paths, component registry, LLM descriptions, and node limit.
```

判定の理由：unit 型と ArchitectureInput の各フィールド（グラフ、リンク、ページのパス、コンポーネント、説明、ノード数の上限）が記述と一致する。

