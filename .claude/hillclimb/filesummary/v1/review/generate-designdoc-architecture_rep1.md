# generate-designdoc-architecture（2 回目）

ソース：[internal/generate/designdoc/architecture.go](../../../../../internal/generate/designdoc/architecture.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
This file builds the architecture design page of the wiki. From the package import relationships in the graph, it shows how the repository is structured and which way dependencies point.
```

判定の理由：Architecture は design/architecture.md のページを組み立て、import の関係から構成と依存の向きを示しており、記述どおりである。

## ブロック 2：正しい

```text
ArchitectureInput carries the graph, link resolution, a function giving each package page path, and the component registry with per-component descriptions. A nil registry (the --no-llm case) means no component grouping. A maximum node count of 0 falls back to DefaultMaxNodes, which is 30.
```

判定の理由：ArchitectureInput のフィールドとコメント、および limit <= 0 のとき DefaultMaxNodes（30）を使う処理と一致する。

## ブロック 3：正しい

```text
Architecture returns nil when there are no packages. External test packages are left out of the set it works on.
```

判定の理由：archPackages が XTest のパッケージを除き、結果が空なら Architecture は nil を返す。

## ブロック 4：正しい

```text
When a component registry is given, packages are grouped by component. Packages that are neither assigned nor excluded go into an "unsorted" group. The page then gets a component dependency diagram and a section for each component with package links and any LLM-written description.
```

判定の理由：UnitOf が空で IsExcluded でないパッケージは未分類にまとめられ、コンポーネントの依存図と、リンクと説明を持つ各節が出力される。

## ブロック 5：正しい

```text
The package-level diagram depends on size. Within the limit, each package is a node linked to its page. Over the limit, the diagram is omitted if component groups exist, and otherwise packages are folded by directory.
```

判定の理由：switch の三つの分岐（上限以内、コンポーネントあり、ディレクトリで畳む）と一致し、上限以内のノードには PackagePage のページが付く。

## ブロック 6：正しい

```text
FoldByDirectory drops the deepest directory levels one at a time and returns the first grouping whose node count fits the limit. If none fits, it returns the top-level grouping, which may still exceed the limit. Folded groups are marked with a trailing "/…".
```

判定の理由：maxDepth から一段ずつ浅くして limit 以下の最初の段を返し、なければ上限を確かめずに group(1) を返す。畳んだ単位には foldMark が付く。

## ブロック 7：正しい

```text
shortenPathLabels cuts each path label to the shortest suffix that still tells it apart from the others. GitHub's Mermaid rendering truncates node names at around 17 characters, so long paths with a common prefix would look alike. The root label "." is left unchanged.
```

判定の理由：ほかの単位と重ならない最短の末尾を選び、"." は変えない処理と一致する。17 文字前後で切れるという理由もコメントにある。

## ブロック 8：正しい

```text
dependencyDiagram draws a left-to-right flowchart with an arrow from one unit to another only when a package in the first imports a package in the second. It also returns the member package IDs as evidence.
```

判定の理由："LR" のフローチャートを、異なる単位の間の import があるときだけ矢印を付けて描き、メンバーのパッケージ ID を根拠として返す。

## ブロック 9：正しい

```text
The page always ends with an import table listing, for each package, the in-repository packages it imports.
```

判定の理由：ページを作る場合は、最後に必ず import の一覧の表を出力し、各パッケージについて byID にあるリポジトリ内の import 先を並べる。

