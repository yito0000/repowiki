# output-htmlview-htmlview（1 回目）

ソース：[internal/output/htmlview/htmlview.go](../../../../../internal/output/htmlview/htmlview.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 12 ブロック

## ブロック 1：正しい

```text
This file builds static HTML pages for browsing an already generated wiki, using its Markdown pages, evidence file and diagram data. According to the package comment, it neither analyzes the repository nor calls an LLM.
```

判定の理由：パッケージコメントと Build の処理(.evidence.json、.diagrams.json、Markdown の読み込み)に一致する。

## ブロック 2：正しい

```text
Build is the entry point and returns the pages in memory, keyed by output path, together with what should be reported: unlisted blocks per page, diagrams limited to zoom and pan, a missing diagrams file, and the wiki language. Writing files to disk is not done in this file.
```

判定の理由：Build は Result に Files、Unlisted、Static、NoDiagrams、Lang を入れて返し、このファイルにはディスクへの書き込みがない。

## ブロック 3：正しい

```text
Build fails with ErrNoEvidence when the wiki directory has no evidence file. It builds the pages listed in that file, silently skipping any whose Markdown is missing.
```

判定の理由：.evidence.json がなければ ErrNoEvidence を返し、一覧にあって Markdown のないページは報告なしに continue で飛ばす。

## ブロック 4：正しい

```text
The product overview page (index.md) gets a list of all pages appended at its end. If there is no index.md, Build generates an index.html that holds only that list.
```

判定の理由：index.md の本文の末尾にページの一覧を加え、index.md がなければ本文が一覧だけの index.html を作る。

## ブロック 5：正しい

```text
The converter turns parsed blocks into HTML, grouping consecutive list items into one list and consecutive table rows into one table. Each block is matched to the evidence records by its hash: judgment and documentation blocks get a visible mark, and blocks with no record are marked as unlisted and counted.
```

判定の理由：converter.blocks は続く項目と表の行をまとめ、mark はハッシュで記録を引いて判断・文書・記録なしの印を付け、記録なしを数える。

## ブロック 6：正しい

```text
In marked paragraphs and list items, the trailing run of evidence or source links is wrapped in a separate element so it can be told apart from the body. Because the same words can appear in LLM-written text, the split is made at whichever of the two labels occurs last.
```

判定の理由：basisText は二つのラベルの LastIndex の大きいほうで分け、後ろの部分を basis-links の span に入れる。

## ブロック 7：正しい

```text
A Mermaid block becomes an interactive diagram only when the diagrams file has a record for it whose rebuilt text equals the block content. Its nodes can then carry links to source code and wiki pages. Otherwise the diagram only supports zoom and pan and is counted as static.
```

判定の理由：diagram は記録があり rec.Full() が本文と一致するときだけ Interactive を真にしてノードにリンクを付け、それ以外は Static に数える。

## ブロック 8：正しい

```text
Link rewriting points wiki Markdown links to the matching HTML pages and links inside the repository to the source. External http, https and mailto links and in-page anchors are kept. Targets with any other scheme, such as javascript or data, are not turned into links.
```

判定の理由：Link と unsafeScheme の処理に一致し、許可外のスキームには空の文字列を返してリンクにしない。

## ブロック 9：正しい

```text
Source links go under SourceURL when it is set. Otherwise they are relative paths from the HTML output to the repository file, falling back to a file URL when no relative path can be made, for example across drives.
```

判定の理由：sourceHref は SourceURL があればその下のリンク、なければ相対パスを返し、filepath.Rel が失敗すれば file の URL を返す。

## ブロック 10：正しい

```text
Each page is laid out with a header, a page tree on the left, the body, and a table of contents of level 2 and 3 headings. Level 3 headings whose text repeats are left out, and the table of contents appears only when it has more than one entry.
```

判定の理由：document はヘッダー、左の一覧、本文、目次を並べ、文言が重複する h3 を除き、項目が 2 つ以上のときだけ目次を出す。

## ブロック 11：正しい

```text
The page tree follows the directory hierarchy in the same reading order as the product overview's table of contents. In the side navigation, a directory's index.md becomes the link on the directory name, and chains of directories with no pages and a single subdirectory are merged to keep nesting shallow.
```

判定の理由：pageTree は render.ComparePages で並べ、左の一覧では index.md をディレクトリ名のリンクにし、ページのない単一の子だけの階層をまとめる。

## ブロック 12：正しい

```text
Heading IDs follow GitHub's rules (lowercase, symbols dropped, spaces turned into hyphens), and duplicates get a numeric suffix.
```

判定の理由：headingID は小文字化、記号の削除、空白のハイフンへの置換をし、重複した ID に -1、-2 を付ける。

