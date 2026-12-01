# go-analysis Specification

## Purpose

Go のリポジトリを型情報付きで読み、構造グラフに変換する。
同じ入力から同じグラフを作り直せるように、解析の入力の範囲と、Go のツールチェーンに渡す環境を固定する。

## Requirements

### Requirement: コードの構造をグラフに入れる

解析器は、対象のリポジトリのモジュール、パッケージ、ファイル、型、関数、メソッド、インターフェースをノードとして構造グラフに入れなければならない（SHALL）。
モジュールからパッケージ、パッケージからファイル、ファイルから宣言への `contains` の辺と、パッケージ間の `imports` の辺を入れなければならない（SHALL）。

#### Scenario: 単一モジュールのリポジトリ

- **WHEN** `go.mod` を一つ持ち、`cmd/app` が `internal/core` を import するリポジトリを解析する
- **THEN** グラフにはモジュール、二つのパッケージ、それぞれのファイルと宣言のノードがあり、`cmd/app` から `internal/core` への `imports` の辺がある

### Requirement: 解析の対象から外すもの

解析器は、`--out` の出力先と、直下に `.evidence.json` を持つディレクトリと、`.repowiki/` の配下を解析の対象から外さなければならない（SHALL）。

#### Scenario: 前回と違う出力先に古い出力が残っている

- **WHEN** 以前 `--out docs/wiki` で生成した出力が残ったまま、`--out wiki` を指定して解析する
- **THEN** `wiki/` と、`.evidence.json` を持つ `docs/wiki/` のどちらの Markdown も構造グラフに入らない

### Requirement: Go のツールチェーンに渡す環境の固定

解析器は `go list` を呼ぶ前に、`GOTOOLCHAIN=local`、`GOPROXY=off`、`CGO_ENABLED=0`、空の `GOFLAGS` を設定しなければならない（SHALL）。
`GOWORK` は、リポジトリのルートに `go.work` があればそれを指し、なければ `off` にしなければならない（SHALL）。

#### Scenario: 依存がモジュールキャッシュにない

- **WHEN** 依存モジュールがモジュールキャッシュにも `vendor/` にもない状態で解析する
- **THEN** 解析器はダウンロードを試みず、`go mod download` の実行を求めるエラーで終わる

#### Scenario: go.mod がより新しいツールチェーンを要求する

- **WHEN** 対象の `go.mod` の `toolchain` 行が手元の `go` より新しい版を指す
- **THEN** 解析器は別の版のツールチェーンを取得せず、必要な版を示すエラーで終わる

### Requirement: repowiki 自身の Go の版との比較

解析器は解析の前に、対象の各モジュールの `go.mod` の `go` 行と、repowiki のビルドに使われた Go の版を比べなければならない（SHALL）。
`go` 行のほうが新しければ、型検査を始めずに repowiki の更新を求めるエラーで終わらなければならない（SHALL）。

#### Scenario: 対象が新しい言語の版を使う

- **WHEN** repowiki が Go 1.27 でビルドされ、対象の `go.mod` に `go 1.28` と書かれている
- **THEN** 解析器は型検査の途中で失敗するのではなく、repowiki の更新を求めるエラーで終わる

### Requirement: ビルド構成の固定

解析器は、既定で `GOOS=linux`、`GOARCH=amd64` で解析しなければならない（SHALL）。
`--goos` と `--goarch`、または `.repowiki/config.yaml` の指定があれば、それに従わなければならない（SHALL）。
実行する人の OS や環境変数の `GOOS`、`GOARCH` で既定を変えてはならない（MUST NOT）。

#### Scenario: Windows の手元で実行する

- **WHEN** Windows の手元で、ビルド構成を指定せずに解析する
- **THEN** `linux` と `amd64` の構成で解析され、Linux の CI で解析した結果と同じグラフになる

### Requirement: ビルドから除外されたファイル

解析器は、ビルド構成やビルドタグ、cgo によって読まれなかったファイルを、宣言を持たないファイルのノードとしてグラフに入れ、除外の理由を属性に持たせなければならない（SHALL）。
`import "C"` を持つファイルは、cgo を理由に除外されたファイルとして扱わなければならない（SHALL）。

#### Scenario: OS ごとに分けたファイル

- **WHEN** `foo_linux.go` と `foo_windows.go` が同じ関数 `Open` を定義しているリポジトリを既定の構成で解析する
- **THEN** `Open` のノードは一つだけで、`foo_windows.go` はビルドタグを理由に除外されたファイルのノードとして入る

### Requirement: テストを含むパッケージの重複の除去

解析器は、テストを含まない版のパッケージから宣言のノードを作り、テストを含む版からは `_test.go` のファイルにある宣言だけを取り込まなければならない（SHALL）。
同じ ID のノードを二度登録してはならない（MUST NOT）。

#### Scenario: 内部テストを持つパッケージ

- **WHEN** `pkg` に `pkg.go` と `pkg_test.go`（同じパッケージ名）がある
- **THEN** `pkg.go` の宣言のノードは一度だけ登録され、`pkg_test.go` の宣言のノードも登録される

### Requirement: 対象とするモジュールの決め方

解析器は、リポジトリのルートに `go.work` があれば、そこに列挙されたモジュールのうちリポジトリ内にあるものを対象にしなければならない（SHALL）。
`go.work` がリポジトリの外のモジュールを指していれば、そのモジュールは対象にせず、警告を出さなければならない（SHALL）。
`go.work` がなければ、`vendor/` と `testdata/` の配下を除くリポジトリ内のすべての `go.mod` を対象にしなければならない（SHALL）。

#### Scenario: go.work がリポジトリの外を指す

- **WHEN** `go.work` に `use ./api` と `use ../shared` がある
- **THEN** `./api` のモジュールだけが解析され、`../shared` を対象から外したことが警告される

#### Scenario: go.work がない複数モジュール

- **WHEN** ルートと `tools/` に `go.mod` があり、`testdata/fixture/` にも `go.mod` がある
- **THEN** ルートと `tools/` の二つのモジュールが解析され、`testdata/fixture/` は対象にならない

### Requirement: GoReleaser の対象とビルド構成の食い違い

GoReleaser の設定のビルドの対象に、解析に使ったビルド構成（`GOOS` と `GOARCH` の組）が含まれていなければ、ビルド構成を変えるよう警告し、GoReleaser の対象の OS を候補として示さなければならない（SHALL）。

#### Scenario: Windows 専用のツール

- **WHEN** GoReleaser の設定の対象が `windows` だけのリポジトリを、既定の `linux` で解析する
- **THEN** ビルド構成を変えるよう警告が出て、候補として `windows` が示される

### Requirement: 型の参照の辺

リポジトリ内の型について、フィールドの型、埋め込んだ型、メソッドの引数と戻り値の型が別の名前付きの型であれば、参照する型から参照される型への辺を入れなければならない（SHALL）。
ポインタ、スライス、マップ、チャネルの要素の型も、参照として辿らなければならない（SHALL）。
辺は、フィールドか、埋め込みか、メソッドのシグネチャかを属性に持たなければならない（SHALL）。

#### Scenario: スライスのフィールド

- **WHEN** 型 `Order` が `Items []*Item` のフィールドを持つ
- **THEN** `Order` から `Item` への、フィールドの属性を持つ参照の辺がある

### Requirement: GOROOT と go コマンドの版の比較

環境変数 `GOROOT` が設定されている場合、解析器はパッケージの読み込みを始める前に、`GOROOT` のツールチェーンの版と `go` コマンドの版を比べなければならない（SHALL）。
版が違えば、`GOROOT` のパス、両方の版、直し方（`GOROOT` を外すか、`$GOROOT/bin` を PATH の先頭に置く）を示す一行のエラーで終わらなければならない（SHALL）。
`GOROOT` のツールチェーンの版を読み取れなければ、比べずに解析を続けなければならない（SHALL）。

#### Scenario: 版が食い違う

- **WHEN** PATH の `go` が go1.27.0 で、`GOROOT` が go1.26.10 のツールチェーンを指す状態で `generate` を実行する
- **THEN** 終了コード 1 で、`GOROOT` のパスと二つの版と直し方を含む一行のエラーが出る

#### Scenario: 版が一致する

- **WHEN** `GOROOT` が PATH の `go` と同じ版のツールチェーンを指す
- **THEN** 解析はこれまでと同じように進む

#### Scenario: 版を読み取れない

- **WHEN** `GOROOT` がソースからビルドした開発版のツールチェーンを指し、版のファイルがない
- **THEN** 版を比べずに解析が進む
