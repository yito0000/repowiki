# output-render-evidence（2 回目）

ソース：[internal/output/render/evidence.go](../../../../../internal/output/render/evidence.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 5 ブロック

## ブロック 1：正しい

```text
This file defines the data model for the evidence file, a JSON record placed directly under the output directory. The record lists which graph nodes support each generated block of each wiki page. It also provides reading, deterministic serialization, and page listing.
```

判定の理由：出力先直下の .evidence.json のデータ構造を定義し、読み込み、決定的な直列化、ページ一覧を提供するという記述はコードとコメントに一致する。

## ブロック 2：正しい

```text
Evidence holds the format version, the repowiki version, the Go version, an optional language code, and the list of block records. When the language is empty, Lang treats the file as written in Japanese by an older version that did not record the language. Otherwise it resolves the code through the i18n package.
```

判定の理由：Evidence のフィールド構成と、Language が空なら i18n.Ja を返し、それ以外は i18n.Of で解決する Lang の動作はコードと一致する。

## ブロック 3：正しい

```text
Each EvidenceBlock is identified by its page path and a hash of its body. It may carry a basis and a list of Ref entries. A Ref stores the evidence node ID, the version at generation time, and an optional file and line.
```

判定の理由：EvidenceBlock の Page・Hash・Basis・Evidence と、Ref の ID・Version・任意の File・Line はコードの定義とコメントに一致する。

## ブロック 4：正しい

```text
Marshal produces deterministic output. It sorts a copy of the blocks by page path, then by hash, and uses each block's own JSON as the final tie-breaker. A nil block list is written as an empty array. The encoder uses two-space indentation and does not escape HTML.
```

判定の理由：ブロックのコピーをページ、ハッシュ、JSON の順で並べ、nil でも空配列として書き、2 スペースのインデントで HTML をエスケープしないという記述はコードと一致する。

## ブロック 5：正しい

```text
Pages returns the sorted, de-duplicated page paths found in the recorded blocks, keeping only paths that end in .md. ReadEvidence loads and parses the JSON file. A missing file returns the underlying os error, and a parse failure is wrapped with the path.
```

判定の理由：Pages は .md で終わるページだけを重複なしで整列して返し、ReadEvidence は os.ReadFile のエラーをそのまま返し、解析エラーはパスを付けて包むため、記述はコードと一致する。

