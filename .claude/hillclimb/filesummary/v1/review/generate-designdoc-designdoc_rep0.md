# generate-designdoc-designdoc（1 回目）

ソース：[internal/generate/designdoc/designdoc.go](../../../../../internal/generate/designdoc/designdoc.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
This file defines the shared base of the designdoc package, which builds the design-document pages under design/ from the structure graph. Pages are returned as a sequence of blocks, and checking the evidence and writing the output are left to render.
```

判定の理由：パッケージコメントと、Page・Links・共通ヘルパーの定義に一致する。

## ブロック 2：正しい

```text
Page is an assembled page: Path is a slash-separated path relative to the output destination, and Blocks holds the page content.
```

判定の理由：Page 構造体の Path と Blocks の定義およびコメントに一致する。

## ブロック 3：正しい

```text
Links is the interface through which pages obtain relative links to other pages and to source files in the repository, along with the language for fixed wording. The implementation is supplied by render.
```

判定の理由：Links インターフェースの Page・Source・Lang の各メソッドと、render が実装を渡すというコメントに一致する。

## ブロック 4：正しい

```text
The unexported Page methods append blocks. Paragraphs, table rows, list items and diagrams go through fact, which marks the block as a fact and attaches the given evidence IDs. Headings and header rows are appended without a basis or evidence.
```

判定の理由：para・row・item・diagram は fact を経由して Basis と Evidence を設定し、heading と header はどちらも設定せずにブロックを足すため、記述は正しい。

## ブロック 5：正しい

```text
A diagram block is a mermaid code block whose evidence is the IDs of the nodes drawn in it. The diagram value is also kept on the block as auxiliary data.
```

判定の理由：diagram は Lang が mermaid の Code ブロックを作り、Diagram に図の値を持たせる。根拠が描いたノードの ID であることもコメントに一致する。

## ブロック 6：正しい

```text
Small Markdown helpers handle formatting. code wraps a string as inline code, using double backticks when the string itself contains a backtick. codes does this for a list and joins the results according to the language. mdLink builds a link and escapes square brackets in the link text only when their counts do not match.
```

判定の理由：code はバッククォートを含む場合に二重バッククォートで囲み、codes は lang.Join で連結し、mdLink は角括弧の数が一致しないときだけエスケープするため、記述は正しい。

