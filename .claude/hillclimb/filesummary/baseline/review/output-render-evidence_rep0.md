# output-render-evidence（1 回目）

ソース：[internal/output/render/evidence.go](../../../../../internal/output/render/evidence.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 5 ブロック

## ブロック 1：正しい

```text
This file defines the data model for the evidence record that the renderer writes next to the generated wiki pages as .evidence.json. The record lists, for each block of each page, which graph nodes support it.
```

判定の理由：EvidenceFileName が .evidence.json を出力先直下の根拠の一覧と定め、EvidenceBlock がページごとのブロックと根拠ノード(Ref)を記録しており、記述と一致する。

## ブロック 2：正しい

```text
Evidence holds the file format version, the repowiki and Go versions, an optional language code and the list of block records. When the language is empty, the file was written by an older version that did not record it, and that version wrote Japanese.
```

判定の理由：Evidence のフィールド構成と、Language が空なら日本語とみなすというコメントおよび Lang の実装に一致する。

## ブロック 3：正しい

```text
An EvidenceBlock is identified by its page path and the hash of its text. It stores the basis and a list of Ref values. Each Ref names a node ID and the version, file and line recorded when the page was generated.
```

判定の理由：EvidenceBlock の Page・Hash・Basis・Evidence と、Ref の ID・Version・File・Line の定義およびコメントに一致する。

## ブロック 4：正しい

```text
Marshal produces deterministic output. It sorts blocks by page path, then by text hash, then by their serialized form as a tie-breaker. It turns a nil block list into an empty array and writes indented JSON without HTML escaping.
```

判定の理由：Marshal は Page、Hash、直列化した JSON の順に比較して並べ、nil の Blocks を空配列にし、SetEscapeHTML(false) と SetIndent で出力しており、記述どおりである。

## ブロック 5：正しい

```text
Pages returns the sorted, de-duplicated paths of recorded pages that end in .md. ReadEvidence loads and parses the JSON file. A missing file yields an error that wraps os.ErrNotExist, and a parse failure is wrapped with the path.
```

判定の理由：Pages は .md で終わるページを重複なく整列して返す。ReadEvidence は os.ReadFile のエラー(os.ErrNotExist を包む)をそのまま返し、解析の失敗はパスを付けて包むので、記述と一致する。

