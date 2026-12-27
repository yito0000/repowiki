# output-htmlview-htmlview（2 回目）

ソース：[internal/output/htmlview/htmlview.go](../../../../../internal/output/htmlview/htmlview.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 13 ブロック

## ブロック 1：正しい

```text
This file builds static HTML for viewing an already generated wiki, with diagrams the reader can manipulate. Its input is the Markdown pages, .evidence.json and .diagrams.json. It neither analyzes the repository nor calls an LLM.
```

判定の理由：パッケージのコメントと Build の処理(.evidence.json、.diagrams.json、Markdown の読み込み)に一致する。

## ブロック 2：正しい

```text
Build is the entry point. It takes Options with the repository root, wiki and destination directories and an optional source URL, and returns a Result. The Result holds the HTML files in memory along with counts and flags to report to the user.
```

判定の理由：Options と Result のフィールド、および Build のシグネチャに一致する。

## ブロック 3：正しい

```text
Build returns ErrNoEvidence when .evidence.json is missing. It takes the page list and the label language from that file, and skips listed pages whose Markdown file does not exist. A missing diagrams file is recorded as NoDiagrams in the Result.
```

判定の理由：ErrNoEvidence の返却、ev.Pages() と ev.Lang() の使用、存在しないページの読み飛ばし、NoDiagrams の設定はいずれもコードどおり。

## ブロック 4：正しい

```text
A list of all pages is appended to the end of index.md's HTML. If there is no index.md, Build generates an index.html that contains only that list.
```

判定の理由：index.md の本文の末尾に全ページの一覧を加え、index.md がなければ一覧だけを本文とする index.html を作っている。

## ブロック 5：正しい

```text
The converter turns one page's parsed blocks into HTML, merging consecutive list items into one list and consecutive table rows into one table. A new header row starts a separate table. It also collects level 2 and 3 headings for the in-page table of contents.
```

判定の理由：converter.blocks は続く項目と表の行をまとめ、見出しの行で表を分け、h2 と h3 を toc に集めている。

## ブロック 6：正しい

```text
Blocks are matched to evidence records by page and content hash. Blocks based on LLM judgment or on documentation get a visible mark, and factual ones get none. Blocks with no record are marked as unlisted and counted per page.
```

判定の理由：byHash によるページとハッシュでの照合と、mark の印付けおよび Unlisted の計数に一致する。

## ブロック 7：正しい

```text
For marked paragraphs and list items, the trailing run of evidence or source links is wrapped in its own element so it can be told apart from the body. The split uses the last occurrence of either label, because the same words may also appear in LLM-written text.
```

判定の理由：basisText は二つの印の LastIndex の大きいほうで分け、後ろを basis-links の span に入れている。理由もコメントと一致する。

## ブロック 8：正しい

```text
Heading IDs follow GitHub's slug rule: lowercase, symbols dropped, spaces turned into hyphens, and numeric suffixes for duplicates. This keeps in-page anchors written for the Markdown working in the HTML.
```

判定の理由：headingID は小文字化、記号の除去、空白のハイフン化、重複時の連番を行い、Link は # で始まるリンクをそのまま残すので、記述に沿う。

## ブロック 9：正しい

```text
A Mermaid block becomes a figure with embedded JSON data and the escaped diagram source. It is interactive only when the .diagrams.json record rebuilds to exactly the same text, and then its nodes can carry source and page links. Otherwise the diagram only supports zoom and pan and is counted in Static.
```

判定の理由：diagram は rec.Full() が本文と一致するときだけ Interactive を真にしてノードに Source と Page を付け、それ以外は Static に数えている。

## ブロック 10：正しい

```text
Link rewrites targets in page text. Links to .md files inside the wiki become relative HTML links, and links into the repository become source links. Schemes other than http, https and mailto yield an empty string so no link is created, which guards against javascript: or data: URLs.
```

判定の理由：Link と unsafeScheme の処理に一致し、許可されないスキームには空の文字列を返す。

## ブロック 11：正しい

```text
Source links point under SourceURL when it is set. Otherwise they are relative paths from the HTML page to the repository file, falling back to a file URL when no relative path can be formed, such as across drives. SourceLink also appends a line anchor when a line number is given.
```

判定の理由：sourceHref の SourceURL の優先、相対パス、file URL への切り替えと、SourceLink の #L の付加に一致する。

## ブロック 12：正しい

```text
The document function assembles each page with a header, a left page tree, the body and a right table of contents. The contents list omits level 3 headings whose text repeats on the page and is shown only when it has more than one entry.
```

判定の理由：document の構成と、重複する h3 の除外、項目が 2 つ以上のときだけ目次を出す条件に一致する。

## ブロック 13：正しい

```text
pageTree renders the pages as a nested list by directory, in the same reading order as the product overview. In the sidebar form it highlights the current page, turns a directory's index.md into the directory link, and collapses chains of single-child directories to reduce nesting.
```

判定の理由：pageTree の階層のリスト、ComparePages による並び、左の一覧での現在ページの印、index.md のリンク化、単独のディレクトリの階層の統合に一致する。

