# generate-designdoc-designdoc（2 回目）

ソース：[internal/generate/designdoc/designdoc.go](../../../../../internal/generate/designdoc/designdoc.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
This file is the shared base of the designdoc package. It defines the Page type, which holds a page's output path and an ordered list of blocks. It also defines the Links interface and small helpers for building Markdown text. Page builders in the package use these to assemble design pages from the structure graph.
```

判定の理由：Page型(PathとBlocks)、Linksインターフェース、Markdown補助関数の定義はコードどおりで、構造グラフからページを組み立てる点もパッケージコメントと宣言一覧に合致する。

## ブロック 2：正しい

```text
The package comment says pages are returned as sequences of blocks. Checking the evidence and writing the output are left to the render step.
```

判定の理由：パッケージコメントに、ページはブロックの列として返し、根拠の検査と書き出しはrenderに任せると書かれている。

## ブロック 3：正しい

```text
Links is an interface that the render step implements. It produces a relative link from one page to another page, produces a relative link from a page to a source file at a line, and reports the language used for fixed wording. Builders use it so they don't have to compute paths themselves.
```

判定の理由：LinksのPage、Source、Langの各メソッドと、renderが実装を渡すというコメントに合致する。

## ブロック 4：正しい

```text
Page has unexported helper methods that append blocks. heading and header add a heading and a table header row without evidence. para, row and item add a paragraph, a table row and a list item as fact blocks with the given evidence IDs. All three go through fact, which sets the block's basis to fact and attaches the evidence.
```

判定の理由：headingとheaderは根拠なしでブロックを追加し、para、row、itemはfactを経由してBasisとEvidenceを設定しており、記述どおりである。

## ブロック 5：正しい

```text
The diagram method adds a mermaid code block. Its text is the diagram's source, and the diagram value is kept on the block as auxiliary data. The evidence is the IDs of the nodes drawn in the diagram.
```

判定の理由：diagramはLangがmermaidのCodeブロックを追加し、Textにd.Source()、Diagramに&dを持たせる。根拠が描いたノードのIDである点もコメントに合致する。

## ブロック 6：正しい

```text
The text helpers format inline Markdown. code wraps a string in backticks, using double backticks with padding when the string already contains a backtick. codes applies code to each string and joins the results in the given language. mdLink builds a Markdown link and escapes square brackets in the text when they are unbalanced.
```

判定の理由：codeの二重バッククォートと空白、codesのlang.Joinによる連結、mdLinkの角括弧の数が不一致のときのエスケープは、いずれもコードどおりである。

