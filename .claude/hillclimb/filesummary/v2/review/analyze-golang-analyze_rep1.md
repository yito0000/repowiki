# analyze-golang-analyze（2 回目）

ソース：[internal/analyze/golang/analyze.go](../../../../../internal/analyze/golang/analyze.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 10 ブロック

## ブロック 6：細かい矛盾

```text
The analyzer type holds the graph, file set, excluder, and bookkeeping maps for imports, references, interface implementations, and type references. Its add method inserts nodes, rel converts paths to repository-relative file IDs, and lineCount reports file lengths.
```

判定の理由：型参照(type references)もマップで保持するとしているが、typeRefs は常にマップではなく graph.Edge のスライスである。データ構造の細部の誤りで、役割の説明や add、rel、lineCount の説明は正しい。

```go
	typeRefs []graph.Edge
```

## ブロック 1：正しい

```text
This file is the entry point of the Go analyzer. Analyze reads a repository, checks the toolchain, loads packages with type information, and builds a structural graph of modules, packages, files, and declarations.
```

判定の理由：Analyze はツールチェーンを検査し、型情報付きでパッケージを読み込み、モジュール・パッケージ・ファイル・宣言のグラフを作っており、記述と一致する。

## ブロック 2：正しい

```text
The package comment says the package reads Go repositories with type information and converts them into a structural graph.
```

判定の理由：パッケージコメントの内容(型情報付きで読み、構造グラフに変換する)と一致する。

## ブロック 3：正しい

```text
Options controls the repository root, output directory to exclude, build target (GOOS and GOARCH, defaulting to linux and amd64), warning sink, and call graph mode (defaulting to VTA). Result returns the graph along with the Go version, build target, and the call graph mode actually used.
```

判定の理由：Options と Result のフィールド、および linux/amd64 と VTA の既定値はコードと一致する。

## ブロック 4：正しい

```text
Analyze runs in phases: it discovers modules, validates go.mod and toolchain versions, adds module nodes, then for each module loads packages, adds package and declaration nodes, builds call edges, and lists dependencies. Entry extraction and test extraction run only after all declarations exist, so that cross-module packages are not mistaken for external ones. Import, type-reference edges are added last.
```

判定の理由：モジュールの検出、検証、モジュールノードの追加、モジュールごとの処理、入口とテストの抽出、最後の辺の追加という順序は Analyze のコードと一致する。

## ブロック 5：正しい

```text
Package loading uses go/packages with tests included, and fails with a dedicated missing-dependency error or a combined message when load errors remain, ignoring errors caused by build constraints that exclude all files. checkLoaded guards against a silent empty result when a module has Go files but no package loads.
```

判定の理由：load は Tests: true で読み込み、依存不足の専用エラーか結合したメッセージを返し、ビルド制約によるエラーを無視する。checkLoaded の説明もコードと一致する。

## ブロック 7：正しい

```text
addPackages groups the test and non-test versions of each package into one unit, skipping generated test main packages and excluded directories. addPackage then creates the package node, adds file nodes (base files plus test-only files), and adds declaration nodes. Files that the build skipped are recorded as excluded file nodes.
```

判定の理由：addPackages による版の統合と除外、addPackage によるパッケージ・ファイル・宣言ノードの追加、IgnoredFiles の除外ファイルノード化はコードと一致する。

## ブロック 8：正しい

```text
addDecls turns top-level functions, methods, init functions, types, and interfaces into graph nodes with signature, synopsis, and source data, and links them to their file with a contains edge. Blank-identifier declarations of the form var _ I = (*T)(nil) become explicit implements edges instead of nodes.
```

判定の理由：addDecls は関数、メソッド、init、型、インターフェースをノードにして contains の辺を張り、blankImplements は Explicit: true の implements の辺を足しており、記述と一致する。

## ブロック 9：正しい

```text
collectRefs records, for each non-test file, references to declarations and methods in other packages. addImportEdges then adds references edges for those IDs that exist as nodes, and imports edges between analyzed packages only; imports of external packages are kept only as file attributes.
```

判定の理由：collectRefs はテスト以外のファイルだけに呼ばれ、別パッケージの宣言とメソッドの ID を集める。addImportEdges はノードが存在する場合だけ references と imports の辺を張るので、記述と一致する。

## ブロック 10：正しい

```text
Small helpers handle Go version lookup via go env GOVERSION, deduplicate sorted error lines, and produce the stable ID of a Go object. Errors from go env explain that the Go toolchain is required when the command cannot start.
```

判定の理由：goEnvVersion、dedup、objectID の説明はコードと一致し、コマンドを起動できないなど ExitError 以外の失敗では the Go toolchain is required と示す。

