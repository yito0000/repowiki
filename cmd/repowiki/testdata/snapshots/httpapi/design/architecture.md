# Architecture

This page shows how the repository is structured and which way its dependencies point, based on the imports between packages.

## Dependencies between packages

```mermaid
flowchart LR
  n0["."]
  n1["api"]
  n2["gen"]
  n3["legacy"]
  n0 --> n1
  n0 --> n3
```

## Imports

| Package | Imported packages in this repository |
| --- | --- |
| [example.com/httpapi](../modules/example.com/httpapi/pkg/index.md) | [example.com/httpapi/api](../modules/example.com/httpapi/pkg/api/index.md), [example.com/httpapi/legacy](../modules/example.com/httpapi/pkg/legacy/index.md) |
| [example.com/httpapi/api](../modules/example.com/httpapi/pkg/api/index.md) |  |
| [example.com/httpapi/gen](../modules/example.com/httpapi/pkg/gen/index.md) |  |
| [example.com/httpapi/legacy](../modules/example.com/httpapi/pkg/legacy/index.md) |  |
