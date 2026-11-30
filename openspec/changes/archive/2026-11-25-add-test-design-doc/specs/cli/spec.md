# Spec Delta

## ADDED Requirements

### Requirement: --with-coverage

`generate` は `--with-coverage` を受け付け、指定された場合に限り解析対象のテストを実行しなければならない（SHALL）。
テストの実行が失敗した場合は、カバレッジを載せずに警告を出し、生成を続けなければならない（SHALL）。

#### Scenario: テストが失敗する

- **WHEN** `--with-coverage` を指定し、解析対象のテストの一つが失敗する
- **THEN** 警告が出て、カバレッジの数値は載らず、ほかのページは生成される
