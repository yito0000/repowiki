# Use cases

The flow of each entry point (HTTP endpoints, CLI commands, gRPC methods, and main functions that lead to none of these), traced through the static call graph. A dotted arrow is a call through an interface or a function value. It is a candidate, and may not be what actually runs.

## ANY /legacy/*

```mermaid
sequenceDiagram
  participant p0 as ANY /legacy/*
  participant p1 as legacy
  p0->>p1: Handler
```

## GET /healthz

```mermaid
sequenceDiagram
  participant p0 as GET /healthz
  participant p1 as api
  p0->>p1: Health
```

## GET /orders

```mermaid
sequenceDiagram
  participant p0 as GET /orders
  participant p1 as api
  p0->>p1: List
```

## POST /orders

```mermaid
sequenceDiagram
  participant p0 as POST /orders
  participant p1 as api
  p0->>p1: Create
```
