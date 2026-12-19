# プロダクト概要

このリポジトリの目的と入口、生成した文書への目次を示す。

## 目次

### 設計書

全体が分かる文書から細部の文書へ、読む順に並べている。

- [アーキテクチャ設計](design/architecture.md)

- [ビルドとデプロイ](design/build-deploy.md)

- [構成管理とリリース](design/release.md)

- [テスト設計](design/testing.md)

## モジュール間の依存

各モジュールの `go.mod` の `require` と、リポジトリ内を指す `replace` から描いた。矢印は依存する側から依存される側へ向く。

```mermaid
flowchart LR
  n0["."]
  n1["tools"]
  n0 --> n1
```

## 詳細

モジュールとパッケージのページは、コードを関数や型の単位で説明する。全体を知るために読む必要はない。コードを読むときや変えるときに使う。

| モジュール | ディレクトリ |
| --- | --- |
| [example.com/mod](modules/example.com/mod/index.md) | `.` |
| [example.com/mod/tools](modules/example.com/mod/tools/index.md) | `tools` |
