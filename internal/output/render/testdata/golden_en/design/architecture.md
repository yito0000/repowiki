# Architecture

This page shows how the repository is structured and which way its dependencies point, based on the imports between packages.

## Dependencies between packages

```mermaid
flowchart LR
  n0["."]
  n1["core"]
  n2["tools"]
  n1 --> n2
```

## Imports

| Package | Imported packages in this repository |
| --- | --- |
| [example.com/mod](../modules/example.com/mod/pkg/index.md) |  |
| [example.com/mod/core](../modules/example.com/mod/pkg/core/index.md) | [example.com/mod/tools](../modules/example.com/mod/tools/pkg/index.md) |
| [example.com/mod/tools](../modules/example.com/mod/tools/pkg/index.md) |  |
