# ビルドとデプロイ

CI の定義から取り出したワークフローごとに、動くきっかけ、ジョブ、ジョブの依存を示す。

ビルドの手順の節に、Makefile のターゲット、Dockerfile のステージ、GoReleaser の設定を示す。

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

### ジョブが作るものと出す先

#### `release`

- [ステップ 1](../../.github/workflows/ci.yml#L24)：`Makefile` のターゲット [`dist`](../../Makefile#L3)

- [ステップ 1](../../.github/workflows/ci.yml#L24)：`Makefile` のターゲット [`upload`](../../Makefile#L6)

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

### ジョブが作るものと出す先

#### `goreleaser`

- [ステップ 1](../../.github/workflows/release.yml#L9)：GoReleaser の設定 [`.goreleaser.yaml`](../../.goreleaser.yaml#L1)

## ビルドの手順

### Makefile：Makefile

| ターゲット | 前提 | レシピ | 呼ぶジョブ |
| --- | --- | --- | --- |
| [`dist`](../../Makefile#L3) |  | `go build -o dist/app .` | `release` |
| [`upload`](../../Makefile#L6) | `dist` | `gsutil cp dist/app gs://example-bucket/` | `release` |

```mermaid
flowchart LR
  n0["dist"]
  n1["upload"]
  n0 --> n1
```

### GoReleaser：.goreleaser.yaml

定義：[.goreleaser.yaml](../../.goreleaser.yaml)

- 呼ぶジョブ：`goreleaser`

- 対象の OS：`darwin`、`linux`

- 対象のアーキテクチャ：`amd64`

- 成果物の形式：`tar.gz`
