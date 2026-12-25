# analyze-golang-analyze（2 回目）

ソース：[internal/analyze/golang/analyze.go](../../../../../internal/analyze/golang/analyze.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 2・確かめられない 0・全 8 ブロック

## ブロック 7：重い矛盾

```text
collectRefs records, for each non-test file, the IDs of package-level declarations and methods it uses from other packages. addImportEdges later turns them into references edges, and turns the recorded imports into imports edges. Both are limited to nodes that exist in the graph, so external packages get no edges.
```

判定の理由：collectRefs が別のパッケージのパッケージレベルの宣言の ID を記録するという記述が誤り。switch が扱うのは *types.Func と *types.TypeName だけなので、別のパッケージの変数や定数を使うという普通の条件では何も記録されない。

```go
		case *types.TypeName:
			if obj.Parent() == obj.Pkg().Scope() {
				ref = graph.DeclID(obj.Pkg().Path(), o.Name())
			}
		}
		if ref != "" && !seen[ref] {
```

## ブロック 4：細かい矛盾

```text
The load function runs go/packages on ./... with tests, types, syntax and module info. It ignores errors that only mean build constraints removed all files. Other errors are sorted and deduplicated, and a missing-dependency failure is wrapped as ErrMissingDependencies. goEnvVersion gets the toolchain version by running go env GOVERSION.
```

判定の理由：無視するのはビルド制約で全ファイルが外れたエラーだけで、それ以外は集めて報告するという記述が誤り。ignorableError は "no non-test Go files" も無視するので、テストファイルしかないパッケージのエラーという条件では記述が成り立たない。

```go
	return strings.Contains(msg, "build constraints exclude all Go files") ||
		strings.Contains(msg, "no non-test Go files")
```

## ブロック 6：細かい矛盾

```text
addDecls turns functions, methods, init functions, and type and interface declarations into nodes with signature, synopsis and source text. Blank-identifier declarations are not made into nodes. For var and const specs, blankImplements converts the idiom `var _ I = (*T)(nil)` into an explicit implements edge from T to I.
```

判定の理由：ブランク識別子の宣言はノードにしないという記述は、`func (T) _() {}` のようなブランク名のメソッドという条件で成り立たない。レシーバの分岐が name == "_" の判定より先にあるため、メソッドのノードが作られる。

```go
			if recv := receiverName(d); recv != "" {
				data.Receiver = recv
				data.Exported = data.Exported && ast.IsExported(recv)
				n = graph.Node{ID: graph.MethodID(pkgPath, recv, name), Kind: graph.KindMethod, Name: recv + "." + name}
			} else if name == "init" {
```

## ブロック 1：正しい

```text
This file is the entry point of the Go analyzer. Analyze takes a repository root and build settings, and returns a structural graph with the Go toolchain version, GOOS, GOARCH and the call graph mode actually used.
```

判定の理由：Analyze は RepoRoot とビルド構成を受け取り、Graph、GoVersion、GOOS、GOARCH、実際に使った CallGraph を持つ Result を返すので、記述どおり。

## ブロック 2：正しい

```text
Options holds the repo root, an output directory to exclude, GOOS and GOARCH (defaulting to linux and amd64 without reading the caller's environment), a warning sink, and the call graph mode (defaulting to VTA).
```

判定の理由：Options の各フィールドと、GOOS/GOARCH の既定値 linux/amd64、CallGraph の既定値 VTA は、いずれもコードと一致する。

## ブロック 3：正しい

```text
Analyze first discovers modules and validates the go lines, the GOROOT and the toolchain version. It then adds module nodes, and for each module loads packages, adds packages and the call graph, and lists dependencies. Entry-point extraction runs only after all modules are in the graph, so a package from another module is not mistaken for an external one. Test structure extraction and the import and type-reference edges come last.
```

判定の理由：モジュールの検出、go 行・GOROOT・ツールチェーンの検査、モジュールごとの読み込み、全モジュール後の入口の検出、テストの抽出、最後の辺の追加という順序は Analyze のコードと一致する。

## ブロック 5：正しい

```text
addPackages groups the loaded packages into pkgUnits, which pair a version without tests with one that has tests. This covers external test packages too. It skips the generated .test main packages and excluded directories, and adds the units in sorted order. addPackage then creates the package node, the file nodes and the contains edges. It takes all files from the non-test version and only _test.go files from the test version, and it also adds files that build constraints ignored.
```

判定の理由：pkgUnit へのまとめ方、.test パッケージと除外ディレクトリの読み飛ばし、整列した順の追加、ファイルの取り込み方、IgnoredFiles の追加は、いずれも addPackages と addPackage のコードと一致する。

## ブロック 8：正しい

```text
checkLoaded fails when a module has Go files but no package was loaded. This can happen when the toolchain cannot start the compiler, and without the check the output would be nearly empty. hasGoFiles looks for such files while skipping nested modules, testdata, vendor, dot and underscore directories, and excluded directories.
```

判定の理由：checkLoaded がエラーにする条件とその理由、hasGoFiles が読み飛ばすディレクトリは、いずれもコードとコメントに一致する。

