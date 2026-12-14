# アーキテクチャ設計

パッケージの import の関係から、リポジトリの構成と依存の向きを示す。

## パッケージ間の依存

```mermaid
flowchart LR
  n0["cmd/seed"]
  n1["seed"]
  n2["store"]
  n0 --> n1
  n0 --> n2
  n1 --> n2
```

## import の一覧

| パッケージ | import するリポジトリ内のパッケージ |
| --- | --- |
| [example.com/orders/cmd/seed](../modules/example.com/orders/pkg/cmd/seed/index.md) | [example.com/orders/seed](../modules/example.com/orders/pkg/seed/index.md)、[example.com/orders/store](../modules/example.com/orders/pkg/store/index.md) |
| [example.com/orders/seed](../modules/example.com/orders/pkg/seed/index.md) | [example.com/orders/store](../modules/example.com/orders/pkg/store/index.md) |
| [example.com/orders/store](../modules/example.com/orders/pkg/store/index.md) |  |
