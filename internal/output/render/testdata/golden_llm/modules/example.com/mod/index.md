# example.com/mod

モジュールの定義：[go.mod](../../../../go.mod#L1)（`go 1.26.0`）

## 概要

The module has a core. 根拠：[`example.com/mod/core`](../../../../core)

## リポジトリ内のモジュールへの依存

| モジュール | バージョン | 置き換え先 |
| --- | --- | --- |
| [example.com/mod/tools](tools/index.md) | `v0.0.0` | `./tools` |

## 外部のモジュールへの依存

| モジュール | バージョン | 間接 | 置き換え先 |
| --- | --- | --- | --- |
| `golang.org/x/mod` | `v0.42.0` | indirect |  |

## パッケージ

| パッケージ | 概要 |
| --- | --- |
| [example.com/mod](pkg/index.md) | Package mod is the root package. |
| [example.com/mod/core](pkg/core/index.md) | Package core does the work. |
