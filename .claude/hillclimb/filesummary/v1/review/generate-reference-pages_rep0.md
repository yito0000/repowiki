# generate-reference-pages（1 回目）

ソース：[internal/generate/reference/pages.go](../../../../../internal/generate/reference/pages.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 11 ブロック

## ブロック 10：重い矛盾

```text
At most two YAML, JSON or TOML files of up to 40 newlines each are taken from testdata, and at most three document code blocks. A document code block is chosen only if it contains a name, command, flag or config key from the feature that is at least three characters long.
```

判定の理由：文書のコードブロックがフラグや名前を含めば選ばれるとする点が誤り。フラグのメンバーでは検索語がフラグ名ではなく「コマンドのパス＋空白」になり、宣言も名前単独ではなく「パッケージ名.名前」で照合するため、フラグ名や修飾のない名前だけを含むコードブロックは通常の入力でも選ばれない。

```go
		case *graph.FlagData:
			needles = append(needles, strings.TrimPrefix(d.Command, "cli:")+" ")
```

## ブロック 1：正しい

```text
This file assembles the pages of the per-feature reference: one page for each feature, one or more index pages, and a page for unclassified targets. It works from the dependency graph, the feature registry, and optional LLM descriptions.
```

判定の理由：Pages は機能ごとのページ、索引ページ、未分類ページを組み立て、入力は Graph、Features、Descriptions であり、記述と一致する。

## ブロック 2：正しい

```text
Links is the interface that builds relative links to other pages and to sources, and supplies the language of the fixed text. The render side provides the implementation.
```

判定の理由：Links は Page、Source、Lang を持つインターフェースで、render が実装を渡すことはコメントに書かれている。

## ブロック 3：正しい

```text
Pages returns nil when the registry is missing, or when there are no features and no unsorted targets. Otherwise it returns the feature pages, then the index pages, then the unsorted page if any targets are unsorted.
```

判定の理由：Features が nil の場合、または機能も未分類もない場合に nil を返し、それ以外は機能、索引、未分類の順に追加している。

## ブロック 4：正しい

```text
When the split is by module, FeatureModules assigns each feature to a module and FeaturePath places its page under that module's directory. Otherwise the module is empty and pages sit directly under the reference directory.
```

判定の理由：ByModule のとき moduleOfUnit の結果を使い、そうでなければ空文字列とする。FeaturePath の配置も記述どおりである。

## ブロック 5：正しい

```text
Without a module split, indexPages produces a single list of features. With a split, the top index lists modules, and each module index lists its features and links to the modules it requires, falling back to the top index for a required module that has no features.
```

判定の理由：分割なしでは機能の一覧を一つ作り、分割時はモジュールごとの索引を作る。機能を持たない依存先モジュールのリンクは IndexPath に向く。

## ブロック 6：正しい

```text
If the split could not be determined because the repository has no git tags, the index says so and keeps the reference in one piece.
```

判定の理由：Split.Undetermined のとき、タグがないため判定できずリファレンスを一つにまとめている旨の段落を索引に加えている。

## ブロック 7：正しい

```text
A feature page has sections for purpose, usage, examples and caveats, plus configuration keys when the feature has any. Usage lists entry points (commands, flags, endpoints and services) and the public API grouped by package.
```

判定の理由：featurePage は目的、使い方、例、注意点の節を常に作り、設定項目の節は configs があるときだけ作る。入口の種類と公開 API のパッケージごとのまとめ方も一致する。

## ブロック 8：正しい

```text
Facts derived from the graph are added with a fact basis and evidence node IDs. LLM blocks are inserted by section only when a block converter is set and the block targets a feature. Configuration meanings written by the LLM appear in the key table marked as judgment.
```

判定の理由：fact は Basis と Evidence を設定し、llm は LLMBlock が nil でなく Target が feature: で始まるブロックだけを節ごとに入れる。設定の意味は Judgment の行として表に載る。

## ブロック 9：正しい

```text
Examples collects code from a feature's members in this order: Example functions, configuration files under testdata, and code blocks in document sections. The Example functions are not executed.
```

判定の理由：Examples は Example 関数、testdata の設定ファイル、文書のコードブロックの順に追加し、関数はソースを載せるだけで実行しない。

## ブロック 11：正しい

```text
The unsorted page lists entry points, configuration keys and public API that belong to no feature. A run with --frozen puts them here instead of adding them to the feature list.
```

判定の理由：unsortedPage はどの機能にも属さない入口、設定のキー、公開 API を載せ、--frozen では一覧に足さずここに載せると本文とコメントに書かれている。

