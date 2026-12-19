# example.com/httpapi/api

Module [example.com/httpapi](../../index.md), directory [api](../../../../../../api)

Package api implements the handlers of the order API.

## Public API

| Declaration | Kind | Overview |
| --- | --- | --- |
| [`func Health(w http.ResponseWriter, r *http.Request)`](../../../../../../api/api.go#L35) | Function | Health reports that the server is up. |
| [`func NewOrders() Orders`](../../../../../../api/api.go#L18) | Function | NewOrders returns the handlers backed by memory. |
| [`type Orders interface`](../../../../../../api/api.go#L10) | Interface | Orders handles the orders. |

## Imported packages

| Package | Origin |
| --- | --- |
| `encoding/json` | Standard library |
| `net/http` | Standard library |

## Files

| File | Lines | Declarations | Remarks |
| --- | --- | --- | --- |
| [api.go](../../../../../../api/api.go#L1) | 35 | 6 |  |
