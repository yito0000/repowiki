# Spec Delta

## ADDED Requirements

### Requirement: GoReleaser の対象とビルド構成の食い違い

GoReleaser の設定のビルドの対象に、解析に使ったビルド構成（`GOOS` と `GOARCH` の組）が含まれていなければ、ビルド構成を変えるよう警告し、GoReleaser の対象の OS を候補として示さなければならない（SHALL）。

#### Scenario: Windows 専用のツール

- **WHEN** GoReleaser の設定の対象が `windows` だけのリポジトリを、既定の `linux` で解析する
- **THEN** ビルド構成を変えるよう警告が出て、候補として `windows` が示される
