# output-htmlview-htmlview（1 回目）

ソース：[internal/output/htmlview/htmlview.go](../../../../../internal/output/htmlview/htmlview.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 2・細かい矛盾 0・確かめられない 0・全 8 ブロック

## ブロック 5：重い矛盾

```text
The converter turns each block into HTML. Each block gets a basis mark from the evidence record: judgment, doc, or unlisted when no record exists. Consecutive list items and table rows are grouped, headings get GitHub-style IDs, and Mermaid code blocks become diagram figures.
```

判定の理由：「各ブロックに judgment、doc、unlisted のいずれかの印が付く」は誤り。記録があり根拠が判断でも文書でもない事実のブロックでは、mark は空文字列を返し印を付けない。これは通常のページで普通に起きる。

```go
	switch eb.Basis {
	case string(block.Judgment):
		return "judgment", c.res.Lang.T("LLM の判断")
	case string(block.Doc):
		return "doc", c.res.Lang.T("文書の記載")
	}
	return "", ""
```

## ブロック 8：重い矛盾

```text
Security-related helpers keep output safe. unsafeScheme rejects non-allowlisted URL schemes after stripping whitespace and control characters as a browser would. within checks that a path stays inside a directory, and escapePath and classAttr encode values for HTML and URLs.
```

判定の理由：「classAttr が値を HTML 用にエンコードする」は誤り。classAttr は渡された文字列をエスケープせずに class 属性へ連結するだけで、空でないどの入力でもエンコードは行われない。

```go
func classAttr(class string) string {
	if class == "" {
		return ""
	}
	return " class=\"basis-" + class + "\""
}
```

## ブロック 1：正しい

```text
This file builds the browsable static HTML for a generated wiki. It reads the wiki's Markdown pages, evidence file, and diagram file, and produces HTML pages with interactive diagrams. It does not analyze the repository or call an LLM.
```

判定の理由：パッケージコメントと Build の処理のとおり、Markdown のページ、.evidence.json、.diagrams.json を読んで HTML を組み立てており、リポジトリの解析も LLM の呼び出しもない。

## ブロック 2：正しい

```text
Build is the entry point: it loads the evidence and diagrams, parses each page, converts it to HTML with per-page navigation and table of contents, and adds an index.html listing all pages when the wiki has no index page.
```

判定の理由：Build は根拠と図の記録を読み、各ページを解析して変換し、index.md がなければページの一覧を載せた index.html を作るので、記述どおりである。

## ブロック 3：正しい

```text
Options holds the absolute paths for the repository root, wiki directory, and output directory, plus an optional source URL. Options.Link rewrites link targets: wiki pages become relative HTML links, repository files become source links, and unsafe schemes such as javascript: are dropped.
```

判定の理由：Options のフィールドと、Link による書き換え(.md は HTML への相対リンク、リポジトリ内はソースへのリンク、危険なスキームは空文字列)はコードと一致する。

## ブロック 4：正しい

```text
Options.SourceLink and sourceHref build links to source files, optionally with a line anchor. They use the configured source URL when one is set, and otherwise compute a path relative to the output page.
```

判定の理由：sourceHref は SourceURL があればそれを使い、なければ出力ページのディレクトリからの相対パスを計算し、SourceLink は行番号が正なら #L を付ける。別ドライブでの file URL への切り替えは省略されているだけである。

## ブロック 6：正しい

```text
Diagrams are embedded only when the recorded diagram matches the block's source. Otherwise the diagram is shown as static, with zoom and pan only, and the page's count of static diagrams is increased. Interactive diagrams carry their nodes, groups, lines, and source links as JSON in a script tag.
```

判定の理由：diagram は記録の Full() がブロックの中身と一致したときだけ操作できる図にし、そうでなければ Static を数えて拡大縮小と移動だけの図にする。ノード、グループ、線、ソースへのリンクは script 要素の JSON に入る。

## ブロック 7：正しい

```text
The document function assembles the full page: header, left navigation tree, main body, a table of contents built from level-2 headings and unique level-3 headings, and the viewer and Mermaid scripts. The page tree lists pages by directory, and in the side navigation it collapses directories that contain only one subdirectory.
```

判定の理由：document の構成、目次に載せる h2 と重複しない h3、左の一覧で一つのディレクトリだけを持つ階層をまとめる処理は、いずれもコードと一致する。

