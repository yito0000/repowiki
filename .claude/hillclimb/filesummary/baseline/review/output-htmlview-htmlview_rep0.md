# output-htmlview-htmlview（1 回目）

ソース：[internal/output/htmlview/htmlview.go](../../../../../internal/output/htmlview/htmlview.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 10 ブロック

## ブロック 1：正しい

```text
This file builds the static, browsable HTML view of an already generated wiki. It reads the Markdown pages and the .evidence.json and .diagrams.json files, and it does no repository analysis and makes no LLM calls.
```

判定の理由：パッケージコメントと Build の処理(.evidence.json、.diagrams.json、Markdown の読み込み)に一致し、解析や LLM の呼び出しもない。

## ブロック 2：正しい

```text
Build is the entry point. It loads the evidence file, which must exist, and the optional diagrams file. It parses each listed page into blocks and converts each page to HTML. It also adds a page-list index.html when the wiki has no index.md. The Result it returns holds the files plus per-page counts of unlisted blocks and static diagrams.
```

判定の理由：Build は .evidence.json がなければ ErrNoEvidence を返し、.diagrams.json の欠如は NoDiagrams として許容する。index.md がないときの index.html の生成と Result の内容も記述どおり。

## ブロック 3：正しい

```text
Options carries absolute paths for the repository root, the wiki directory and the HTML destination. It also carries an optional source URL. Result reports the generated files, the unlisted and static counts, whether diagrams data was missing, and the language used for labels.
```

判定の理由：Options と Result のフィールドおよびコメントと一致する。

## ブロック 4：正しい

```text
The converter turns one page's blocks into HTML. Consecutive items are grouped into one list, and consecutive table rows are grouped into one table, with a new table starting at a header row. Code blocks are escaped, and Mermaid code blocks are routed to the diagram handler. Headings get GitHub-style slug IDs, with numeric suffixes added to duplicates, and level 2 and 3 headings are collected for the table of contents.
```

判定の理由：blocks と headingID の処理(項目と表の行のまとめ、見出し行での表の分割、エスケープ、Mermaid の振り分け、重複 ID の接尾辞、h2 と h3 の目次)と一致する。

## ブロック 5：正しい

```text
Each block is looked up in the evidence by its hash and gets a mark showing whether it is judgment-based, doc-based, or unlisted. Fact blocks get no mark. Unlisted blocks are counted per page. For marked blocks, basisText splits the trailing evidence or source links into a separate span.
```

判定の理由：mark はハッシュで根拠を引き、判断・文書・記録なしの印を返して記録なしをページごとに数える。basisText は印のあるブロックの末尾のリンク列を別の span に分ける。

## ブロック 6：正しい

```text
A Mermaid block becomes a figure with embedded JSON data and the original source. The diagram is interactive only when a record in the diagrams file matches the block and rebuilds exactly to the block text. In that case nodes get source links and page links. Otherwise the diagram is zoom and pan only, and it is counted as static.
```

判定の理由：diagram は記録が見つかり rec.Full() が本文と一致するときだけ Interactive を真にしてノードのリンクを付け、それ以外は Static に数える。

## ブロック 7：正しい

```text
The document function assembles the full HTML page. It includes a header, a left page tree, the main body and a right table of contents. The table of contents appears only when it has more than one entry, and it leaves out repeated h3 texts. The page also loads the stylesheet, Mermaid and the viewer script with relative paths. The html lang attribute is also used by the viewer script for diagram labels.
```

判定の理由：document の構成、目次の表示条件(2 件以上)、重複する h3 の除外、相対パスでの資源の読み込みと一致する。lang 属性を viewer.js が使うこともコメントに書かれている。

## ブロック 8：正しい

```text
The pageTree function renders page paths as a nested directory list in reading order. The sidebar version marks the current page. It uses a directory's index.md as the directory link and collapses directory chains that contain no pages and only one subdirectory.
```

判定の理由：pageTree の並び順、左の一覧での現在ページの印、index.md をディレクトリのリンクにする処理、ページのない単一階層のまとめと一致する。

## ブロック 9：正しい

```text
Options.Link rewrites link targets inside pages. Links to .md files in the wiki become relative HTML links. Links into the repository become source links. Plain relative links, http, https and mailto links, and anchors are left unchanged. Links with any other scheme, such as javascript:, return an empty string so the caller does not make a link. The unsafe-scheme check imitates the browser by ignoring surrounding whitespace and control characters and embedded tabs and newlines.
```

判定の理由：Options.Link と unsafeScheme の分岐(.md、リポジトリ内、そのまま残すリンク、空文字列を返すスキーム)および空白・制御文字の扱いと一致する。

## ブロック 10：正しい

```text
SourceLink and sourceHref build links to source files. They use the configured source URL when one is set. Otherwise they use a relative path from the HTML page to the repository, falling back to a file URL when no relative path can be made, for example across drives. A line number above zero adds an #L anchor. The helpers relPath and escapePath handle slash-separated relative paths and URL escaping.
```

判定の理由：SourceLink と sourceHref は SourceURL、相対パス、file URL の順に使い分け、line が 0 より大きいときに #L を付ける。relPath と escapePath の説明も正しい。

