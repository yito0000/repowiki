# generate-reference-pages（2 回目）

ソース：[internal/generate/reference/pages.go](../../../../../internal/generate/reference/pages.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 13 ブロック

## ブロック 11：重い矛盾

```text
Examples collects code in this order: Example functions matching member declarations (never executed), configuration files from the testdata directories of member packages, and documentation code blocks that mention a member name, command, flag, or key.
```

判定の理由：文書のコードブロックがフラグに言及していれば集めるという主張が誤り。フラグのメンバーについて検索するのはフラグ名ではなく「コマンドのパス＋空白」なので、機能がフラグを含む通常の場合に、フラグ名だけを含むブロックは一致せず、フラグのないコマンド例は一致する。

```go
		case *graph.FlagData:
			needles = append(needles, strings.TrimPrefix(d.Command, "cli:")+" ")
```

## ブロック 1：正しい

```text
This file assembles the pages of the feature-by-feature reference. It produces one page per feature, one or more index pages, and, when there are unsorted targets, a page that collects them.
```

判定の理由：Pages は機能ごとのページ、indexPages の一つ以上の一覧ページ、未分類があるときの unsortedPage を組み立てており、記述どおりである。

## ブロック 2：正しい

```text
A page is a slash-separated path relative to the output directory plus a list of blocks. The input bundles the graph, the repository root, the feature registry, the LLM descriptions per feature slug, the unsorted node IDs, the split decision, and callbacks for rendering links and LLM blocks.
```

判定の理由：Page と Input の構造体のフィールドとコメントが記述と一致する。

## ブロック 3：正しい

```text
The Links interface creates relative links from a page to other pages and to source code, and supplies the language of the fixed wording. The renderer provides the implementation.
```

判定の理由：Links は Page、Source、Lang を持ち、コメントに render が実装を渡すとある。

## ブロック 4：正しい

```text
Pages returns nil when there is no feature registry, or when there are neither features nor unsorted targets. Otherwise it emits the feature pages first, then the index pages, then the unsorted page if needed.
```

判定の理由：Pages の nil を返す条件と、機能、一覧、未分類の順に追加する処理が記述と一致する。

## ブロック 5：正しい

```text
When the reference is split by module, FeatureModules maps each feature slug to a module path derived from its members, and FeaturePath places the page under that module's directory. Without a split the module is an empty string and pages sit directly under the reference directory.
```

判定の理由：FeatureModules は ByModule のとき moduleOfUnit の結果を、そうでなければ空文字列を入れ、FeaturePath はそれに応じてパスを決める。

## ブロック 6：正しい

```text
Without a split, indexPages returns a single index listing the features and, if any, the unsorted page. With a split, the top index lists modules in sorted order, and each module index lists its features and links to the modules it depends on. A dependency that has no features of its own links back to the top index.
```

判定の理由：indexPages は分けないとき一つの一覧だけを返す。分けるときはモジュールをソートして並べ、グラフにある依存先へリンクし、機能のない依存先は IndexPath へリンクする。

## ブロック 7：正しい

```text
If the split could not be determined because the repository has no git tags, the index says so and states that the reference is kept as one.
```

判定の理由：Split.Undetermined のとき、git のタグがなく判定できないこととリファレンスを一つにまとめていることを述べる段落を一覧に加える。

## ブロック 8：正しい

```text
A feature page has sections for purpose, usage, examples, and caveats, and adds a configuration section when the feature has configuration keys. Usage lists entry points (commands, flags, endpoints, services) and the public API grouped by package. API names link to the package page when a resolver is given, otherwise to the source line.
```

判定の理由：featurePage の節の構成、入口の種類、公開 API のパッケージ別のまとめ方、PackagePage の有無によるリンク先の違いが記述と一致する。

## ブロック 9：正しい

```text
The configuration table shows key, type, and default as facts. When LLM descriptions are supplied it adds a meaning column, and a row that has a meaning is marked as a judgment whose evidence also includes that of the LLM blocks.
```

判定の理由：Descriptions が nil でなければ意味の列を加え、意味のある行は Judgment とし、根拠に LLM ブロックの Evidence も加える。

## ブロック 10：正しい

```text
Blocks added through the page helpers are marked as facts with their evidence; headings carry neither. LLM blocks are inserted only when the input provides a converter, the section matches, and the target starts with the feature prefix.
```

判定の理由：fact、para、item は Fact と根拠を付け、heading はどちらも付けない。llm は LLMBlock の有無、Section の一致、feature: の接頭辞を確認する。

## ブロック 12：正しい

```text
Examples are bounded: at most two configuration files (YAML, JSON, or TOML, skipping those with more than 40 newlines) and at most three documentation blocks. Search strings shorter than three characters after trimming are ignored.
```

判定の理由：maxConfigFiles=2、maxConfigLines=40、maxDocExamples=3、minNeedleLength=3 の定数と、その判定、configLang の対応形式が記述と一致する。

## ブロック 13：正しい

```text
The unsorted page gathers entry points, configuration keys, and public API that belong to no feature. A generation run with --frozen lists them there instead of adding them to the feature list.
```

判定の理由：unsortedPage の文言と Input.Unsorted のコメントが、--frozen では一覧に足さずこのページに載せるという記述と一致する。

