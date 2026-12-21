# ユースケース

入口（HTTP のエンドポイント、CLI のコマンド、gRPC のメソッド、ほかの入口を持たない main）ごとに、静的な呼び出しグラフを辿った処理の流れ。点線の矢印は、インターフェースや関数の値を通した呼び出しで、実際に呼ばれるかを断定できない候補である。

## GET /deep

```mermaid
sequenceDiagram
  participant p0 as GET /deep
  participant p1 as api
  participant p2 as deep
  p0->>p1: deep
  p1->>p2: D1
  Note over p2: 以下省略
```

## POST /orders

注文を検証してから保存する。

```mermaid
sequenceDiagram
  participant p0 as POST /orders
  participant p1 as api
  participant p2 as order
  participant p3 as store
  p0->>p1: create
  p1->>p2: Create
  p2-->>p3: Save
```

## PUT /orders/{id}

```mermaid
sequenceDiagram
  participant p0 as PUT /orders/{id}
  participant p1 as api
  participant p2 as order
  participant p3 as store
  p0->>p1: update
  p1->>p2: Update
  p2-->>p3: Save
```

## main（cmd/tool）

```mermaid
sequenceDiagram
  participant p0 as main（cmd/tool）
  participant p1 as cmd/tool
  participant p2 as deep
  p0->>p1: main
  p1->>p2: D7
```
