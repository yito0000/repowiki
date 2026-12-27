# generate-reference-pages（2 回目）

ソース：[internal/generate/reference/pages.go](../../../../../internal/generate/reference/pages.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 17 ブロック

## ブロック 13：重い矛盾

```text
A documentation code block is kept only when it mentions a name from the feature members, such as a qualified declaration name, command path, flag, or config key of at least three characters. containsAny performs this match.
```

判定の理由：フラグの名前で照合するという主張が誤り。機能のメンバーにフラグがあるとき、検索語になるのはフラグ名ではなく、そのフラグが属するコマンドのパスに空白を付けた文字列なので、フラグ名だけを含むコードブロックは一致せず、フラグ名がなくてもコマンドがあれば一致する。

```go
		case *graph.FlagData:
			needles = append(needles, strings.TrimPrefix(d.Command, "cli:")+" ")
```

## ブロック 1：正しい

```text
This file builds the feature-based reference pages. Pages takes an Input with the graph, the feature registry, LLM descriptions, and the split decision, and returns the pages to write.
```

判定の理由：Pages は Input（グラフ、機能の一覧、LLM の記述、Split）を受け取り []Page を返すので、記述どおり。

## ブロック 2：正しい

```text
Pages returns nil when there are no features and no unsorted targets. Otherwise it creates one page per feature, the index page or per-module index pages, and an unsorted page when needed.
```

判定の理由：機能も未分類の対象もなければ nil を返し、それ以外は機能ごとのページ、索引、必要なら未分類のページを作る。コードと一致する。

## ブロック 3：正しい

```text
Each feature page is assembled in a fixed order: purpose, usage, entries, public API, config keys, examples, and caveats. LLM blocks are inserted into the matching sections.
```

判定の理由：featurePage は目的、使い方、入口、公開 API、設定項目、例、注意点の順に組み立て、LLM のブロックを対応する節に入れる。

## ブロック 4：正しい

```text
The Links interface supplies relative links between pages and to source lines, plus the language for fixed text. The renderer provides the implementation.
```

判定の理由：Links は Page、Source、Lang を持ち、コメントに render が実装を渡すとある。

## ブロック 5：正しい

```text
Page holds a slash-separated output path and its blocks. Input carries the features, unsorted node IDs, and PackagePage, which gives the page for a package node and is used as the target of public API links.
```

判定の理由：Page と Input のフィールド、および公開 API のリンク先に PackagePage を使う点はコードと一致する。

## ブロック 6：正しい

```text
FeaturePath places a feature page directly under the reference directory when no module is given, and under a per-module directory otherwise. FeatureModules maps each feature slug to its module path when the reference is split by module, and to an empty string otherwise.
```

判定の理由：FeaturePath と FeatureModules の分岐は記述どおり。

## ブロック 7：正しい

```text
indexPages writes one index listing all features when the reference is not split. When it is split, it writes a top-level index linking to one index per module, and each module index lists its features and links to the modules it requires.
```

判定の理由：分けないときは一つの索引、分けるときは最上位の索引とモジュールごとの索引を作り、後者に機能の一覧とグラフ内の依存モジュールへのリンクを載せる。グラフにない依存を省く点は細部の省略にとどまる。

## ブロック 8：正しい

```text
When the repository has no git tags, the index explains that module release status could not be determined and the reference stays as one set. This note is in the index only when Split is undetermined.
```

判定の理由：in.Split.Undetermined が真のときだけ、git のタグがなく判定できなかったという段落を索引に加える。

## ブロック 9：正しい

```text
unsortedPage lists the entries, config keys, and public API that belong to no feature. These appear only when generation runs with --frozen, which keeps them out of the feature list.
```

判定の理由：unsortedPage は未分類の入口、設定のキー、公開 API を並べる。Unsorted が --frozen で一覧に足さなかった対象であることもコメントと文言から確認できる。

## ブロック 10：正しい

```text
Public API declarations are grouped by package and sorted by package path. Each link goes to the package page when PackagePage is set, and otherwise to the declaration's source line.
```

判定の理由：公開 API はパッケージごとにまとめて ID 順に並べ、PackagePage があればそのページ、なければソースの行にリンクする。

## ブロック 11：正しい

```text
Configuration keys are rendered as a table with key, type, and default. When descriptions are supplied, a meaning column is added, filled with LLM text that is marked as judgment and linked to its evidence.
```

判定の理由：表はキー、型、既定値の列を持ち、Descriptions が nil でなければ意味の列が加わる。LLM の文がある行は Judgment と根拠付きになる。

## ブロック 12：正しい

```text
Examples collects code from Example functions, from up to two small testdata config files, and from up to three documentation code blocks, in that order. Example functions are read from source and never executed.
```

判定の理由：Example 関数、testdata の設定ファイル（最大 2 件、行数の上限あり）、文書のコードブロック（最大 3 件）の順に集め、Example 関数は実行しない。

## ブロック 14：正しい

```text
configLang maps .yaml, .yml, .json, and .toml file extensions to a code language for example blocks. Other files are skipped.
```

判定の理由：configLang は四つの拡張子を yaml、json、toml に対応させ、それ以外は空文字列を返し、Examples がそのファイルを飛ばす。

## ブロック 15：正しい

```text
entryText renders a command, flag, HTTP endpoint, or gRPC service as a short line with its key attributes. Other nodes fall back to their ID in code formatting.
```

判定の理由：entryText はコマンド、フラグ、HTTP エンドポイント、gRPC サービスを短い文にし、それ以外は code(n.ID) を返す。

## ブロック 16：正しい

```text
The Page helper methods heading, para, item, and fact append blocks to a page. Paragraphs and items are recorded as fact blocks with the given evidence IDs. Page.llm inserts only LLM blocks whose section matches and whose target begins with feature:, and does nothing when no LLMBlock function is set.
```

判定の理由：各補助メソッドはブロックを追加し、para と item は fact を通して根拠付きの Fact になる。Page.llm の節と feature: の条件、LLMBlock が nil のときに何もしない点も一致する。

## ブロック 17：正しい

```text
The small helpers code and mdLink wrap text in Markdown code spans and links. code uses double backticks when the text itself contains a backtick.
```

判定の理由：code はバッククォートを含む文字列を二重のバッククォートで囲み、mdLink は Markdown のリンクを作る。

