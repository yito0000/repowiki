# test-analysis Specification

## Purpose
テストの構造を型情報と構文木から取り出し、構造グラフに入れる。
テストを実行せずに、テストが何を対象にどう組まれているかを事実として用意する。

## Requirements

### Requirement: テスト関数のノード

`_test.go` の `Test`、`Benchmark`、`Fuzz`、`Example` で始まる関数をテスト関数のノードにし、種類を属性に持たせなければならない（SHALL）。
テスト関数から、直接呼んでいるリポジトリ内の本体側の関数への辺を入れなければならない（SHALL）。

#### Scenario: Run を呼ぶテスト

- **WHEN** `TestRun` が本体の関数 `Run` を呼ぶ
- **THEN** 種類 `Test` の `TestRun` のノードがあり、`Run` への辺がある

### Requirement: テーブル駆動テスト

テスト関数の中で、構造体のスライスかマップのリテラルを `range` で回して `t.Run` を呼んでいれば、テーブル駆動テストとして、ケースの数と各ケースのリテラルを属性に持たせなければならない（SHALL）。

#### Scenario: 四つのケース

- **WHEN** `TestParse` が四つの要素を持つ構造体のスライスを `range` で回し、各要素で `t.Run` を呼ぶ
- **THEN** `TestParse` のノードは、テーブル駆動の属性とケースの数 4 を持つ

### Requirement: テストの構造の事実

`t.Parallel` の呼び出しの有無、参照している `testdata` 配下のファイル（ゴールデンファイルを含む）、ビルドタグによって分けられたテストファイルを、テスト関数かファイルのノードの属性に持たせなければならない（SHALL）。

#### Scenario: 統合テストの分離

- **WHEN** `store_integration_test.go` の先頭に `//go:build integration` がある
- **THEN** そのファイルのノードは、ビルドタグ `integration` によって分けられたテストファイルの属性を持つ

### Requirement: テスト用の代替実装

テストファイルで定義され本体側のインターフェースを実装する型と、生成されたモック（`mockgen` などの生成コード）を、テスト用の代替実装の属性を持つノードにし、実装するインターフェースへの辺を入れなければならない（SHALL）。

#### Scenario: テストファイルの偽の実装

- **WHEN** `service_test.go` に、本体の `Store` インターフェースを実装する型 `fakeStore` がある
- **THEN** `fakeStore` のノードは代替実装の属性を持ち、`Store` への `implements` の辺がある
