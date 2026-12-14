# アーキテクチャ設計

パッケージの import の関係から、リポジトリの構成と依存の向きを示す。

## パッケージ間の依存

```mermaid
flowchart LR
  n0["."]
  n1["api"]
  n2["gen"]
  n3["legacy"]
  n0 --> n1
  n0 --> n3
```

## import の一覧

| パッケージ | import するリポジトリ内のパッケージ |
| --- | --- |
| [example.com/httpapi](../modules/example.com/httpapi/pkg/index.md) | [example.com/httpapi/api](../modules/example.com/httpapi/pkg/api/index.md)、[example.com/httpapi/legacy](../modules/example.com/httpapi/pkg/legacy/index.md) |
| [example.com/httpapi/api](../modules/example.com/httpapi/pkg/api/index.md) |  |
| [example.com/httpapi/gen](../modules/example.com/httpapi/pkg/gen/index.md) |  |
| [example.com/httpapi/legacy](../modules/example.com/httpapi/pkg/legacy/index.md) |  |
