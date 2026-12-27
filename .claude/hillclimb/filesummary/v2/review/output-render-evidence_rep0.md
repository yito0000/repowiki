# output-render-evidence（1 回目）

ソース：[internal/output/render/evidence.go](../../../../../internal/output/render/evidence.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 4 ブロック

## ブロック 1：正しい

```text
evidence.go defines the on-disk record of where each generated wiki block's content came from. It is written as a .evidence.json file in the output directory and is keyed by page path and content hash.
```

判定の理由：EvidenceFileName は ".evidence.json" で出力先の直下に置くとあり、EvidenceBlock はページのパスと本文のハッシュで識別されるため、記述はコードと一致する。

## ブロック 2：正しい

```text
The Evidence type holds a format version, the repowiki and Go versions that produced it, an optional page language, and a list of blocks. The Lang method maps an empty language to Japanese, which the comments say is the default for older versions that did not record a language.
```

判定の理由：Evidence のフィールド構成と、Language が空なら Lang が i18n.Ja を返すこと、およびコメントの説明はいずれも記述どおりである。

## ブロック 3：正しい

```text
Each EvidenceBlock records a page, a hash of the block body, an optional basis, and the node references (ID, version, file, line) that support it. Marshal sorts blocks by page, then hash, so the serialized output is deterministic.
```

判定の理由：EvidenceBlock と Ref のフィールドは記述どおりで、Marshal はページ、ハッシュの順（同順位は直列化した内容）で並べて決定的な出力にする。

## ブロック 4：正しい

```text
Pages returns the sorted, de-duplicated list of recorded Markdown page paths. ReadEvidence loads the JSON file and wraps parse errors with the file path; a missing file returns the underlying not-exist error.
```

判定の理由：Pages は .md のページだけを重複なしで整列して返し、ReadEvidence は解析エラーをパス付きで包み、ファイルがなければ os.ReadFile のエラーをそのまま返すため、記述と一致する。

