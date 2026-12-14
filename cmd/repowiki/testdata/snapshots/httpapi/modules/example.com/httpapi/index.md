# example.com/httpapi

モジュールの定義：[go.mod](../../../../go.mod#L1)（`go 1.22`）

## 外部のモジュールへの依存

| モジュール | バージョン | 間接 | 置き換え先 |
| --- | --- | --- | --- |
| `github.com/gorilla/mux` | `v1.8.0` |  | `../../stubs/mux` |

## パッケージ

| パッケージ | 概要 |
| --- | --- |
| [example.com/httpapi](pkg/index.md) | Command httpapi serves the order API. |
| [example.com/httpapi/api](pkg/api/index.md) | Package api implements the handlers of the order API. |
| [example.com/httpapi/gen](pkg/gen/index.md) | Package gen holds the mocks of the API. |
| [example.com/httpapi/legacy](pkg/legacy/index.md) | Package legacy serves the old API under /legacy/. |
