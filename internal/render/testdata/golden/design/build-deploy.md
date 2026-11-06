# ビルドとデプロイ

CI の定義から取り出したワークフローごとに、動くきっかけ、ジョブ、ジョブの依存を示す。

## CI

定義：[.github/workflows/ci.yml](../../.github/workflows/ci.yml)

### トリガー

| イベント | 絞り込み |
| --- | --- |
| `pull_request` |  |
| `push` | ブランチ `main` |

### ジョブ

| ジョブ | 名前 | 実行環境 | デプロイ先 | 依存するジョブ |
| --- | --- | --- | --- | --- |
| [`lint`](../../.github/workflows/ci.yml#L7) |  | `ubuntu-latest` |  |  |
| [`release`](../../.github/workflows/ci.yml#L19) |  | `ubuntu-latest` | `production` | `lint`、`test` |
| [`test`](../../.github/workflows/ci.yml#L12) |  | `ubuntu-latest` |  |  |

### ジョブの依存

```mermaid
flowchart LR
  n0["lint"]
  n1["release"]
  n2["test"]
  n0 --> n1
  n2 --> n1
```

### ステップ

| ジョブ | # | ステップ | 内容 |
| --- | --- | --- | --- |
| `lint` | [1](../../.github/workflows/ci.yml#L10) |  | `actions/checkout@v4` |
| `lint` | [2](../../.github/workflows/ci.yml#L11) |  | `go vet ./...` |
| `release` | [1](../../.github/workflows/ci.yml#L24) |  | `make dist` ほか 1 行 |
| `test` | [1](../../.github/workflows/ci.yml#L15) |  | `actions/checkout@v4` |
| `test` | [2](../../.github/workflows/ci.yml#L16) | Set up Go | `actions/setup-go@v5` |
| `test` | [3](../../.github/workflows/ci.yml#L18) |  | `go test ./...` |

## Release

定義：[.github/workflows/release.yml](../../.github/workflows/release.yml)

### トリガー

| イベント | 絞り込み |
| --- | --- |
| `push` | タグ `v*` |

### ジョブ

| ジョブ | 名前 | 実行環境 | デプロイ先 | 依存するジョブ |
| --- | --- | --- | --- | --- |
| [`goreleaser`](../../.github/workflows/release.yml#L6) |  | `ubuntu-latest` |  |  |

### ジョブの依存

```mermaid
flowchart LR
  n0["goreleaser"]
```

### ステップ

| ジョブ | # | ステップ | 内容 |
| --- | --- | --- | --- |
| `goreleaser` | [1](../../.github/workflows/release.yml#L9) |  | `goreleaser/goreleaser-action@v6` |
