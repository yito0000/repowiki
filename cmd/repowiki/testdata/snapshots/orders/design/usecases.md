# Use cases

The flow of each entry point (HTTP endpoints, CLI commands, gRPC methods, and main functions that lead to none of these), traced through the static call graph. A dotted arrow is a call through an interface or a function value. It is a candidate, and may not be what actually runs.

## main (cmd/seed)

```mermaid
sequenceDiagram
  participant p0 as main (cmd/seed)
  participant p1 as seed.main
  participant p2 as context.Background
  participant p3 as sql.Open
  participant p4 as seed.Seeder.Run
  participant p5 as seed.Quiet.Helper
  participant p6 as seed.Quiet.Logf
  participant p7 as store.Store.AddCustomer
  participant p8 as sql.DB.ExecContext
  participant p9 as store.Store.AddOrder
  participant p10 as log.Fatal
  participant p11 as os.Getenv
  p0->>p1: main
  p1->>p2: Background
  p1->>p3: Open
  p1->>p4: Run
  p4-->>p5: Helper
  p4-->>p6: Logf
  p4->>p7: AddCustomer
  p7->>p8: ExecContext
  p4->>p9: AddOrder
  p9->>p8: ExecContext
  p1->>p10: Fatal
  p1->>p11: Getenv
```
