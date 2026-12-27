# output-htmlview-htmlview（2 回目）

ソース：[internal/output/htmlview/htmlview.go](../../../../../internal/output/htmlview/htmlview.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 1・確かめられない 1・全 8 ブロック

## ブロック 4：重い矛盾

```text
Source links are built either against the configured source URL or as paths relative to the output directory. Options.SourceLink adds a line anchor when a line number is given, and within checks that a path stays inside a directory.
```

判定の理由：ソースへのリンクが出力先ディレクトリからの相対パスになるという主張が誤り。実際は DestDir にページのディレクトリを足した場所、つまりその HTML ページのあるディレクトリからの相対パスで、サブディレクトリにあるページでは出力先からの相対パスと異なる。

```go
	from := filepath.Join(o.DestDir, filepath.FromSlash(path.Dir(page)))
	target := filepath.Join(o.RepoRoot, filepath.FromSlash(repoRel))
	rel, err := filepath.Rel(from, target)
```

## ブロック 2：細かい矛盾

```text
Build turns the wiki's pages into HTML documents, each with a page tree, a table of contents and an index page. It labels each block by its evidence basis, marking judgment and doc blocks and flagging blocks missing from the evidence list.
```

判定の理由：各ページが目次を持つという主張が正確でない。document は載せる見出し（h2 と重複しない h3）が 2 つ以上あるときだけ目次を出すので、見出しが 1 つ以下のページや、index.md がないときに作る index.html には目次が付かない。

```go
	if len(entries) > 1 {
```

## ブロック 8：確かめられない

```text
Output is HTML-escaped throughout, and the diagram JSON is encoded with Go's default escaping so it cannot close its script element. Link targets with schemes other than http, https and mailto are rejected, which limits script injection through wiki content.
```

判定の理由：出力がすべて HTML エスケープされるという主張は、本文の大半を変換する Inline の実装（inline.go）が資料に含まれないため確認できない。図の JSON のエスケープと、http、https、mailto 以外のスキームの拒否はコードと一致する。

## ブロック 1：正しい

```text
This file builds the static HTML viewer for a generated wiki. It reads the wiki's Markdown pages, evidence file and diagram file, and produces HTML pages with an interactive diagram viewer. It does not analyze the repository or call an LLM.
```

判定の理由：Build は .evidence.json、.diagrams.json、Markdown のページを読んで HTML を組み立てており、リポジトリの解析や LLM の呼び出しはない。記述はコードと一致する。

## ブロック 3：正しい

```text
Options holds the absolute paths of the repository root, the wiki directory and the output directory, plus an optional source URL. Options.Link rewrites page link targets: wiki Markdown links become HTML page links, repository paths become source links, and unsafe schemes such as javascript: are dropped.
```

判定の理由：Options の各フィールドと、Link の書き換え（wiki の .md は HTML へ、リポジトリ内のパスはソースへ、危険なスキームは空文字列）はコードと一致する。

## ブロック 5：正しい

```text
Diagrams are emitted as figure elements with embedded JSON data. A Mermaid diagram becomes interactive only when its recorded data matches the block text; otherwise it is kept as a zoom-and-pan-only static diagram and counted in Result.Static.
```

判定の理由：diagram は記録が見つかり rec.Full() がブロックの中身と一致するときだけ Interactive を真にし、それ以外は Static に数える。figure 要素と JSON の埋め込みも記述のとおり。

## ブロック 6：正しい

```text
The page tree is built from page paths grouped by directory, and document assembles the full page with a header, navigation, a table of contents limited to h2 headings and unique h3 headings, and scripts for Mermaid and the viewer. Page titles come from the first h1 of each page.
```

判定の理由：pageTree のディレクトリごとの階層、document のヘッダー、ナビゲーション、スクリプト、h2 と重複しない h3 に限る目次、最初の h1 から取る題は、いずれもコードと一致する。

## ブロック 7：正しい

```text
The converter turns each block into HTML. Consecutive list items share one ul, consecutive table rows share one table, and heading IDs follow GitHub-style slug rules with numeric suffixes for duplicates. Trailing evidence or source links are split into their own span so they are visually separated from the body text.
```

判定の理由：続く項目を一つの ul に、続く表の行を一つの table にまとめ、見出しの ID は GitHub と同じ規則で重複に番号を付ける。末尾の根拠と出典のリンクは basisText が別の span に分けており、記述はコードと一致する。

