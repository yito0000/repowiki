# アーキテクチャ設計

パッケージの import の関係から、リポジトリの構成と依存の向きを示す。

## コンポーネント間の依存

```mermaid
flowchart LR
  n0["CLI"]
  n1["ドメイン"]
  n2["保存"]
  n3["未分類"]
  n0 --> n1
  n1 --> n2
```

## パッケージ間の依存

```mermaid
flowchart LR
  n0["m/cmd/app"]
  n1["m/internal/core"]
  n2["m/internal/new"]
  n3["m/internal/store"]
  n0 --> n1
  n1 --> n3
```

## コンポーネント

### CLI

パッケージ：[m/cmd/app](modules/m/cmd/app/index.md)

### ドメイン

パッケージ：[m/internal/core](modules/m/internal/core/index.md)

### 保存

パッケージ：[m/internal/store](modules/m/internal/store/index.md)

Stores data.

### 未分類

パッケージ：[m/internal/new](modules/m/internal/new/index.md)

## import の一覧

| パッケージ | import するリポジトリ内のパッケージ |
| --- | --- |
| [m/cmd/app](modules/m/cmd/app/index.md) | [m/internal/core](modules/m/internal/core/index.md) |
| [m/internal/core](modules/m/internal/core/index.md) | [m/internal/store](modules/m/internal/store/index.md) |
| [m/internal/new](modules/m/internal/new/index.md) |  |
| [m/internal/store](modules/m/internal/store/index.md) |  |
