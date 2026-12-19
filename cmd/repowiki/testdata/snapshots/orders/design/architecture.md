# Architecture

This page shows how the repository is structured and which way its dependencies point, based on the imports between packages.

## Dependencies between packages

```mermaid
flowchart LR
  n0["cmd/seed"]
  n1["seed"]
  n2["store"]
  n0 --> n1
  n0 --> n2
  n1 --> n2
```

## Imports

| Package | Imported packages in this repository |
| --- | --- |
| [example.com/orders/cmd/seed](../modules/example.com/orders/pkg/cmd/seed/index.md) | [example.com/orders/seed](../modules/example.com/orders/pkg/seed/index.md), [example.com/orders/store](../modules/example.com/orders/pkg/store/index.md) |
| [example.com/orders/seed](../modules/example.com/orders/pkg/seed/index.md) | [example.com/orders/store](../modules/example.com/orders/pkg/store/index.md) |
| [example.com/orders/store](../modules/example.com/orders/pkg/store/index.md) |  |
