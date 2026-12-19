# Product overview

This page gives the purpose and entry points of the repository and links to the generated documents.

## Contents

### Design documents

- [Architecture](design/architecture.md)

- [Build and deploy](design/build-deploy.md)

- [Branching and releases](design/release.md)

- [Test design](design/testing.md)

### Modules

| Module | Directory |
| --- | --- |
| [example.com/mod](modules/example.com/mod/index.md) | `.` |
| [example.com/mod/tools](modules/example.com/mod/tools/index.md) | `tools` |

## Dependencies between modules

Drawn from the `require` directives in each `go.mod` and the `replace` directives that point inside the repository. Each arrow points from a module to one it depends on.

```mermaid
flowchart LR
  n0["."]
  n1["tools"]
  n0 --> n1
```
