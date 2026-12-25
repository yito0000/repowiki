# generate-reference-pages（1 回目）

ソース：[internal/generate/reference/pages.go](../../../../../internal/generate/reference/pages.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 8 ブロック

## ブロック 8：細かい矛盾

```text
Examples gathers example code for a feature's members in this order: Example functions from the same or external test package, small config files under the package's testdata directory, and code blocks from doc sections that mention a member. Example functions are not run. Config files are capped at 2 files of 40 lines each, doc examples at 3, and needles shorter than 3 characters are ignored.
```

判定の理由：設定ファイルが40行までという主張は、末尾に改行がないファイルでは成り立たない。コードは行数ではなく改行の数が40を超えるかを調べるため、末尾に改行のない41行のファイルも載る。順序やほかの上限は正しい。

```go
			if err != nil || strings.Count(string(data), "\n") > maxConfigLines {
				continue
			}
```

## ブロック 1：正しい

```text
pages.go builds the feature-based reference pages: one page per feature unit, an index page (or per-module index pages when the reference is split by module), and an optional page for items left unsorted under --frozen. Pages are lists of blocks that the renderer later writes out.
```

判定の理由：機能ごとのページ、索引ページ(分割時はモジュールごとの索引も)、--frozen の未分類ページを Block の列として組み立てており、コードと一致する。

## ブロック 2：正しい

```text
Pages takes an Input holding the graph, the repo root, a Links implementation, the feature registry, LLM descriptions, unsorted node IDs, the split decision and a package-page resolver. It returns nil when there are no features and nothing unsorted. Otherwise it returns the feature pages, then the index pages, then the unsorted page if needed.
```

判定の理由：Input の内容、機能も未分類もないときに nil を返すこと、機能ページ・索引・未分類ページの順に並べることは、いずれも Pages のコードと一致する。

## ブロック 3：正しい

```text
FeatureModules maps each feature slug to a module path when the reference is split by module, or to an empty string otherwise. FeaturePath and moduleIndexPath derive output paths under the reference directory from that mapping.
```

判定の理由：FeatureModules は split.ByModule のときだけモジュールのパスを入れ、それ以外は空文字列を入れる。FeaturePath と moduleIndexPath は reference の下のパスを作る。

## ブロック 4：正しい

```text
indexPages produces a single flat index when not split. When split by module, it produces a top-level index plus one index per module. Each module index lists its features and the modules it requires, linking to the dependency's index or to the top-level index. When the split cannot be determined (no git tags), it adds a note that the reference was merged.
```

判定の理由：分割しない場合の単一の索引、分割時の全体の索引とモジュールごとの索引、依存先へのリンクと IndexPath への代替、タグがないときの注記は、いずれも indexPages と一致する。

## ブロック 5：正しい

```text
featurePage lays out sections for purpose, usage, configuration, examples and caveats. Usage lists entry points (commands, flags, endpoints, services) and public API declarations grouped by package. LLM-written blocks are inserted only where their section and a feature target match. Configuration keys appear as a table whose meaning column is LLM judgment, with the key's node as evidence.
```

判定の理由：節の構成、入口の種類、パッケージごとの公開 API、feature: を対象とする LLM ブロックの挿入、設定項目の表の意味の列が LLM の判断でキーのノードを根拠に含むことは、featurePage と一致する。

## ブロック 6：正しい

```text
Page helpers append blocks. heading adds a heading. fact, para and item add blocks marked as fact with their evidence. llm copies matching LLM blocks through the Input callback. code and mdLink format inline code and Markdown links.
```

判定の理由：heading、fact、para、item、llm、code、mdLink の説明は、それぞれの実装と一致する。

## ブロック 7：正しい

```text
entryText renders a one-line description of a command, flag, HTTP endpoint or gRPC service, and falls back to the node ID. unsortedPage reuses it to list unclassified entry points, config keys and public APIs, with a note that they belong to no feature in the features file.
```

判定の理由：entryText は4種類の入口を1行で表し、それ以外はノード ID を返す。unsortedPage はこれを使い、設定のキーと公開 API の文言は差し替えて、注記とともに一覧にする。

