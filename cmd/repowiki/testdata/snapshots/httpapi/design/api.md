# API specification

This page lists the HTTP endpoints and gRPC services found in the code. Requests and responses come from the API definitions in the repository (OpenAPI and .proto) where they match the code. Otherwise they are the LLM's judgment from reading the handler.

## HTTP

| Method | Path | Registered by | Handler | Request and response | Remarks |
| --- | --- | --- | --- | --- | --- |
| ANY | `/` | [`main`](../../main.go#L20) | external [`mux.Router`](https://pkg.go.dev/github.com/gorilla/mux#Router) |  | The behavior of external handlers is not described |
| GET | `/healthz` | [`main`](../../main.go#L20) | [`Health`](../../api/api.go#L35) |  |  |
| ANY | `/legacy/*` | [`routes`](../../main.go#L13) | [`Handler`](../../legacy/legacy.go#L7) |  |  |
| ANY | `/legacy/orders` | [`Handler`](../../legacy/legacy.go#L7) |  |  |  |
| GET | `/orders` | [`routes`](../../main.go#L13) | [`orders.List`](../../api/api.go#L20) |  |  |
| POST | `/orders` | [`routes`](../../main.go#L13) | [`orders.Create`](../../api/api.go#L24) |  |  |
