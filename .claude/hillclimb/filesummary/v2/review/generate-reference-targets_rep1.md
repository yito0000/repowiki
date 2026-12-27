# generate-reference-targets（2 回目）

ソース：[internal/generate/reference/targets.go](../../../../../internal/generate/reference/targets.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：重い矛盾

```text
This file builds the target list for the feature reference pages. It collects entry points, config keys, and public API declarations, and stores the grouped features in .repowiki/features.yaml.
```

判定の理由：「束ねた機能を .repowiki/features.yaml に保存する」という主張が誤り。このファイルには書き込み処理がなく、features.yaml については Load が読み込むだけで、Expand もメモリ上の一覧を返すだけなので、通常の利用で常に成り立たない。

```go
// Load は features.yaml を読む。
func Load(repoRoot string) (*registry.Registry, error) {
	return registry.Load(repoRoot, workspace.Features, Key, Kinds...)
}
```

## ブロック 2：正しい

```text
Header returns the comment written at the top of features.yaml, explaining that the file is an input to the next generation and that changing slugs or titles affects page URLs and glossary output.
```

判定の理由：Header が返すコメントには、次の生成の入力になること、slug がページの URL になること、title が用語集としてほかのページの生成に渡ることが書かれており、記述と一致する。

## ブロック 3：正しい

```text
Load reads features.yaml through the registry package, using the features key and the set of node kinds that a feature member may have.
```

判定の理由：Load は registry.Load に workspace.Features、Key（"features"）、members に許すノードの種類 Kinds を渡しており、記述どおりである。

## ブロック 4：正しい

```text
Targets returns the sorted node IDs of entry points (commands, flags, endpoints, services), config keys, and public API declarations from the graph.
```

判定の理由：Targets は entryKinds の各ノードと IsPublicAPI が真のノードの ID を集め、sort.Strings で並べて返すので、記述と一致する。

## ブロック 5：正しい

```text
IsPublicAPI accepts only exported functions, types, and interfaces. The declaring package must not be main or under internal, and the file must not be a test or generated file. Methods are excluded because they are reached through their types.
```

判定の理由：IsPublicAPI は種類と Exported を調べ、isAPIPackage で main と internal を、isTestOrGenerated でテストと生成コードを除いている。メソッドを含めない理由もコメントと一致する。

## ブロック 6：正しい

```text
Expand replaces package IDs in members and excluded with the public API declarations of those packages. It drops members that are missing from the graph and drops features left with no members, since those pages would have no evidence and would not appear in the table of contents.
```

判定の理由：Expand は members と excluded を ExpandPackages で公開 API の宣言に展開し、グラフにない members と、members が残らない機能を落とす。その理由もコメントの説明と一致する。

