# Tasks

## 1. テストの解析

- [x] 1.1 `internal/graph/graph.go` と `internal/graph/data.go` を更新し、ノードの種類 `test-func`、辺の種類 `tests`、ファイルのビルドタグと代替実装の属性を足す。完了の判定：`go build ./...` が通る
- [x] 1.2 `internal/analyze/golang/tests/tests.go` を新設し、テスト関数のノードと本体の関数への `tests` の辺、`t.Parallel` と `testdata` の参照の属性を入れる。完了の判定：1.3 のテストが通る
- [x] 1.3 `internal/analyze/golang/tests/tests_test.go` を新設し、`internal/analyze/golang/tests/testdata/` でテストする。完了の判定：`go test ./internal/analyze/golang/tests/...` が通る
  - `TestRun` が `Run` を呼ぶと、種類 `Test` の `TestRun` のノードと `Run` への辺がある
  - `Benchmark`、`Fuzz`、`Example` の関数がそれぞれの種類のノードになる
  - `t.Parallel` を呼ぶテスト関数が、その属性を持つ
  - `testdata/golden.txt` を開くテスト関数が、そのファイルの参照を属性に持つ
  - `//go:build integration` のファイルが、ビルドタグ `integration` の属性を持つ
- [x] 1.4 `internal/analyze/golang/tests/table.go` を新設し、テーブル駆動テストとケースの数を検出する。完了の判定：1.5 のテストが通る
- [x] 1.5 `internal/analyze/golang/tests/table_test.go` を新設する。完了の判定：`go test ./internal/analyze/golang/tests/...` が通る
  - 四つの要素を持つ構造体のスライスを `range` で回し `t.Run` を呼ぶと、ケースの数 4 になる
  - マップのリテラルでも、要素の数がケースの数になる
  - ヘルパー関数にケースを渡す書き方では、ケースの数が空になる
- [x] 1.6 `internal/analyze/golang/tests/fakes.go` を新設し、テストファイルの代替実装と生成されたモックを検出する。完了の判定：1.7 のテストが通る
- [x] 1.7 `internal/analyze/golang/tests/fakes_test.go` を新設する。完了の判定：`go test ./internal/analyze/golang/tests/...` が通る
  - `service_test.go` の `fakeStore` が代替実装の属性を持ち、`Store` への `implements` の辺がある
  - `mockgen` の生成コードの型が代替実装の属性を持つ
- [x] 1.8 `cmd/repowiki/check.go` の `analyzeRepo` を更新し、tests の解析を呼ぶ。完了の判定：`go test ./cmd/repowiki/...` が通る

## 2. テスト設計の節とページ

- [x] 2.1 `internal/testdesign/section.go` を新設し、パッケージのテスト設計の節の事実を組み立てる。完了の判定：2.2 のテストが通る
- [x] 2.2 `internal/testdesign/section_test.go` を新設する。完了の判定：`go test ./internal/testdesign/...` が通る
  - `_test.go` のないパッケージでは、節が出ない
  - テスト関数の種類ごとの数、ケースの数、代替実装、`testdata` の使い方が載る
- [x] 2.3 `internal/summarize/testdesign.go` を新設し、ケースのリテラルと条件分岐を並べた判断の呼び出しを作る。キャッシュキーは design.md のとおりにする。完了の判定：2.4 のテストが通る
- [x] 2.4 `internal/summarize/summarize_test.go` に、偽の LLM の実装のテストを足す。完了の判定：`go test ./internal/summarize/...` が通る
  - 空の文字列のケースと `len(s) == 0` の分岐で、判断の根拠が `TestParse` と `Parse` になる
  - 本体の関数を変えると、そのパッケージの判断だけが作り直される
- [x] 2.5 `internal/testdesign/page.go` を新設し、`design/testing.md`（テストの種類の分布、統合テストの分離、代替実装の使い方、文書の節からの方針）を組み立てる。完了の判定：2.6 のテストが通る
- [x] 2.6 `internal/testdesign/page_test.go` を新設する。完了の判定：`go test ./internal/testdesign/...` が通る
  - ビルドタグ `integration` で分けたテストファイルがあると、そのことが事実として載る
  - README、CONTRIBUTING、`docs/` に方針の記載がなければ、方針や開発手法の記述が現れない
  - 方針の記載があれば、その節を出典にして載る
- [x] 2.7 `internal/render/pages.go` と `internal/render/site.go` を更新し、パッケージのページの節と `design/testing.md` を足す。完了の判定：`go build ./...` が通る
- [x] 2.8 `cmd/repowiki/llm.go` を更新し、判断の呼び出しを足し、利用上限で止まったときの残りの数に含める。完了の判定：`go test ./cmd/repowiki/...` が通る

## 3. カバレッジ

- [x] 3.1 `cmd/repowiki/main.go` を更新し、`--with-coverage` のフラグと使い方の表示を足す。完了の判定：`go build ./...` が通る
- [x] 3.2 `internal/analyze/golang/tests/coverage.go` を新設し、`GOPROXY=off` と `GOFLAGS=-mod=readonly` で `go test -coverprofile` を実行して文単位のカバレッジを取り込む。完了の判定：3.3 のテストが通る
- [x] 3.3 `internal/analyze/golang/tests/coverage_test.go` と `cmd/repowiki/main_test.go` にテストを足す。完了の判定：`go test ./internal/analyze/golang/tests/... ./cmd/repowiki/...` が通る
  - `--with-coverage` を指定しないと、解析対象のテストが実行されず、カバレッジの数値がどのページにも現れない
  - 解析対象のテストの一つが失敗すると、警告が出てカバレッジの数値が載らず、ほかのページは生成される
  - 条件網羅や分岐網羅の数値は出ない

## 4. golden と README

- [x] 4.1 `go test ./internal/render/... -update` で golden を再生成する。完了の判定：`git diff internal/render/testdata/golden` の差分がテスト設計の節と `testing.md` の追加だけである
- [x] 4.2 `README.md` の構成の一覧に `internal/analyze/golang/tests` と `internal/testdesign` を、フラグの表に `--with-coverage` を、使い方に `design/testing.md` を足す。完了の判定：目視

## 5. 結合の確認

- [x] 5.1 このリポジトリ自身と、標準ライブラリの小さなパッケージで `generate` を実行する。完了の判定：終了コード 0 で、`design/testing.md` とパッケージのテスト設計の節が書き出される
- [x] 5.2 5.1 の境界値と異常系の判断を読む。完了の判定：目視で、ケースと分岐の事実に合っているかを確かめ、外れたものを design.md に記録する

## 6. テストの確認

- [x] 6.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 6.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 6.3 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0 で、`design/testing.md` が事実だけで書き出される
