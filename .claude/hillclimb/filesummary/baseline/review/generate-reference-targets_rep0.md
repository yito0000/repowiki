# generate-reference-targets（1 回目）

ソース：[internal/generate/reference/targets.go](../../../../../internal/generate/reference/targets.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 5 ブロック

## ブロック 1：正しい

```text
This file decides which graph nodes the reference pages cover and keeps that choice in .repowiki/features.yaml. The targets are entry points, configuration keys and public API declarations.
```

判定の理由：対象が入口、設定のキー、公開 API の宣言であることは Targets の実装と一致し、結果を .repowiki/features.yaml に固定することもパッケージコメントと Load から確認できる。

## ブロック 2：正しい

```text
Targets collects the IDs of CLI commands, flags, HTTP endpoints, gRPC services and configuration keys. It adds every node that IsPublicAPI accepts and returns the IDs sorted.
```

判定の理由：Targets は entryKinds の各ノードと IsPublicAPI が真を返すノードの ID を集め、sort.Strings で並べて返すので、記述どおりである。

## ブロック 3：正しい

```text
IsPublicAPI accepts only exported functions, types and interfaces. They must sit in a non-main, non-internal package and in a file that is neither a test nor generated. Methods are left out because they are used through their types.
```

判定の理由：IsPublicAPI は種類、Exported、main や internal でないパッケージ、テストでも生成コードでもないファイルを順に確かめており、メソッドを除く理由もコメントと一致する。

## ブロック 4：正しい

```text
Load reads features.yaml through the generic registry loader. It passes the features key and the allowed member kinds, which cover entry kinds, declarations and packages. Header returns the localized comment placed at the top of that file.
```

判定の理由：Load は registry.Load に workspace.Features、Key、Kinds を渡し、Kinds は入口と設定のキー、関数・型・インターフェース、パッケージを含む。Header は lang.T で言語に応じた先頭コメントを返す。

## ブロック 5：正しい

```text
Expand turns package IDs in members and excluded into the public API declarations of those packages. It drops members that are missing from the graph and removes features left with no members. The caller is responsible for warning about the removed features.
```

判定の理由：Expand は members と excluded を ExpandPackages で公開 API の宣言に展開し、グラフにない members を落とし、members が空の機能を外す。警告は呼び出し側が出すこともコメントにある。

