# generate-designdoc-designdoc（1 回目）

ソース：[internal/generate/designdoc/designdoc.go](../../../../../internal/generate/designdoc/designdoc.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
The designdoc package assembles design-doc pages under design/ from the structural graph. Each page is returned as a sequence of blocks, and checking the evidence and writing the output are left to the render step.
```

判定の理由：パッケージコメントの記述(構造グラフから design/ の下のページを組み立て、ブロックの列で返し、根拠の検査と書き出しは render に任せる)と一致する。

## ブロック 2：正しい

```text
Page holds one assembled page: a slash-separated path relative to the output directory and its ordered list of blocks.
```

判定の理由：Page は出力先からのスラッシュ区切りの Path と、block.Block のスライス Blocks を持つ構造体であり、記述どおり。

## ブロック 3：正しい

```text
The Links interface is implemented by render. It supplies relative links between pages, relative links to source files with line numbers, and the language used for fixed wording.
```

判定の理由：Links は Page、Source(line 引数あり)、Lang を持ち、コメントに render が実装を渡すとあるため、記述と一致する。

## ブロック 4：正しい

```text
The Page methods heading, header, row, item, and para append blocks to the page. Content blocks made by fact are marked as fact-based and carry the node IDs that support them as evidence.
```

判定の理由：各メソッドは p.Blocks にブロックを追加し、fact は Basis を block.Fact にして渡された evidence を設定する。根拠がノードの ID であることも diagram のコメントと整合する。

## ブロック 5：正しい

```text
The diagram method adds a mermaid code block whose evidence is the IDs of the nodes drawn in it. The diagram value is kept on the block as auxiliary data.
```

判定の理由：diagram は Lang が mermaid の Code ブロックを追加し、Diagram に図の値を持たせる。根拠が描いたノードの ID であることもコメントどおり。

## ブロック 6：正しい

```text
The helpers code, codes, and mdLink format Markdown. code wraps text in backticks and uses double backticks when the text contains a backtick. codes joins several code spans using the language's list separator. mdLink escapes unbalanced square brackets in the link text.
```

判定の理由：code はバッククォートを含む場合に二重のバッククォートで囲み、codes は lang.Join で連結し、mdLink は角括弧の開きと閉じの数が異なるときにエスケープするため、記述と一致する。

