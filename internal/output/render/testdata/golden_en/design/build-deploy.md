# Build and deploy

For each workflow found in the CI definitions, this page shows its triggers, its jobs, and the dependencies between the jobs.

The "Build steps" section shows the Makefile targets, the Dockerfile stages, and the GoReleaser configuration.

## CI

Defined in [.github/workflows/ci.yml](../../.github/workflows/ci.yml)

### Triggers

| Event | Filters |
| --- | --- |
| `pull_request` |  |
| `push` | branches `main` |

### Jobs

| Job | Name | Runs on | Deploys to | Depends on |
| --- | --- | --- | --- | --- |
| [`lint`](../../.github/workflows/ci.yml#L7) |  | `ubuntu-latest` |  |  |
| [`release`](../../.github/workflows/ci.yml#L19) |  | `ubuntu-latest` | `production` | `lint`, `test` |
| [`test`](../../.github/workflows/ci.yml#L12) |  | `ubuntu-latest` |  |  |

### Job dependencies

```mermaid
flowchart LR
  n0["lint"]
  n1["release"]
  n2["test"]
  n0 --> n1
  n2 --> n1
```

### Steps

| Job | # | Step | Action or command |
| --- | --- | --- | --- |
| `lint` | [1](../../.github/workflows/ci.yml#L10) |  | `actions/checkout@v4` |
| `lint` | [2](../../.github/workflows/ci.yml#L11) |  | `go vet ./...` |
| `release` | [1](../../.github/workflows/ci.yml#L24) |  | `make dist` (lines omitted: 1) |
| `test` | [1](../../.github/workflows/ci.yml#L15) |  | `actions/checkout@v4` |
| `test` | [2](../../.github/workflows/ci.yml#L16) | Set up Go | `actions/setup-go@v5` |
| `test` | [3](../../.github/workflows/ci.yml#L18) |  | `go test ./...` |

### What the jobs produce and where it goes

#### `release`

- [Step 1](../../.github/workflows/ci.yml#L24): target [`dist`](../../Makefile#L3) in `Makefile`

- [Step 1](../../.github/workflows/ci.yml#L24): target [`upload`](../../Makefile#L6) in `Makefile`

## Release

Defined in [.github/workflows/release.yml](../../.github/workflows/release.yml)

### Triggers

| Event | Filters |
| --- | --- |
| `push` | tags `v*` |

### Jobs

| Job | Name | Runs on | Deploys to | Depends on |
| --- | --- | --- | --- | --- |
| [`goreleaser`](../../.github/workflows/release.yml#L6) |  | `ubuntu-latest` |  |  |

### Job dependencies

```mermaid
flowchart LR
  n0["goreleaser"]
```

### Steps

| Job | # | Step | Action or command |
| --- | --- | --- | --- |
| `goreleaser` | [1](../../.github/workflows/release.yml#L9) |  | `goreleaser/goreleaser-action@v6` |

### What the jobs produce and where it goes

#### `goreleaser`

- [Step 1](../../.github/workflows/release.yml#L9): GoReleaser configuration [`.goreleaser.yaml`](../../.goreleaser.yaml#L1)

## Build steps

### Makefile: Makefile

| Target | Prerequisites | Recipe | Called by jobs |
| --- | --- | --- | --- |
| [`dist`](../../Makefile#L3) |  | `go build -o dist/app .` | `release` |
| [`upload`](../../Makefile#L6) | `dist` | `gsutil cp dist/app gs://example-bucket/` | `release` |

```mermaid
flowchart LR
  n0["dist"]
  n1["upload"]
  n0 --> n1
```

### GoReleaser: .goreleaser.yaml

Defined in [.goreleaser.yaml](../../.goreleaser.yaml)

- Called by jobs: `goreleaser`

- Target operating systems: `darwin`, `linux`

- Target architectures: `amd64`

- Artifact formats: `tar.gz`
