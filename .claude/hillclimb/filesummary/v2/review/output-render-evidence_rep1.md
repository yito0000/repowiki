# output-render-evidence（2 回目）

ソース：[internal/output/render/evidence.go](../../../../../internal/output/render/evidence.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 3：重い矛盾

```text
Each block is identified by its page path and a hash of its body. A reference records the node ID, the version that generated it, and optionally a file and line.
```

判定の理由：Ref の Version を「それを生成した版」とする主張が誤り。実際は根拠のノードの生成時点での版であり、生成したツールの版は Evidence の Repowiki に別に記録されるため、通常の利用で常に意味を取り違える。

```go
// Ref は根拠のノードと、生成時の版と位置。
type Ref struct {
	ID      string `json:"id"`
	Version string `json:"version"`
```

## ブロック 1：正しい

```text
This file defines the data model for .evidence.json, the record that links each generated wiki block to the source nodes that support it.
```

判定の理由：Evidence、EvidenceBlock、Ref の型が .evidence.json の内容を定義し、ブロックと根拠のノードを結び付けている。

## ブロック 2：正しい

```text
.evidence.json is placed directly under the output directory and holds the evidence list for the generated pages.
```

判定の理由：EvidenceFileName のコメントに、出力先の直下に置く根拠の一覧のファイル名とあり、記述と一致する。

## ブロック 4：正しい

```text
The page language is stored in the Language field. An empty value means the file was written by a version that did not record the language, and it is treated as Japanese.
```

判定の理由：Language が空なら言語を記録していなかった版が書いたものとされ、Lang は i18n.Ja を返すので正しい。

## ブロック 5：正しい

```text
Marshal writes a deterministic JSON form: blocks are sorted by page path, then by hash, and HTML is not escaped.
```

判定の理由：Marshal は Page、Hash の順に並べ（同じなら直列化した内容で比較）、SetEscapeHTML(false) で出力するので正しい。

## ブロック 6：正しい

```text
Pages returns the distinct Markdown page paths recorded in the blocks, sorted alphabetically.
```

判定の理由：Pages は .md で終わるページのパスを重複なく集め、sort.Strings で並べて返すので正しい。

## ブロック 7：正しい

```text
ReadEvidence loads and decodes the file at the given path. A missing file returns an error that wraps os.ErrNotExist, and a decoding failure includes the path in the error.
```

判定の理由：os.ReadFile のエラーをそのまま返すため、ファイルがなければ os.ErrNotExist を包んだエラーになり、デコードの失敗ではパスを付けたエラーを返す。

