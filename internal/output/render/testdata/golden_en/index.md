# Product overview

This page gives the purpose and entry points of the repository and links to the generated documents.

## Contents

### Design documents

Listed in reading order, from the documents that show the whole to those that show the details.

- [Architecture](design/architecture.md)

- [Build and deploy](design/build-deploy.md)

- [Branching and releases](design/release.md)

- [Test design](design/testing.md)

## Dependencies between modules

Drawn from the `require` directives in each `go.mod` and the `replace` directives that point inside the repository. Each arrow points from a module to one it depends on.

```mermaid
flowchart LR
  n0["."]
  n1["tools"]
  n0 --> n1
```

## Details

The module and package pages explain the code down to each function and type. You do not need them to understand the whole. Use them when you read or change the code.

| Module | Directory |
| --- | --- |
| [example.com/mod](modules/example.com/mod/index.md) | `.` |
| [example.com/mod/tools](modules/example.com/mod/tools/index.md) | `tools` |
