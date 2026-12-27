# analyze-golang-analyze（1 回目）

ソース：[internal/analyze/golang/analyze.go](../../../../../internal/analyze/golang/analyze.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 11 ブロック

## ブロック 9：細かい矛盾

```text
addDecls turns top-level functions, methods, init functions and type declarations into nodes with signature, synopsis and source, linked to their file by contains edges. Blank-named declarations are skipped, and interface types get the interface kind. Const and var specs are only inspected for interface checks.
```

判定の理由：「ブランク名の宣言は飛ばす」は関数と型では正しいが、レシーバーの判定が先に行われるため、`func (T) _()` のようなブランク名のメソッドでは飛ばされずノードになる。この誤りはまれなブランク名メソッドの場合にだけ生じる。

```go
			if recv := receiverName(d); recv != "" {
				data.Receiver = recv
				data.Exported = data.Exported && ast.IsExported(recv)
				n = graph.Node{ID: graph.MethodID(pkgPath, recv, name), Kind: graph.KindMethod, Name: recv + "." + name}
			} else if name == "init" {
				n = graph.Node{ID: graph.InitID(pkgPath, *initN), Kind: graph.KindFunction, Name: "init"}
				*initN++
			} else if name == "_" {
				continue
```

## ブロック 1：正しい

```text
This file is the entry point of the Go analyzer. Analyze takes Options (repo root, output directory to exclude, GOOS/GOARCH, warning sink, call graph mode) and returns a Result holding the structure graph, the Go version used, the build configuration and the call graph mode actually used.
```

判定の理由：Options と Result の各フィールド、および Analyze のシグネチャと一致する。

## ブロック 2：正しい

```text
Analyze runs in stages: discover modules and validate go lines, build a toolchain environment and check GOROOT and toolchain versions, add module nodes, then for each module load packages, add packages and call edges and list dependencies. After all modules are in the graph it extracts entry points and tests, then adds import and type-reference edges.
```

判定の理由：Analyze の処理順（モジュール検出、go 行の検査、環境の構築と GOROOT・ツールチェーンの検査、モジュールごとの読み込み、入口とテストの抽出、辺の追加）と一致する。

## ブロック 3：正しい

```text
Build configuration defaults to linux and amd64 and does not read the caller's environment variables. Entry detection is deliberately delayed until every module's packages are in the graph, so a package from another module is not mistaken for an external one.
```

判定の理由：GOOS/GOARCH は空なら linux/amd64 になり、環境変数からは取らない。入口の検出は全モジュールの処理後のループで行われる。

## ブロック 4：正しい

```text
The load function calls go/packages with tests enabled over all packages of a module. It collects package errors, skips those caused only by build constraints or missing non-test files, and reports the rest sorted and deduplicated. Missing-dependency errors are wrapped in ErrMissingDependencies. goEnvVersion obtains the toolchain version by running go env GOVERSION.
```

判定の理由：load は Tests: true で ./... を読み、無視できるエラーを除いて整列・重複除去し、依存不足は ErrMissingDependencies で包む。goEnvVersion の説明も正しい。

## ブロック 5：正しい

```text
checkLoaded turns the case where a module has Go files but no package loaded into an error. It guards against toolchains that cannot start the compiler, where go/packages silently returns nothing. hasGoFiles walks the module, skipping nested modules, testdata, vendor, dot and underscore directories and excluded directories.
```

判定の理由：checkLoaded の条件とコメントにある目的、hasGoFiles が飛ばすディレクトリの一覧がコードと一致する。

## ブロック 6：正しい

```text
The analyzer struct holds the graph state: root, exclusions, file set, seen files, per-package imports, file-to-declaration references and type-reference edge candidates. addModule creates a module node from go.mod data including go version, toolchain, requires and replaces.
```

判定の理由：analyzer のフィールドと、addModule が go.mod から取り込む項目はコードと一致する。

## ブロック 7：正しい

```text
addPackages groups loaded packages into pkgUnit values, pairing the non-test build with the test build and flagging external test packages. It skips go test's generated main packages and excluded directories. addPackage then creates the package node and takes all files from the base version but only _test.go files from the test version.
```

判定の理由：addPackages の組分けと除外、addPackage の collect によるファイルの選び方はコードと一致する。

## ブロック 8：正しい

```text
Files ignored by build tags, platform or cgo still become file nodes with data from excludedFileData. Non-test files also feed reference and type-reference collection.
```

判定の理由：IgnoredFiles の .go ファイルは excludedFileData でファイルノードになり、テスト以外のファイルだけが collectRefs と collectTypeRefs に渡される。

## ブロック 10：正しい

```text
blankImplements converts the idiom of assigning a typed nil to a blank variable of interface type into an explicit implements edge, without making a node for the blank declaration. namedOf and objectID resolve aliases and map type objects to graph declaration IDs, using a builtin package for universe objects.
```

判定の理由：blankImplements は Explicit: true の implements 辺を張り、ノードは作らない。namedOf の別名解決と objectID の builtin の扱いも正しい。

## ブロック 11：正しい

```text
collectRefs records which package-level functions, methods and types from other packages each file uses. addImportEdges later turns those into references edges, and package imports into imports edges, only when the target node exists in the graph. External packages get no nodes, so their imports remain only in file attributes.
```

判定の理由：collectRefs は渡されたファイルが使う他パッケージの関数・メソッド・型を記録し、addImportEdges は対象ノードがある場合だけ references と imports の辺を張る。

