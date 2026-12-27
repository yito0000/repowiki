# generate-reference-targets（1 回目）

ソース：[internal/generate/reference/targets.go](../../../../../internal/generate/reference/targets.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
This file builds the target list for the reference pages: entry points, config keys, and public API declarations. The result is stored in features.yaml.
```

判定の理由：Targets が入口、設定のキー、公開 API の宣言を集めており、束ねた結果を features.yaml に固定することもパッケージコメントに書かれている。

## ブロック 2：正しい

```text
Load reads the features.yaml registry, and Expand turns package IDs in its members and excluded lists into the public API declarations they contain, dropping features left with no members.
```

判定の理由：Load は registry.Load で features.yaml を読み、Expand は members と excluded のパッケージ ID を公開 API の宣言に展開し、members が残らない機能を外しており、記述どおりである。

## ブロック 3：正しい

```text
Targets collects node IDs of commands, flags, endpoints, services, and config keys, plus every public API declaration, and returns them sorted.
```

判定の理由：Targets は entryKinds の 5 種類のノードと IsPublicAPI が真のノードの ID を集め、sort.Strings で並べて返しており、記述と一致する。

## ブロック 4：正しい

```text
IsPublicAPI accepts only exported functions, types, and interfaces in non-main packages outside internal/, excluding test and generated files. Methods are not included because they are used through their types.
```

判定の理由：IsPublicAPI は種類、Exported、main と internal の除外、テストと生成コードの除外を判定しており、メソッドを含めない理由もコメントのとおりである。

## ブロック 5：正しい

```text
Expand drops members that are not present in the structural graph. A feature whose members all disappear is removed from the list, so its page would have no evidence and would not appear in the table of contents. The entry stays in features.yaml, and the caller is responsible for warnings.
```

判定の理由：Expand は g.Node で見つからない members を落とし、空になった機能を飛ばす。ページに根拠がなく目次にも載らないこと、features.yaml には残ること、警告は呼び出し側が出すこともコメントと一致する。

## ブロック 6：正しい

```text
Header returns the comment written at the top of features.yaml, explaining that edits feed the next generation run, that slug controls page URLs, and that title changes propagate to glossary-based page generation.
```

判定の理由：Header が返すコメントには、書き換えが次の生成の入力になること、slug がページの URL になること、title が用語集としてほかのページの生成に渡り、変えると作り直されることが書かれている。

