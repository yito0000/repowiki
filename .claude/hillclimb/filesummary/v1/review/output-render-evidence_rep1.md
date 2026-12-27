# output-render-evidence（2 回目）

ソース：[internal/output/render/evidence.go](../../../../../internal/output/render/evidence.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
Defines the data model of the .evidence.json file kept directly under the output directory, together with its deterministic serialization and loading. The file records, per page block, which graph nodes support it.
```

判定の理由：EvidenceFileName のコメント、Evidence 型、Marshal、ReadEvidence の内容と一致する。ブロックごとに根拠ノードを記録する点も EvidenceBlock と Ref から確認できる。

## ブロック 2：正しい

```text
Evidence holds a format version, the repowiki and Go versions, the language of the fixed page text, and a list of EvidenceBlock entries. Each entry is identified by page path and body hash, and may carry a basis and a list of Ref values giving a node ID, its version, and optionally its file and line at generation time.
```

判定の理由：Evidence、EvidenceBlock、Ref の各フィールドと omitempty の指定に一致する。

## ブロック 3：正しい

```text
An empty Language means the file was written in Japanese by a version that did not yet record the language, so Lang returns Japanese in that case.
```

判定の理由：Language のコメントと、空文字のとき i18n.Ja を返す Lang の実装に一致する。

## ブロック 4：正しい

```text
Marshal produces deterministic JSON by sorting a copy of the blocks by page, then hash, then each block's own JSON encoding as a tie-breaker, leaving the receiver unchanged. It writes an empty array rather than null when there are no blocks, indents with two spaces, and does not escape HTML characters.
```

判定の理由：ブロックのコピーを Page、Hash、JSON 文字列の順で並べ替え、nil を空配列に置き換え、2 スペースのインデントと SetEscapeHTML(false) で出力しており、記述どおりである。

## ブロック 5：正しい

```text
Pages returns the sorted, de-duplicated page paths found in the blocks, keeping only those that end in .md.
```

判定の理由：Pages は .md で終わるページのパスだけを重複なく集め、ソートして返しており、記述どおりである。

## ブロック 6：正しい

```text
ReadEvidence reads and decodes the file at the given path. A read error is returned as is, so a missing file can be detected as os.ErrNotExist, while a JSON decoding error is wrapped with the path.
```

判定の理由：os.ReadFile のエラーはそのまま返し、JSON のデコードエラーは %s: %w でパスを付けて包んでおり、記述どおりである。

