# output-render-evidence（1 回目）

ソース：[internal/output/render/evidence.go](../../../../../internal/output/render/evidence.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
This file defines the data model of the evidence list, a JSON file named .evidence.json placed directly under the output directory. It also provides the means to read it, serialize it, and query it.
```

判定の理由：EvidenceFileName の定数とコメント、型定義、ReadEvidence・Marshal・Pages・Lang の内容と一致する。

## ブロック 2：正しい

```text
Evidence holds a format version, the repowiki and Go versions, the language of the fixed page text, and a list of block records. Each EvidenceBlock is identified by its page path and body hash, and can carry a basis and a list of Ref values.
```

判定の理由：Evidence と EvidenceBlock のフィールドおよびコメントと一致する。

## ブロック 3：正しい

```text
A Ref records an evidence node together with its version and position at generation time.
```

判定の理由：Ref は ID、Version、File、Line を持ち、コメントの「生成時の版と位置」とも一致する。

## ブロック 4：正しい

```text
Lang returns the language of the fixed page text. An empty language means the file was written in Japanese by a version that did not record the language.
```

判定の理由：Lang は Language が空なら i18n.Ja を返し、空の意味もフィールドのコメントと一致する。

## ブロック 5：正しい

```text
Marshal produces deterministic bytes by sorting a copy of the blocks by page path, then body hash, then each block's own JSON encoding as a tie-breaker. It leaves the receiver's block order unchanged, writes an empty list instead of null when there are no blocks, and emits indented JSON without HTML escaping.
```

判定の理由：ブロックのコピーをページ、ハッシュ、JSON 表現の順で並べ、空の場合は空配列を出力し、インデントありで HTML エスケープを無効にしており、記述どおりである。

## ブロック 6：正しい

```text
Pages returns the sorted, de-duplicated page paths found in the records, keeping only those ending in .md.
```

判定の理由：Pages は .md で終わるページだけを重複なしで集め、sort.Strings で並べて返す。

## ブロック 7：正しい

```text
ReadEvidence loads and decodes the file at the given path. Read errors are returned as they are, so a missing file can be detected as os.ErrNotExist, while decoding errors are wrapped with the path.
```

判定の理由：os.ReadFile のエラーはそのまま返し、json.Unmarshal のエラーはパスを付けて %w で包んでいる。

