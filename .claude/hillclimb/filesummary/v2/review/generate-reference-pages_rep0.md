# generate-reference-pages（1 回目）

ソース：[internal/generate/reference/pages.go](../../../../../internal/generate/reference/pages.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 2・確かめられない 0・全 8 ブロック

## ブロック 5：細かい矛盾

```text
The index builds either one flat feature list or, when split by module, one index per module with its features and the module's dependencies on other modules that have reference pages. An undetermined split adds a note that the repository has no git tags.
```

判定の理由：依存先を「リファレンスのページを持つモジュール」に限るという主張が誤り。依存先のモジュールがグラフにあるが機能を一つも持たない場合も項目は載り、リンク先が全体の索引 IndexPath になるだけである。

```go
					target := moduleIndexPath(r.Path)
					if _, has := byMod[r.Path]; !has {
						target = IndexPath
					}
```

## ブロック 8：細かい矛盾

```text
Examples gathers code samples for a feature from Example functions, testdata configuration files (at most two, each under forty lines), and code blocks in documentation sections (at most three). Example functions are read from source but never executed.
```

判定の理由：設定ファイルが「40 行未満」という主張が誤り。除外されるのは改行の数が 40 を超える場合だけなので、ちょうど 40 行のファイルも採用される。誤りになるのはこの境界の行数のときに限られる。

```go
			if err != nil || strings.Count(string(data), "\n") > maxConfigLines {
				continue
			}
```

## ブロック 1：正しい

```text
This file builds the feature-based reference pages: it assembles per-feature pages, an index page, and an optional page for unsorted targets, and it provides helpers for links, code formatting, and example collection.
```

判定の理由：Pages、featurePage、indexPages、unsortedPage と、mdLink、code、Examples などの補助関数の内容に一致する。

## ブロック 2：正しい

```text
The Links interface lets the renderer supply relative links between pages and source locations, along with the language used for fixed wording.
```

判定の理由：Links は Page、Source、Lang を持ち、コメントにも render が実装を渡すとあるため、記述どおりである。

## ブロック 3：正しい

```text
Pages returns nil when there are no feature units and no unsorted targets. Otherwise it creates one page per feature, then the index pages, and adds the unsorted page only when unsorted targets exist.
```

判定の理由：機能も未分類の対象もなければ nil を返し、それ以外は機能ページ、索引、未分類ページ（対象がある場合のみ）の順に追加しており、記述どおりである。

## ブロック 4：正しい

```text
Feature pages are placed under the reference directory, either directly or in a per-module subdirectory when the split decision is by module. FeatureModules computes that module for each feature slug, and it yields empty paths when no split is applied.
```

判定の理由：FeaturePath は module が空なら reference 直下、空でなければモジュールの下に置き、FeatureModules は分割しないとき空文字列を返す。

## ブロック 6：正しい

```text
Each feature page is organized into purpose, usage, entries (commands, flags, endpoints, services), public API grouped by package, configuration keys in a table, examples, and caveats. Descriptions from the LLM are inserted only into the sections that match their section name.
```

判定の理由：featurePage の節の構成と一致し、LLM のブロックは Section が一致する節（config は設定項目の表）にだけ入る。

## ブロック 7：正しい

```text
The unsorted page lists entries, configuration keys, and public APIs that do not belong to any feature. It is generated only under the frozen option, which keeps these targets out of the main listing.
```

判定の理由：unsortedPage は入口、設定のキー、公開 API を載せる。Unsorted は --frozen で一覧に足さなかった対象と定義され、空でないときだけページが作られる。

