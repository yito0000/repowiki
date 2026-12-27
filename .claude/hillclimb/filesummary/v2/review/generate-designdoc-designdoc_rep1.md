# generate-designdoc-designdoc（2 回目）

ソース：[internal/generate/designdoc/designdoc.go](../../../../../internal/generate/designdoc/designdoc.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 1・全 5 ブロック

## ブロック 5：細かい矛盾

```text
The code and codes helpers wrap text in Markdown backticks, using a double-backtick form when the text contains a backtick, and join lists in the language given by the i18n setting. The mdLink helper builds a Markdown link and escapes unbalanced square brackets in the link text.
```

判定の理由：mdLink は対応の取れない角括弧をエスケープするとあるが、実際は "[" と "]" の個数だけを比べ、個数が違うときに全ての角括弧をエスケープする。そのため "]x[" のように個数が同じで対応が取れていないまれなテキストでは、エスケープされず記述が成り立たない。

```go
	if strings.Count(text, "[") != strings.Count(text, "]") {
		text = strings.NewReplacer("[", `\[`, "]", `\]`).Replace(text)
	}
```

## ブロック 4：確かめられない

```text
The diagram method adds a Mermaid code block whose evidence is the IDs of the nodes drawn in it, and keeps the diagram value on the block as auxiliary data for later checks.
```

判定の理由：Mermaid のコードブロックの追加、描いたノードの ID を根拠とすること、図の値を補助データとして持たせることは正しい。ただし「後の検査のため」という用途は、Diagram を使う側のコードが資料にないため確認できない。

## ブロック 1：正しい

```text
This file defines the Page type that holds a design-doc page as a list of blocks, plus the Links interface the renderer implements for relative page and source links.
```

判定の理由：Page は Path と Blocks を持つ型、Links はページとソースへの相対リンクを返すインターフェースで、render が実装を渡すとコメントにあり、記述と一致する。

## ブロック 2：正しい

```text
The package comment says pages are assembled from the structure graph under design/ and returned as blocks, with fact checking and writing left to the render step.
```

判定の理由：パッケージコメントに、構造グラフから design/ の下のページを組み立ててブロックの列で返し、根拠の検査と書き出しは render に任せるとあり、記述と一致する。

## ブロック 3：正しい

```text
The Page helper methods heading, header, row, item, and para append block values to the page. The fact helper sets each block's basis to fact and records its evidence node IDs, so every generated statement carries its sources.
```

判定の理由：各メソッドは Blocks にブロックを追加し、fact は Basis を Fact にして渡された根拠を Evidence に記録する。para、row、item は fact を経由するので、事実の記述が根拠を持つという説明はコードに沿う。

