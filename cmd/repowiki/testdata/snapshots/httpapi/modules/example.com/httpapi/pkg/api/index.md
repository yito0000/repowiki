# example.com/httpapi/api

モジュール [example.com/httpapi](../../index.md)、ディレクトリ [api](../../../../../../api)

Package api implements the handlers of the order API.

## 公開 API

| 宣言 | 種類 | 概要 |
| --- | --- | --- |
| [`func Health(w http.ResponseWriter, r *http.Request)`](../../../../../../api/api.go#L35) | 関数 | Health reports that the server is up. |
| [`func NewOrders() Orders`](../../../../../../api/api.go#L18) | 関数 | NewOrders returns the handlers backed by memory. |
| [`type Orders interface`](../../../../../../api/api.go#L10) | インターフェース | Orders handles the orders. |

## 依存先のパッケージ

| パッケージ | 種別 |
| --- | --- |
| `encoding/json` | 標準ライブラリ |
| `net/http` | 標準ライブラリ |

## ファイル

| ファイル | 行数 | 宣言 | 備考 |
| --- | --- | --- | --- |
| [api.go](../../../../../../api/api.go#L1) | 35 | 6 |  |
