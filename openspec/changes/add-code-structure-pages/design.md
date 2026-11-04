# Design

## Context

ページの形とリンクの判断は [生成する文書](../../../docs/design/documents.md)、根拠の一覧の形は [構造グラフと根拠](../../../docs/design/graph.md) の「根拠の持たせ方」にある。
この change で決める `.evidence.json` の形とブロックへの分け方は、`add-llm-summaries` と `add-check-command` がそのまま使う。

## Goals / Non-Goals

**Goals:**

- `render` と `check` が同じブロック分割の実装を共有できる形にする
- 事実のブロックと、後で足す LLM のブロックを、同じブロックの型で扱う

**Non-Goals:**

- ファイルの独立したページ（`<ファイル名>.go.md`）は作らない。閾値の判定は `add-llm-summaries` で扱う
- 外部パッケージのノードへのリンクは作らない

## Decisions

### ブロックの型を一つにし、根拠の種類を属性に持つ

ブロックは `{Kind(見出し|段落|表の行|項目), Section, Text, Basis(事実|判断|文書の記載), Evidence []NodeRef}` とする。
事実と LLM のブロックで型を分けると、`render` の並べ替えと `.evidence.json` の書き出しが二重になるためである。

### ブロック分割は Markdown のパーサに頼らず自前の規則で行う

`render` が書くのは見出し、段落、表、箇条書き、Mermaid のコードブロックに限られる。
汎用の Markdown パーサを使うと、`check` が読むときにパーサの版の違いで分け方が変わりうる。
書く側の構文を限定し、その構文だけを読む小さな分割器を `internal/render/block` に置き、`internal/verify` からも使う。

### `.evidence.json` の形

```json
{
  "version": 1,
  "repowiki": "v0.1.0",
  "goVersion": "go1.27.0",
  "blocks": [
    {"page": "modules/example.com/mod/pkg/core/index.md", "hash": "sha256:…",
     "basis": "fact",
     "evidence": [{"id": "example.com/mod/core#Run", "version": "sha256:…",
                   "file": "core/run.go", "line": 12}]}
  ]
}
```

ブロックはページのパス、本文のハッシュの順に並べ、出力を決定的にする。
同じページに同じ本文のブロックが複数あれば、同じ項目を個数分並べる。

### タグの読み取りはこの change では最小限にする

pkg.go.dev のリンクには、解析したコミットに付いたタグだけが要る。
`git tag --points-at HEAD` に相当する読み取りだけをここで実装し、タグのノード化は `add-build-and-release-docs` で行う。

## Risks / Trade-offs

- [公開のホストの一覧は固定で、新しいホストに追従しない] → `--pkgsite` と設定ファイルで上書きできる
- [パッケージのページの事実だけでは内容が薄い] → この change の目的は出力の形を固めることで、本文は `add-llm-summaries` で足す
