# Architecture

This page shows what sends requests to the repository and what the repository calls, and then how the repository is structured and which way its dependencies point, based on the imports between packages.

## Outside the repository

This section shows what sends requests to the repository and what the repository calls, based on the entry points (HTTP endpoints, gRPC services, and CLI commands) and the places that use functions and methods of external packages. What the repository calls is decided by the kind of the called package. The host it connects to, or which database it uses, is not read.

```mermaid
flowchart LR
  n0["Database"]
  n1["People running commands"]
  n2["orders"]
  n1 --> n2
  n2 --> n0
```

| Party | Direction | Entry points or called declarations | Packages |
| --- | --- | --- | --- |
| People running commands | Incoming | `seed.main` | [example.com/orders/cmd/seed](../modules/example.com/orders/pkg/cmd/seed/index.md) |
| Database | Outgoing | [`sql.DB.ExecContext`](https://pkg.go.dev/database/sql#DB.ExecContext), [`sql.Open`](https://pkg.go.dev/database/sql#Open), [`sql.Result.LastInsertId`](https://pkg.go.dev/database/sql#Result.LastInsertId) | [example.com/orders/cmd/seed](../modules/example.com/orders/pkg/cmd/seed/index.md), [example.com/orders/store](../modules/example.com/orders/pkg/store/index.md) |

What the repository calls is drawn only from calls to packages whose kind repowiki knows (databases, caches, queues, HTTP, gRPC, mail, external commands, and the AWS and Google Cloud SDKs). The repository may also call something that is not in the diagram.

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
