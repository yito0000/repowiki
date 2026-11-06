# アーキテクチャ設計

パッケージの import の関係から、リポジトリの構成と依存の向きを示す。

## パッケージ間の依存

```mermaid
flowchart LR
  n0["example.com/mod"]
  n1["example.com/mod/core"]
  n2["example.com/mod/tools"]
  n1 --> n2
```

## import の一覧

| パッケージ | import するリポジトリ内のパッケージ |
| --- | --- |
| [example.com/mod](../modules/example.com/mod/pkg/index.md) |  |
| [example.com/mod/core](../modules/example.com/mod/pkg/core/index.md) | [example.com/mod/tools](../modules/example.com/mod/tools/pkg/index.md) |
| [example.com/mod/tools](../modules/example.com/mod/tools/pkg/index.md) |  |
