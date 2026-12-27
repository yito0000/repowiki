# output-htmlview-htmlview（2 回目）

ソース：[internal/output/htmlview/htmlview.go](../../../../../internal/output/htmlview/htmlview.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 2・確かめられない 0・全 8 ブロック

## ブロック 3：細かい矛盾

```text
A converter handles one page. It turns blocks into HTML: headings get GitHub-style unique IDs and feed the table of contents, consecutive items become one list, and consecutive table rows become one table (a header row starts a new table). Code blocks are escaped, and mermaid blocks go to the diagram path.
```

判定の理由：見出しの ID が一意（unique）になるという主張は常には成り立たない。headingID は元のスラッグの出現回数だけを数え、付けた後の ID を記録しないため、「foo」「foo」「foo-1」のような見出しが並ぶ場合に foo-1 が重複する。

```go
	n := c.ids[s]
	c.ids[s]++
	if n > 0 {
		return fmt.Sprintf("%s-%d", s, n)
	}
	return s
```

## ブロック 4：細かい矛盾

```text
Each block is looked up in the page's evidence by hash. Blocks marked judgment or doc get a visible mark. Blocks with no record get an unlisted mark and are counted. For marked blocks, the trailing evidence or document links are split into a separate span.
```

判定の理由：印の付くブロックの末尾の根拠リンクを別の span に分けるという主張は、basisText を通る段落と項目でだけ成り立つ。印の付いた表の行や見出しの場合は c.inline で変換するだけで、分けない。

```go
					sb.WriteString("<" + tag + ">" + m + c.inline(cell) + "</" + tag + ">")
```

## ブロック 1：正しい

```text
This file is the core of the htmlview package. It builds static viewing HTML from a generated wiki (Markdown pages, the evidence file and the diagrams file), without analyzing the repository or calling an LLM.
```

判定の理由：パッケージコメントと Build の処理のとおり、生成済みの Markdown、.evidence.json、.diagrams.json から静的な HTML を組み立てており、解析や LLM の呼び出しはない。

## ブロック 2：正しい

```text
Build reads the evidence file and the optional diagrams file from the wiki directory. It parses each listed page into blocks, titles it, and converts it to a full HTML document. It returns a Result holding the files, per-page counts of unlisted blocks and static diagrams, a no-diagrams flag, and the language. A missing evidence file gives ErrNoEvidence. If there is no index.md, it generates an index.html that lists all pages.
```

判定の理由：Build の読み込み、ページの変換、Result の各フィールド、ErrNoEvidence、index.md がない場合の index.html の生成は、いずれもコードと一致する。

## ブロック 5：正しい

```text
Mermaid blocks become a figure with embedded JSON diagram data. The diagram is interactive only if a recorded diagram exists and its rebuilt text equals the block text. Otherwise it only supports zoom and pan and is counted as static. For interactive diagrams, nodes get source links from the evidence and page links to the matching HTML pages.
```

判定の理由：diagram は記録があり rec.Full() が本文と一致するときだけ Interactive を真にし、それ以外は Static に数える。ノードのソースリンクとページリンクの付け方も一致する。

## ブロック 6：正しい

```text
The page shell has a top bar, a left page tree, the main body, and a right table of contents. The table of contents shows h2 entries and only those h3 titles that occur once. It is omitted if there is at most one entry. The html lang attribute is also used by the viewer script to pick the language of diagram labels. The page tree sorts pages in reading order. In the side tree, it uses a directory's index page as the directory link and collapses single-child directory chains.
```

判定の理由：document の目次の条件（h2 と一度だけ現れる h3、項目が 1 以下なら省略）と、pageTree の並び、index のリンク化、階層のまとめ方は、いずれもコードと一致する。

## ブロック 7：正しい

```text
Options.Link rewrites link targets. Links to .md files inside the wiki become relative links to the HTML pages. Links into the repository become source links. Plain relative links, http, https and mailto links, and in-page anchors are kept. Links with any other scheme, such as javascript:, give an empty string, so the caller does not make them links. The scheme check ignores whitespace and control characters, as browsers do.
```

判定の理由：Options.Link の書き換えの規則と、安全でないスキームで空の文字列を返す動作はコードと一致する。unsafeScheme は前後の空白と制御文字、途中のタブと改行を無視しており、ブラウザと同じ扱いという説明に沿う。

## ブロック 8：正しい

```text
Source links point under SourceURL when it is set. Otherwise they are relative paths from the output page to the repository file, with a file URL as a fallback when no relative path exists, for example across drives. A positive line number adds an #L anchor. Path helpers handle relative path computation and URL escaping.
```

判定の理由：sourceHref と SourceLink は、SourceURL の下へのリンク、相対パス、相対パスを作れないときの file の URL、正の行番号での #L の付加を、説明のとおりに行う。

