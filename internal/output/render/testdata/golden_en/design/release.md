# Branching and releases

This page covers how branches are used, how releases are made, and how versions are numbered. It keeps facts read from the CI definitions, git tags, and release configuration apart from what the documents in the repository say. The name of a branching strategy and manual steps appear only if the documents mention them.

## Branching

| Workflow | Event | Branches | Deploying jobs |
| --- | --- | --- | --- |
| [CI](../../.github/workflows/ci.yml) | `push` | `main` | `release` (`production`) |

## Release process

| Workflow | Trigger | Release steps |
| --- | --- | --- |
| [Release](../../.github/workflows/release.yml) | tags `v*` on `push` | `goreleaser/goreleaser-action` in job `goreleaser` |

- The GoReleaser configuration [`.goreleaser.yaml`](../../.goreleaser.yaml) builds the release artifacts (see [Build and deploy](build-deploy.md) for details)

## Versioning

The clone has no tags, so the tag format could not be determined. A shallow clone (the default of `actions/checkout`) does not fetch tags. Fetch them with `fetch-depth: 0` and generate again to show the tag format.

- The path of module `example.com/mod` has no major version suffix (such as `/v2`)

- The path of module `example.com/mod/tools` has no major version suffix (such as `/v2`)
