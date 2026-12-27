# generate-reference-targets（1 回目）

ソース：[internal/generate/reference/targets.go](../../../../../internal/generate/reference/targets.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 8 ブロック

## ブロック 1：正しい

```text
The reference package builds the pages of the user-facing, per-feature reference under reference/. It groups entry points, configuration keys and public API declarations into features, and pins the result in .repowiki/features.yaml.
```

判定の理由：パッケージコメントの記述(reference/ 配下の機能別リファレンス、束ねる対象、.repowiki/features.yaml への固定)と一致する。

## ブロック 2：正しい

```text
This file defines which graph nodes can be grouped into features, loads the feature list, and normalizes that list against the current structure graph.
```

判定の理由：Kinds・Targets・IsPublicAPI が対象を定め、Load が一覧を読み、Expand が構造グラフに合わせて展開と除去を行うので正しい。

## ブロック 3：正しい

```text
Load reads features.yaml through the registry package under the key "features". It allows members to be commands, flags, endpoints, services, configuration keys, functions, types, interfaces or packages.
```

判定の理由：Load は registry.Load に Key("features")と Kinds を渡しており、Kinds の9種類は記述と一致する。

## ブロック 4：正しい

```text
Header returns the comment written at the top of features.yaml, in the requested language. It explains that edits feed the next generation, that the slug becomes the page URL, and that titles are also passed to other pages as a glossary, so changing one rebuilds them. It also says a package ID in members stands for all its exported functions and types, and that excluded nodes are not reported by check.
```

判定の理由：Header は lang.T を通したコメントを返し、その内容(次の生成の入力、slug と URL、用語集としての title、パッケージ ID、excluded)は記述どおりである。

## ブロック 5：正しい

```text
Targets returns, sorted by ID, the nodes to be grouped: CLI commands and flags, HTTP endpoints, gRPC services, configuration keys, and public API declarations.
```

判定の理由：Targets は entryKinds のノードと IsPublicAPI を満たすノードを集め、sort.Strings で ID 順に並べて返す。

## ブロック 6：正しい

```text
IsPublicAPI accepts only exported functions and types, including interfaces, in packages that are neither main nor under internal, declared in files that are neither tests nor generated code. Methods are left out because they are used through their type.
```

判定の理由：IsPublicAPI は種類、Exported、isAPIPackage、isTestOrGenerated を確認しており、メソッドを除く理由もコメントと一致する。

## ブロック 7：正しい

```text
External test packages are also excluded from the public API. If a declaration's file has no node in the graph, only the _test.go suffix is used to decide whether it is a test file.
```

判定の理由：isAPIPackage は pd.XTest のとき false を返し、isTestOrGenerated はファイルのノードがないとき _test.go の接尾辞だけで判定する。

## ブロック 8：正しい

```text
Expand replaces package IDs in members and excluded with that package's public API declarations. It drops members missing from the structure graph and removes features with no members left, since their pages would be only headings and would not appear in the table of contents. Such features stay in features.yaml, and warning about them is the caller's job.
```

判定の理由：Expand は members と excluded を ExpandPackages で展開し、グラフにない members を落とし、空になった機能を外す。理由と警告の担当もコメントと一致する。

