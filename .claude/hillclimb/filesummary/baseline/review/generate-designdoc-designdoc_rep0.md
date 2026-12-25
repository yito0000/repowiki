# generate-designdoc-designdoc（1 回目）

ソース：[internal/generate/designdoc/designdoc.go](../../../../../internal/generate/designdoc/designdoc.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
This file is the base of the designdoc package, which builds design-document pages (under design/) from the structure graph. Pages are returned as sequences of blocks, and checking the evidence and writing the output are left to the render step.
```

判定の理由：パッケージコメントの記述(design/ の下の設計書ページを構造グラフから組み立て、ブロック列で返し、検査と書き出しは render に任せる)と一致する。

## ブロック 2：正しい

```text
Page is the assembled page type. It holds a slash-separated output path and an ordered list of blocks.
```

判定の理由：Page は Path(スラッシュ区切りの出力先からのパス)と Blocks のスライスを持ち、記述どおりである。

## ブロック 3：正しい

```text
Links is an interface that render implements. It creates relative links from a page to other pages and to source files, and it supplies the language used for fixed wording.
```

判定の理由：Links は Page、Source、Lang の3メソッドを持つインターフェースで、コメントに render が実装を渡すとあり、記述と一致する。

## ブロック 4：正しい

```text
The Page helper methods append blocks to a page. heading and header add structural blocks without evidence. para, row and item go through fact, which marks the block as a fact and attaches its evidence IDs.
```

判定の理由：heading と header は根拠なしでブロックを直接追加し、para、row、item は fact を通して Basis を Fact にし Evidence を設定するため、記述どおりである。

## ブロック 5：正しい

```text
The diagram method adds a mermaid code block built from the diagram source. Its evidence is the IDs of the nodes drawn in the diagram, and the diagram value is kept on the block as auxiliary data.
```

判定の理由：diagram は d.Source() を本文とする mermaid の Code ブロックを追加し、Diagram に図の値を持たせる。根拠が描いたノードの ID であることもコメントと一致する。

## ブロック 6：正しい

```text
The formatting helpers produce Markdown text. code wraps a string in inline code and uses double backticks when the string contains a backtick. codes applies this to each item of a list and joins them in the given language. mdLink builds a Markdown link and escapes square brackets when they are unbalanced in the link text.
```

判定の理由：code はバッククォートを含む場合に二重バッククォートで囲み、codes は各要素に code を適用して lang.Join で連結し、mdLink は角括弧の数が合わないときにエスケープするため、記述どおりである。

