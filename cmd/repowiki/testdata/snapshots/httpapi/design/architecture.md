# Architecture

This page shows what sends requests to the repository and what the repository calls, and then how the repository is structured and which way its dependencies point, based on the imports between packages.

## Outside the repository

This section shows what sends requests to the repository and what the repository calls, based on the entry points (HTTP endpoints, gRPC services, and CLI commands) and the places that use functions and methods of external packages. What the repository calls is decided by the kind of the called package. The host it connects to, or which database it uses, is not read.

```mermaid
flowchart LR
  n0["HTTP clients"]
  n1["httpapi"]
  n0 --> n1
```

| Party | Direction | Entry points or called declarations | Packages |
| --- | --- | --- | --- |
| HTTP clients | Incoming | `ANY /`, `GET /healthz`, `ANY /legacy/*`, `ANY /legacy/orders`, `GET /orders`, `POST /orders` ([API specification](api.md)) | [example.com/httpapi](../modules/example.com/httpapi/pkg/index.md), [example.com/httpapi/legacy](../modules/example.com/httpapi/pkg/legacy/index.md) |

What the repository calls is drawn only from calls to packages whose kind repowiki knows (databases, caches, queues, HTTP, gRPC, mail, external commands, and the AWS and Google Cloud SDKs). The repository may also call something that is not in the diagram.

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
