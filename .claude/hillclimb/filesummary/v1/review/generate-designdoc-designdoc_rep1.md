# generate-designdoc-designdoc（2 回目）

ソース：[internal/generate/designdoc/designdoc.go](../../../../../internal/generate/designdoc/designdoc.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
This file holds the shared foundation of the designdoc package, which assembles the design document pages under design/ from the structure graph. Pages are returned as a sequence of blocks, and evidence checking and writing them out are left to render.
```

判定の理由：パッケージコメントの記述と、Page・Links・共通ヘルパーの宣言に一致する。

## ブロック 2：正しい

```text
Page is an assembled page made of an output path and a list of blocks. The path is slash-separated and relative to the output destination.
```

判定の理由：Page 構造体は Path と Blocks を持ち、Path は出力先からのスラッシュ区切りのパスとコメントにある。

## ブロック 3：正しい

```text
Links is the interface a page uses to build relative links to other pages and to source files, and to obtain the language of fixed wording. The implementation is supplied by render.
```

判定の理由：Links は Page、Source、Lang の三つのメソッドを持ち、render が実装を渡すとコメントにある。

## ブロック 4：正しい

```text
The fact method marks a block with the fact basis, attaches the given evidence and appends it to the page. The paragraph, table row, list item and diagram helpers all go through it, while the heading and header row helpers append their blocks directly without a basis or evidence.
```

判定の理由：fact は Basis と Evidence を設定して追加し、para・row・item・diagram は fact を経由する。heading と header は Basis も Evidence も設定せず直接追加する。

## ブロック 5：正しい

```text
The diagram method adds a Mermaid code block whose evidence is the IDs of the nodes drawn in the diagram. The block also keeps the diagram value as auxiliary data.
```

判定の理由：diagram は Lang が mermaid の Code ブロックを追加し、Diagram に図の値を持たせる。根拠が描いたノードの ID であることもコメントと一致する。

## ブロック 6：正しい

```text
The text helpers format Markdown: code wraps a string as inline code, using double backticks when the string itself contains a backtick, and codes does this for a list and joins it according to the language. mdLink builds a link and escapes square brackets in the link text when their opening and closing counts differ.
```

判定の理由：code はバッククォートを含む場合に二重バッククォートで囲み、codes は各要素に code を適用して lang.Join で結合する。mdLink は角括弧の開きと閉じの数が異なるときだけエスケープする。

