# Design

## Context

設計の判断は [構造グラフと根拠](../../../docs/design/graph.md) にまとめてある。
この文書では、実装の形に関わる決定だけを書く。
現在の `internal/graph` は `Node{ID, Kind, Name, Location}` と `Edge{From, To, Kind}` を持ち、辺は線形のスライスで保持している。

## Goals / Non-Goals

**Goals:**

- 後続の解析器（CI、SQL、インフラ、入口）が、`Node` の共通項目を変えずに種類ごとの属性を足せる形にする
- 内容ハッシュと直列化が、解析の順序や OS に左右されないようにする

**Non-Goals:**

- 呼び出しグラフ（`calls` の辺）は作らない。`add-architecture-design` で扱う
- 外部パッケージのノードは作らない。`add-entrypoint-config-extraction` で扱う
- グラフの永続化の形式は決めない。キャッシュの側（`add-llm-summaries`）で必要になってから決める

## Decisions

### 属性はインターフェース型の一項目に入れる

`Node` に `Data NodeData` を一つ持たせ、`NodeData` は種類ごとの構造体が実装するインターフェースにする。
取得は `graph.Data[T](n) (T, bool)` のようなジェネリックな関数で行う。
種類ごとに `Node` の項目を足す案は、種類が増えるたびに `Node` が膨らみ、ほとんどの項目が空になるので採らない。
`map[string]any` は、直列化の順序と型の検査を利用者に任せることになるので採らない。

### 内容ハッシュは種類ごとの関数で計算する

ハッシュの対象は種類ごとに違う（宣言はソース、ファイルは属性）。
そこで `NodeData` に `HashInput() []byte` を持たせ、Go の宣言の属性は整形済みのソースを、ファイルの属性は `encoding/json` で直列化した属性を返す。
ハッシュ関数は SHA-256 とする。

### 辺の検索は索引を持つ

現在の `Outgoing` は全辺を走査する。
後続でグラフが大きくなるので、始点ごとの索引を持たせる。
外から見える振る舞いは変えない。

## Risks / Trade-offs

- [`init` の番号は前のファイルに `init` を足すとずれる] → `init` を足す変更はまれなので受け入れる。ずれた場合は `check` が版の不一致として報告する
- [`go/format` の出力は Go の版で変わりうる] → ツールチェーンの版をキャッシュキーに含める（`add-llm-summaries`）ので、版の違いは作り直しで吸収される
