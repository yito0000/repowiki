# プロダクト概要

このリポジトリの目的と入口、生成した文書への目次を示す。

## 目次

### 設計書

- [アーキテクチャ設計](design/architecture.md)

- [ビルドとデプロイ](design/build-deploy.md)

- [構成管理とリリース](design/release.md)

- [テスト設計](design/testing.md)

### モジュール

| モジュール | ディレクトリ |
| --- | --- |
| [example.com/mod](modules/example.com/mod/index.md) | `.` |
| [example.com/mod/tools](modules/example.com/mod/tools/index.md) | `tools` |

## モジュール間の依存

各モジュールの `go.mod` の `require` と、リポジトリ内を指す `replace` から描いた。矢印は依存する側から依存される側へ向く。

```mermaid
flowchart LR
  n0["."]
  n1["tools"]
  n0 --> n1
```
