# Proposal

## Why

テスト設計の文書は、テストファイルの中身ではなく、何をどこまで確かめているかを示すものである（[設計書ごとの抽出](../../../docs/design/design-docs.md)の「テスト設計」）。
テストの構造は事実として取り出せるが、境界値を狙っているか、異常系を確かめているかは LLM の判断になる。
開発手法やテスト方針はコードの最終形に現れないので、文書の記載がある場合だけ書く。
roadmap の七番めの項目のうち最後のもので、文書の節のノード（`add-build-and-release-docs`）を使う。

## What Changes

- `internal/analyze/golang/tests` を新設し、テスト関数（`Test`、`Benchmark`、`Fuzz`、`Example`）のノードと、テスト関数が本体の関数を呼ぶ辺を入れる
- テーブル駆動テストの有無とケースの数、`t.Parallel`、`testdata` 配下のファイル、ビルドタグによる統合テストの分離、テスト用の代替実装（テストファイルで定義された実装と、生成されたモック）を事実として取り出す
- パッケージのページにテスト設計の節を足し、`design/testing.md` にリポジトリ全体の方針を書く
- テーブルのケースとテスト対象の関数の条件分岐を並べて LLM に渡し、境界値、異常系、どのケースからも通らないように見える分岐を判断させる
- テスト方針と開発手法は、README、CONTRIBUTING、`docs/` 配下の文書に書かれている場合だけ書く
- `--with-coverage` を指定したときだけ `go test -coverprofile` を実行し、文単位のカバレッジを取り込む

## Capabilities

### New Capabilities

- `test-analysis`: テストの構造を解析し、構造グラフに入れる
- `test-design-doc`: パッケージのテスト設計の節と、設計書「テスト設計」のページの中身を扱う

### Modified Capabilities

- `cli`: `--with-coverage` を足す（`add-code-structure-pages` で導入）

## Impact

- 新規パッケージ：`internal/analyze/golang/tests`、`internal/testdesign`
- 実行環境：`--with-coverage` のときだけ、解析対象のテストを手元で実行する
- 前提：縦切りの五つの change、`add-build-and-release-docs`（文書の節）
