# Product overview

This page gives the purpose and entry points of the repository and links to the generated documents.

## Purpose

The repository runs a core. Evidence: [`example.com/mod`](../go.mod#L1)

## Entry points

Use the `core` package as a library. Evidence: [`example.com/mod/core`](../core)

## Contents

### Design documents

- [Architecture](design/architecture.md)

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
