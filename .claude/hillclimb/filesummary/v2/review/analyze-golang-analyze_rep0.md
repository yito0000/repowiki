# analyze-golang-analyze（1 回目）

ソース：[internal/analyze/golang/analyze.go](../../../../../internal/analyze/golang/analyze.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 2・確かめられない 0・全 15 ブロック

## ブロック 8：細かい矛盾

```text
checkLoaded turns a silent failure into an error. If a module has Go files but go/packages returns no compiled files, the analysis stops instead of writing an almost empty result; this can happen when the toolchain cannot start the compiler, as with Windows Smart App Control.
```

判定の理由：「コンパイル対象のファイルが返らなければ止まる」とあるが、実際は GoFiles と CompiledGoFiles の両方が全パッケージで空のときだけエラーになる。GoFiles だけがあり CompiledGoFiles が空という通常は起きにくい状態では、エラーにならず nil を返す。

```go
		if len(p.GoFiles) > 0 || len(p.CompiledGoFiles) > 0 {
			return nil
		}
```

## ブロック 11：細かい矛盾

```text
addDecls turns top-level functions, methods, init functions (numbered in order), types, and interfaces into graph nodes with signatures, doc synopses, and source text. Blank identifiers are skipped, and var or const specs go to blankImplements.
```

判定の理由：「ブランク識別子は飛ばす」とあるが、レシーバの判定が先にあるため、`func (T) _() {}` のような名前が _ のメソッドは飛ばされずノードになる。まれなブランク名のメソッドの場合にだけ外れる。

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
This file holds the entry point of the golang analyzer. Analyze reads a Go repository with type information and turns it into a structural graph (repowiki's graph.Graph), which the package doc comment describes as its purpose.
```

判定の理由：Analyze が入口で、パッケージコメントも型情報付きで読み構造グラフに変換すると述べており、記述と一致する。

## ブロック 2：正しい

```text
Analyze first checks the module files and the Go toolchain, then loads each module's packages and adds them to the graph. Entry points, tests, and cross-package edges are added in later passes, after all declaration nodes exist.
```

判定の理由：go.mod とツールチェーンの検査の後にモジュールごとの読み込みと追加を行い、entry.Extract、tests.Extract、addImportEdges などはループの後に実行される。

## ブロック 3：正しい

```text
Options sets the repository root, an output directory to exclude from analysis, GOOS and GOARCH (defaulting to linux and amd64, and ignoring the user's own environment variables), a warning callback, and the call-graph mode (defaulting to VTA).
```

判定の理由：Options の各フィールドと、linux/amd64 および VTA という既定値はコードと一致する。

## ブロック 4：正しい

```text
Result returns the built graph together with the Go version used (from go env GOVERSION), the target GOOS and GOARCH, and the call-graph stage that was actually used. The actual stage can differ from the requested one, because a module that falls back to CHA downgrades the result.
```

判定の理由：Result のフィールドは記述どおりで、いずれかのモジュールで addCalls が CHA を返すと used が CHA になる。

## ブロック 5：正しい

```text
Analyze loops over the modules and, for each one, loads packages with go/packages, adds them, builds the call graph, and collects dependency info. Entry detection runs only after every module's packages are in the graph, so that packages from other modules are not mistaken for external ones.
```

判定の理由：モジュールごとに load、addPackages、addCalls、listDeps を行い、entry.Extract は全モジュールの処理後に別のループで呼ばれる。

## ブロック 6：正しい

```text
Test structure is extracted only after the declaration and file nodes exist. Import edges and type-reference edges are added last, so each edge can point at a node that is already in the graph.
```

判定の理由：tests.Extract は全モジュールの追加後に呼ばれ、その後に addImportEdges と addTypeRefEdges が最後に実行される。

## ブロック 7：正しい

```text
load calls packages.Load on ./... with test packages included and a shared FileSet. It turns missing-dependency errors into ErrMissingDependencies and ignores errors that only mean the build constraints leave no files to compile.
```

判定の理由：load は Tests: true と共有の Fset で ./... を読み、依存の欠落を ErrMissingDependencies に包み、ignorableError に当たるエラーを無視する。

## ブロック 9：正しい

```text
addPackages groups each package's base and test variants into one pkgUnit, skipping the generated .test main packages and anything under excluded directories. addPackage then creates the package node and a file node for each source file, using all files from the base variant and only _test.go files from the test variant.
```

判定の理由：addPackages は .test と除外ディレクトリを飛ばして pkgUnit にまとめ、addPackage は base の全ファイルとテスト版の _test.go からノードを作る。

## ブロック 10：正しい

```text
Files that the build skipped (by constraints, build tags, or cgo) still get file nodes, built with excludedFileData and with no declarations. Each file is registered once in seenFiles, so the same file is not added twice when base and test variants overlap.
```

判定の理由：IgnoredFiles の .go ファイルは excludedFileData でファイルノードになり、addDecls は呼ばれない。seenFiles で重複も防いでいる。

## ブロック 12：正しい

```text
blankImplements converts a compile-time assertion of the form var _ I = (*T)(nil) into an explicit implements edge from T to I. It creates no node for the blank declaration.
```

判定の理由：blankImplements は T から I への EdgeImplements を Explicit: true で追加し、ノードは作らない。

## ブロック 13：正しい

```text
collectRefs records, for each non-test file, the IDs of package-level functions, types, and methods from other packages that it uses. addImportEdges adds a references edge only when the target node exists in the graph, and an imports edge only when the target is a package node; imports of packages outside the repository get no edge.
```

判定の理由：collectRefs は非テストファイルにだけ呼ばれ、別パッケージの関数、型、メソッドの ID を集める。addImportEdges は対象ノードの存在と KindPackage を確認してから辺を張る。

## ブロック 14：正しい

```text
addModule creates a module node that records the Go version, toolchain, requirements, and replace directives from go.mod. The analyzer struct holds the shared state for one run: the root, the excluder, the graph, the FileSet, the seen-file set, the import and reference maps, and the implementation lists.
```

判定の理由：addModule は Go の版、toolchain、require、replace を記録し、analyzer 構造体のフィールドも記述どおりである。

## ブロック 15：正しい

```text
goEnvVersion runs go env GOVERSION in the repository directory with the toolchain environment. If the command fails, it returns the stderr text, or a message saying the Go toolchain is required when the command cannot be started at all.
```

判定の理由：goEnvVersion は root で env を渡して実行し、ExitError なら stderr を、それ以外なら Go ツールチェーンが必要だという文言を含むエラーを返す。

