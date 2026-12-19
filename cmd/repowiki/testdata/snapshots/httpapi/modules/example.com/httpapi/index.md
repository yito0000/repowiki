# example.com/httpapi

Module definition: [go.mod](../../../../go.mod#L1) (`go 1.22`)

## Dependencies on external modules

| Module | Version | Indirect | Replaced by |
| --- | --- | --- | --- |
| `github.com/gorilla/mux` | `v1.8.0` |  | `../../stubs/mux` |

## Packages

| Package | Overview |
| --- | --- |
| [example.com/httpapi](pkg/index.md) | Command httpapi serves the order API. |
| [example.com/httpapi/api](pkg/api/index.md) | Package api implements the handlers of the order API. |
| [example.com/httpapi/gen](pkg/gen/index.md) | Package gen holds the mocks of the API. |
| [example.com/httpapi/legacy](pkg/legacy/index.md) | Package legacy serves the old API under /legacy/. |
