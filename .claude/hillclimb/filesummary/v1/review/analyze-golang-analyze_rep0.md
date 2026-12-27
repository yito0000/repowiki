# analyze-golang-analyze（1 回目）

ソース：[internal/analyze/golang/analyze.go](../../../../../internal/analyze/golang/analyze.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 12 ブロック

## ブロック 9：重い矛盾

```text
addPackages merges the non-test, in-package test and external test variants into one unit per package path, skipping the generated test main packages and excluded directories. addPackage takes all files from the non-test variant and adds the `_test.go` files from the test variant. Files that the build configuration ignored still get file nodes.
```

判定の理由：外部テストの版も本体やパッケージ内テストと一つの単位にまとめるという主張が誤り。外部テストパッケージは PkgPath が本体と異なる（foo_test）ため、base が nil で xtest が真の別の単位になり、別のパッケージノードになる。外部テストを持つ普通のパッケージで常に成り立たない。

```go
type pkgUnit struct {
	path  string
	base  *packages.Package // テストを含まない版（外部テストパッケージでは nil）
	test  *packages.Package // テストを含む版
	xtest bool
}
```

## ブロック 1：正しい

```text
Package golang reads a Go repository with type information and converts it into a structural graph.
```

判定の理由：パッケージコメントと Analyze の処理のとおり、Go のリポジトリを型情報付きで読み、構造グラフに変換している。

## ブロック 2：正しい

```text
This file holds the analysis entry point, Analyze, with its Options and Result types. It drives module discovery, toolchain checks, package loading, and the construction of module, package, file and declaration nodes and their edges.
```

判定の理由：Analyze、Options、Result はこのファイルにあり、モジュールの探索、ツールチェーンの検査、読み込み、ノードと辺の作成を順に進めている。

## ブロック 3：正しい

```text
Options sets the repository root, an output directory to exclude from analysis, the target GOOS and GOARCH, a warning sink and the call graph level. GOOS and GOARCH default to linux and amd64, and the user's environment variables are not consulted for them. An empty call graph level means VTA.
```

判定の理由：Options の各フィールドと、linux/amd64 および VTA の既定値はコードと一致する。GOOS と GOARCH は opts だけから決まる。

## ブロック 4：正しい

```text
Before loading any code, Analyze fails if no go.mod is found, checks each module's go line, obtains the toolchain version from `go env GOVERSION`, and validates GOROOT and each module's toolchain requirement. All modules are then added as nodes.
```

判定の理由：go.mod の有無、go 行、GOVERSION の取得、GOROOT、toolchain の検査の後に、全モジュールを addModule で追加しており、読み込みはその後である。

## ブロック 5：正しい

```text
For each module, Analyze loads packages, adds their nodes and call edges, and lists dependencies. A failure to list dependencies only produces a warning. The reported call graph level becomes CHA if CHA was used for any module.
```

判定の理由：モジュールごとに load、addPackages、addCalls、listDeps を行い、listDeps の失敗は warn だけで続行する。どれかのモジュールで CHA が使われると used は CHA になる。

## ブロック 6：正しい

```text
Entry point detection runs only after the packages of every module are in the graph, so that a package in another module is not mistaken for an external one. Test structure is extracted after the production declaration and file nodes exist.
```

判定の理由：entry.Extract は全モジュールのループの後に実行され、tests.Extract はさらにその後に実行される。理由もコメントと一致する。

## ブロック 7：正しい

```text
load reads `./...` including test variants. It ignores errors that only mean a build configuration left a package without files, and sorts and deduplicates the rest. Errors that indicate missing dependencies are wrapped in ErrMissingDependencies.
```

判定の理由：Tests: true で ./... を読み、ignorableError に当たるものを除いて整列と重複除去を行い、依存の不足は ErrMissingDependencies で包んでいる。

## ブロック 8：正しい

```text
checkLoaded reports an error when a module has Go files but no package with files was loaded. go/packages can return nothing without an error when the toolchain cannot start the compiler, which would otherwise produce nearly empty pages.
```

判定の理由：ファイルを持つパッケージが一つもなく、hasGoFiles が真のときにエラーを返す。背景の説明もコメントと一致する。

## ブロック 10：正しい

```text
addDecls creates nodes for functions, methods, types and interfaces, each contained by its file. Multiple init functions are numbered, and functions named with the blank identifier are skipped. Variables and constants get no nodes here.
```

判定の理由：関数、メソッド、型、インターフェースのノードとファイルからの contains の辺を作り、init には番号を付け、名前が _ の関数は飛ばす。var と const は blankImplements に渡すだけでノードを作らない。

## ブロック 11：正しい

```text
blankImplements turns a declaration of the form `var _ I = (*T)(nil)` into an explicit implements edge from T to I. The blank identifier declaration itself does not become a node.
```

判定の理由：ブランク識別子の宣言から、Explicit: true の implements の辺を T から I へ張り、宣言自体のノードは作らない。

## ブロック 12：正しい

```text
collectRefs records which package-level functions, types and methods from other packages each non-test file uses. addImportEdges later turns these into references edges only when the target node exists. It also adds imports edges only between analyzed packages, so external packages get neither nodes nor edges.
```

判定の理由：collectRefs はテスト以外のファイルだけに呼ばれ、他パッケージの関数、型、メソッドを集める。addImportEdges は対象のノードがあるときだけ references と imports の辺を張る。

