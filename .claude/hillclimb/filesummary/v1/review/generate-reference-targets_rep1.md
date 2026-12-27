# generate-reference-targets（2 回目）

ソース：[internal/generate/reference/targets.go](../../../../../internal/generate/reference/targets.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
The package builds the pages of a user-facing, feature-by-feature reference under reference/. It groups entry points, configuration keys and public API declarations, and fixes the grouping result in .repowiki/features.yaml.
```

判定の理由：パッケージコメントの記述と一致し、宣言一覧（Pages など）とも矛盾しない。

## ブロック 2：正しい

```text
This file decides what can belong to a feature. It loads the feature list, selects the graph nodes to be grouped, and expands package references in the list into concrete declarations.
```

判定の理由：Load、Targets、IsPublicAPI、Expand の役割と一致する。

## ブロック 3：正しい

```text
Load reads features.yaml through the registry package, using the `features` key. Members are limited to commands, flags, endpoints, services, configuration keys, functions, types, interfaces and packages.
```

判定の理由：Load は registry.Load に Key（features）と Kinds を渡しており、列挙された種類も Kinds と一致する。

## ブロック 4：正しい

```text
Header returns the localized comment written at the top of features.yaml. The comment explains that edits feed the next generation and that the slug becomes the page URL, so changing only the title changes only the display name. It also warns that titles are passed to other pages as a glossary, so changing one regenerates those pages too.
```

判定の理由：Header が返すコメントの内容と一致し、lang.T で言語ごとの文にしている。

## ブロック 5：正しい

```text
Targets returns, sorted by ID, the IDs of all entry points (CLI commands and flags, HTTP endpoints, gRPC services), configuration keys and public API declarations.
```

判定の理由：Targets は entryKinds のノードと IsPublicAPI を満たすノードの ID を集め、sort.Strings で並べて返す。

## ブロック 6：正しい

```text
IsPublicAPI accepts only exported functions, types and interfaces in packages that are not `main`, not external test packages and not under `internal`. Declarations in test or generated files are rejected, and methods are excluded because they are used through their types.
```

判定の理由：IsPublicAPI、isAPIPackage、isTestOrGenerated の条件と一致し、メソッドを除く理由もコメントのとおりである。

## ブロック 7：正しい

```text
When a file has no node in the graph, isTestOrGenerated falls back to checking for the `_test.go` suffix.
```

判定の理由：ファイルのノードがグラフにないとき、strings.HasSuffix(file, "_test.go") の結果を返す。

## ブロック 8：正しい

```text
Expand returns a new registry in which package IDs in members and excluded are replaced by those packages' public API declarations. Members missing from the graph are dropped, and excluded entries are expanded without that existence filter.
```

判定の理由：Expand は新しい Registry を作り、members には g.Node による存在確認を行い、excluded は ExpandPackages の結果をそのまま入れる。

## ブロック 9：正しい

```text
Expand removes features left with no members, because their pages would have only headings with no evidence-backed blocks and would not appear in the table of contents. They remain in features.yaml, and issuing a warning is the caller's job.
```

判定の理由：members が空の機能は continue で外され、理由、features.yaml に残ること、警告が呼び出し側の役目であることはコメントのとおりである。

