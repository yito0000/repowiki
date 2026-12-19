# Use cases

The flow of each entry point (HTTP endpoints, CLI commands, gRPC methods, and main functions that lead to none of these), traced through the static call graph. A dotted arrow is a call through an interface or a function value. It is a candidate, and may not be what actually runs.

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
