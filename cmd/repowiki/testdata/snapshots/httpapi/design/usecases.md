# ユースケース

入口（HTTP のエンドポイント、CLI のコマンド、gRPC のメソッド、ほかの入口を持たない main）ごとに、静的な呼び出しグラフを辿った処理の流れ。点線の矢印は、インターフェースや関数の値を通した呼び出しで、実際に呼ばれるかを断定できない候補である。

## ANY /legacy/*

```mermaid
sequenceDiagram
  participant p0 as ANY /legacy/*
  participant p1 as legacy.Handler
  participant p2 as http.NewServeMux
  participant p3 as http.ServeMux.HandleFunc
  p0->>p1: Handler
  p1->>p2: NewServeMux
  p1->>p3: HandleFunc
```

## GET /healthz

```mermaid
sequenceDiagram
  participant p0 as GET /healthz
  participant p1 as api.Health
  p0->>p1: Health
```

## GET /orders

```mermaid
sequenceDiagram
  participant p0 as GET /orders
  participant p1 as api.orders.List
  participant p2 as json.Encoder.Encode
  participant p3 as json.NewEncoder
  p0->>p1: List
  p1->>p2: Encode
  p1->>p3: NewEncoder
```

## POST /orders

```mermaid
sequenceDiagram
  participant p0 as POST /orders
  participant p1 as api.orders.Create
  participant p2 as json.Decoder.Decode
  participant p3 as json.NewDecoder
  participant p4 as http.Error
  p0->>p1: Create
  p1->>p2: Decode
  p1->>p3: NewDecoder
  p1->>p4: Error
```
