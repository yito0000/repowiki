# Proposal

## Why

テスト設計の文書は、テストファイルの中身ではなく、何をどこまで確かめているかを示すものである
（[設計書ごとの抽出](../../../docs/design/design-docs.md)の「テスト設計」）。
テストの構造は事実として取り出せるが、境界値を狙っているか、異常系を確かめているかは LLM の判断になる。
開発手法やテスト方針はコードの最終形に現れないので、文書の記載がある場合だけ書く。
roadmap の七番めの項目のうち最後のもので、文書の節のノード（`add-build-and-release-docs`）を使う。

## What Changes

- `internal/analyze/golang/tests` を新設し、テスト関数（`Test`、`Benchmark`、`Fuzz`、`Example`）のノードと、テスト関数が本体の関数を呼ぶ辺を入れる
- 次を事実として取り出す
  - テーブル駆動テストの有無とケースの数、`t.Parallel`、`testdata` 配下のファイル
  - ビルドタグによる統合テストの分離
  - テスト用の代替実装（テストファイルで定義された実装と、生成されたモック）
- パッケージのページにテスト設計の節を足し、`design/testing.md` にリポジトリ全体の方針を書く
- テーブルのケースとテスト対象の関数の条件分岐を並べて LLM に渡し、境界値、異常系、どのケースからも通らないように見える分岐を判断させる
- テスト方針と開発手法は、README、CONTRIBUTING、`docs/` 配下の文書に書かれている場合だけ書く
- `--with-coverage` を指定したときだけ `go test -coverprofile` を実行し、文単位のカバレッジを取り込む

## Non-goals

- 条件網羅や分岐網羅の数値。文単位のカバレッジだけを扱う
- `--with-coverage` を指定しないときのテストの実行
- テストの不足を指摘して、足すべきテストを提案すること
- 開発手法（TDD など）をコードや git の履歴から推定すること
- `testify` の `suite` など、テストの枠組みごとの構造の読み取り。標準の `testing` の形だけを読む

## Capabilities

### New Capabilities

- `test-analysis`: テストの構造を解析し、構造グラフに入れる
- `test-design-doc`: パッケージのテスト設計の節と、設計書「テスト設計」のページの中身を扱う

### Modified Capabilities

- `cli`: `--with-coverage` を足す（`add-code-structure-pages` で導入）

## Impact

- 新設ファイル:
  - `internal/analyze/golang/tests/tests.go`（テスト関数のノードと本体への辺）、`internal/analyze/golang/tests/table.go`（テーブル駆動テストの検出）
  - `internal/analyze/golang/tests/fakes.go`（代替実装）、`internal/analyze/golang/tests/coverage.go`（`--with-coverage` の実行と取り込み）
  - 各 `_test.go` と `internal/analyze/golang/tests/testdata/`
  - `internal/testdesign/section.go`（パッケージのテスト設計の節）、`internal/testdesign/page.go`（`design/testing.md`）と各 `_test.go`
  - `internal/summarize/testdesign.go`（ケースと分岐の判断の呼び出し）
- 更新ファイル:
  - `internal/graph/graph.go`、`internal/graph/data.go`（ノードの種類 `test-func`、辺の種類 `tests`、ファイルのビルドタグと代替実装の属性）
  - `cmd/repowiki/check.go` の `analyzeRepo`（tests の解析を呼ぶ）、`cmd/repowiki/main.go`（`--with-coverage` のフラグと使い方の表示）
  - `cmd/repowiki/llm.go`（判断の呼び出し）、`internal/render/pages.go`（パッケージのページの節）、`internal/render/site.go`（`testing.md` を足す）
  - `README.md`（構成の一覧、`--with-coverage` のフラグの表、出力されるページ）
- golden の再生成:
  - `internal/render/testdata/golden/modules`（`testdata/repo` のテストを持つパッケージにテスト設計の節が増える）
  - `internal/render/testdata/golden/design`（`testing.md` の追加）
- 出力・設定の形の変更: wiki に `design/testing.md` が増え、パッケージのページにテスト設計の節が増える。`.repowiki/` の設定項目は増えない
- 後続 proposal への引き継ぎ:
  - テスト関数のノードは、`add-feature-reference` の例の節（`Example` 関数）と ID の形を揃える
  - カバレッジの取り込みは、CI で走らせる運用を案内するかを `docs/design/llm.md` の「CI での運用」で後に決める
- 前提：実装済みの縦切りの五つの change、`add-build-and-release-docs`（文書の節）
