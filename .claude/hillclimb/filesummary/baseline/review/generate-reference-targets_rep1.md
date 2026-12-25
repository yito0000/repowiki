# generate-reference-targets（2 回目）

ソース：[internal/generate/reference/targets.go](../../../../../internal/generate/reference/targets.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
This file decides which graph nodes the user-facing feature reference covers, and it loads and expands the features.yaml registry that groups them. The targets are entry points, configuration keys and public API declarations.
```

判定の理由：Targets が入口・設定キー・公開 API を集め、Load と Expand が features.yaml の読み込みと展開を行うので、記述どおりである。

## ブロック 2：正しい

```text
Targets collects the IDs of CLI commands, flags, HTTP endpoints, gRPC services and config keys. It adds every node that IsPublicAPI accepts and returns the IDs sorted.
```

判定の理由：entryKinds の5種類のノードと IsPublicAPI が真のノードの ID を集め、sort.Strings で並べて返しており、記述どおりである。

## ブロック 3：正しい

```text
IsPublicAPI accepts only exported functions, types and interfaces. They must sit in a package that is not main, not an external test package and not under internal, and in a file that is neither a test nor generated. Methods are left out because they are reached through their types.
```

判定の理由：種類、Exported、XTest、main、internal、テスト・生成ファイルの各条件がコードと一致し、メソッドを除く理由もコメントのとおりである。

## ブロック 4：正しい

```text
isTestOrGenerated looks up the file node and checks its test and generated flags. If the file is not in the graph, it falls back to checking for a _test.go suffix.
```

判定の理由：ファイルのノードがあれば Test と Generated を調べ、なければ _test.go の接尾辞で判定しており、記述どおりである。

## ブロック 5：正しい

```text
Load reads features.yaml through the shared registry loader, using the features key and the allowed node kinds. Those kinds cover entry points, config keys, functions, types, interfaces and packages.
```

判定の理由：Load は registry.Load に workspace.Features、Key、Kinds を渡しており、Kinds の内容も記述と一致する。

## ブロック 6：正しい

```text
Expand turns package IDs in members and excluded into the public API declarations of those packages. It drops members missing from the graph and removes features left with no members. The caller is responsible for warning about the removed features.
```

判定の理由：members と excluded のパッケージを展開し、グラフにない members と空になった機能を落としている。警告を呼び出し側が出すこともコメントに書かれている。

## ブロック 7：正しい

```text
Header returns the localized comment placed at the top of features.yaml. It explains that edits feed the next generation, that slug becomes the page URL, and that excluded nodes are not reported by check.
```

判定の理由：Header は lang.T で訳したコメントを返し、その文面には次の生成の入力になること、slug が URL になること、excluded を check で報告しないことが含まれる。

