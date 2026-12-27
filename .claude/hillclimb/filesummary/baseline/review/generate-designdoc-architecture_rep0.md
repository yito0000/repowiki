# generate-designdoc-architecture（1 回目）

ソース：[internal/generate/designdoc/architecture.go](../../../../../internal/generate/designdoc/architecture.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 8 ブロック

## ブロック 1：正しい

```text
This file builds the architecture design page. It shows the repository structure and the direction of dependencies, based on import relations between packages. It returns nil when the repository has no packages.
```

判定の理由：Architecture は import の関係からページを組み立て、archPackages が空なら nil を返すので、記述はコードと一致する。

## ブロック 2：正しい

```text
The page has up to four parts. These are a component-level dependency diagram, a package-level dependency diagram, a per-component section with package links and generated descriptions, and an import table.
```

判定の理由：コンポーネント間の依存図、パッケージ間の依存図、コンポーネントごとの節(パッケージのリンクと説明)、import の一覧表の四つがコードにあり、コンポーネントがなければ該当部分は省かれる。

## ブロック 3：正しい

```text
ArchitectureInput carries the graph, link resolver, a package-page path function, an optional component registry, per-component LLM descriptions, an LLM block converter, and a node limit. Without a component registry (the no-LLM mode) no grouping is used. A MaxNodes of 0 falls back to the default of 30.
```

判定の理由：ArchitectureInput のフィールドと一致し、Components が nil なら comps は空のままで、MaxNodes が 0 以下なら DefaultMaxNodes の 30 が使われる。

## ブロック 4：正しい

```text
archPackages selects the packages to draw, in ID order, and excludes external test packages. A package that is not in the registry and not excluded is grouped into an Unsorted component.
```

判定の理由：archPackages は XTest のパッケージを除き、Architecture は UnitOf が空で IsExcluded でもないパッケージを registry.Unsorted のコンポーネントにまとめている。

## ブロック 5：正しい

```text
dependencyDiagram draws a left-to-right flowchart over units. An arrow from A to B is drawn only if some package in A imports a package in B. It also returns the member package IDs as evidence.
```

判定の理由：dependencyDiagram は "LR" のフローチャートを作り、単位をまたぐ import があるときだけ矢印を加え、メンバーのパッケージ ID を根拠として返す。

## ブロック 6：正しい

```text
When there are more packages than the limit and no components exist, FoldByDirectory merges packages by directory depth. It drops one level at a time and returns the first grouping that fits the limit, or the top level if none does. Folded units get a trailing marker on their label.
```

判定の理由：上限を超えコンポーネントがない default の分岐で FoldByDirectory が呼ばれ、深さを一段ずつ減らして limit 以下の最初の段を返し、なければ group(1) を返す。畳んだ単位には foldMark が付く。

## ブロック 7：正しい

```text
shortenPathLabels shortens path-style labels to the shortest trailing path segments that stay unique. GitHub's Mermaid rendering truncates long node names, so identical prefixes would be indistinguishable. The root label and the fold marker are preserved. packageDirLabel supplies the repo-relative directory label.
```

判定の理由：shortenPathLabels はほかの単位と区別できる最短の末尾を選び、"." は変えず、foldMark は付け直す。packageDirLabel はリポジトリのルートからの相対ディレクトリを返す。

## ブロック 8：正しい

```text
The package diagram has three modes. If the package count is within the limit, every package is drawn and linked to its page. If the count is over the limit and components exist, only the component diagram is shown, with a note. Otherwise a directory-folded diagram is drawn, with a note.
```

判定の理由：switch の三つの分岐(上限以内は全パッケージをページ付きで描画、上限超過でコンポーネントありは注記のみ、それ以外は注記とディレクトリで畳んだ図)と一致する。

