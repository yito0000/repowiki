# generate-reference-pages（2 回目）

ソース：[internal/generate/reference/pages.go](../../../../../internal/generate/reference/pages.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 10 ブロック

## ブロック 9：細かい矛盾

```text
Examples collects sample code for a feature's members, in this order: Example functions, testdata config files, then code blocks from doc sections. Example functions are not run. Config files are limited to yaml, yml, json and toml, at most 2 files, each at most 40 lines. At most 3 doc code blocks are taken, and only those containing a needle of at least 3 characters derived from the members.
```

判定の理由：設定ファイルが「at most 40 lines」という主張は厳密には誤りで、コードは行数ではなく改行の数が 40 を超えるかを調べている。末尾に改行のない 41 行のファイルという条件では、改行が 40 個なので除外されずに載る。

```go
			if err != nil || strings.Count(string(data), "\n") > maxConfigLines {
```

## ブロック 1：正しい

```text
pages.go builds the feature-based reference pages of the wiki. Pages takes an Input (graph, feature registry, LLM descriptions, split decision, link helper) and returns Page values, each with an output path and a list of blocks.
```

判定の理由：Pages は Input を受け取り、Path と Blocks を持つ Page のスライスを返すため、記述はコードと一致する。

## ブロック 2：正しい

```text
Pages returns nil when there are no features and no unsorted targets. Otherwise it emits one page per feature, the index pages, and an unsorted page when --frozen left targets out of the feature list.
```

判定の理由：機能も未分類の対象もなければ nil を返し、それ以外は機能のページ、索引、未分類のページの順に組み立てており、記述と一致する。

## ブロック 3：正しい

```text
FeaturePath puts a feature page under the reference directory, and under a module subdirectory when a module is given. FeatureModules maps each feature slug to its module path, or to an empty string when the reference is not split by module.
```

判定の理由：FeaturePath は module の有無で置き場所を変え、FeatureModules は分けないとき空の文字列を入れており、記述と一致する。

## ブロック 4：正しい

```text
indexPages builds a single index when the reference is not split. When it is split by module, it builds a top index plus one index per module. Each module index lists the module's features and the modules it requires, linking to the dependency's index or falling back to the top index. If the split could not be determined because the repository has no git tags, the index adds a note saying the reference is kept as one.
```

判定の理由：分割の有無による索引の構成、依存先の索引または全体の索引へのリンク、タグがないときの注記はいずれもコードと一致する。グラフにない依存を飛ばす点は書かれていないが、省略にとどまる。

## ブロック 5：正しい

```text
featurePage writes the sections purpose, usage, config items, examples and caveats. LLM blocks fill the purpose, usage, examples and caveats sections. Entry points (commands, flags, endpoints, services) and public API declarations are listed as facts. Public API items link to the package page when PackagePage is set, and to the source otherwise.
```

判定の理由：節の構成、LLM のブロックを入れる節、入口と公開 API を事実として載せる点、PackagePage の有無によるリンク先の違いは featurePage と一致する。

## ブロック 6：正しい

```text
Config keys are shown as table rows with key, type and default. When LLM descriptions are present, an extra meaning column is added. Rows with an LLM meaning get judgment basis, and the rest stay as facts.
```

判定の理由：Descriptions が nil でなければ意味の列を足し、意味のある行だけを Judgment、残りを Fact にしており、記述と一致する。

## ブロック 7：正しい

```text
The Page helper methods append blocks: heading adds a heading, fact adds a block marked as fact with evidence, and para and item wrap fact. llm appends only those LLM blocks of the requested section whose target starts with feature:. The small helpers code and mdLink format inline code and Markdown links.
```

判定の理由：heading、fact、para、item、llm と、code、mdLink の説明は、いずれも実装と一致する。

## ブロック 8：正しい

```text
entryText renders a one-line description for a command, flag, HTTP endpoint or gRPC service node, and falls back to the node ID. unsortedPage reuses it and labels config keys and public APIs separately.
```

判定の理由：entryText は四種類のノードを文にし、それ以外は ID を返す。unsortedPage は設定のキーと公開 API に別の文言を付けており、記述と一致する。

## ブロック 10：正しい

```text
Links is an interface that render implements. It creates relative links to pages and sources and supplies the language for fixed text.
```

判定の理由：Links は Page、Source、Lang を持つインターフェースで、render が実装を渡すこともソースのコメントに書かれている。

