# Use cases

The flow of each entry point (HTTP endpoints, CLI commands, gRPC methods, and main functions that lead to none of these), traced through the static call graph. A dotted arrow is a call through an interface or a function value. It is a candidate, and may not be what actually runs.

## main (cmd/seed)

```mermaid
sequenceDiagram
  participant p0 as main (cmd/seed)
  participant p1 as cmd/seed
  participant p2 as seed
  participant p3 as store
  p0->>p1: main
  p1->>p2: Run
  p2->>p3: AddCustomer
  p2->>p3: AddOrder
```
