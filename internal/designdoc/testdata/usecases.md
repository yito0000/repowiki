# ユースケース

入口（HTTP のエンドポイント、CLI のコマンド、gRPC のメソッド、ほかの入口を持たない main）ごとに、静的な呼び出しグラフを辿った処理の流れ。点線の矢印は、インターフェースや関数の値を通した呼び出しで、実際に呼ばれるかを断定できない候補である。

## GET /deep

```mermaid
sequenceDiagram
  participant p0 as GET /deep
  participant p1 as api.handler.deep
  participant p2 as deep.D1
  participant p3 as deep.D2
  participant p4 as deep.D3
  participant p5 as deep.D4
  p0->>p1: deep
  p1->>p2: D1
  p2->>p3: D2
  p3->>p4: D3
  p4->>p5: D4
  Note over p5: 以下省略
```

## POST /orders

注文を検証してから保存する。

```mermaid
sequenceDiagram
  participant p0 as POST /orders
  participant p1 as api.handler.create
  participant p2 as order.Service.Create
  participant p3 as order.Order.Validate
  participant p4 as errors.New
  participant p5 as store.memStore.Save
  participant p6 as store.sqlStore.Save
  participant p7 as sql.DB.ExecContext
  participant p8 as http.Error
  participant p9 as http.Request.Context
  p0->>p1: create
  p1->>p2: Create
  p2->>p3: Validate
  p3->>p4: New
  p2-->>p5: Save
  p2-->>p6: Save
  p6->>p7: ExecContext
  p1->>p8: Error
  p1->>p9: Context
```

## PUT /orders/{id}

```mermaid
sequenceDiagram
  participant p0 as PUT /orders/{id}
  participant p1 as api.handler.update
  participant p2 as order.Service.Update
  participant p3 as order.Order.Validate
  participant p4 as errors.New
  participant p5 as store.memStore.Save
  participant p6 as store.sqlStore.Save
  participant p7 as sql.DB.ExecContext
  participant p8 as http.Error
  participant p9 as http.Request.Context
  p0->>p1: update
  p1->>p2: Update
  p2->>p3: Validate
  p3->>p4: New
  p2-->>p5: Save
  p2-->>p6: Save
  p6->>p7: ExecContext
  p1->>p8: Error
  p1->>p9: Context
```

## main（cmd/tool）

```mermaid
sequenceDiagram
  participant p0 as main（cmd/tool）
  participant p1 as tool.main
  participant p2 as deep.D7
  p0->>p1: main
  p1->>p2: D7
```
