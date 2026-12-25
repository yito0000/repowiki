# pipeline-analyze（1 回目）

ソース：[internal/pipeline/analyze.go](../../../../../internal/pipeline/analyze.go)、[internal/pipeline/check.go](../../../../../internal/pipeline/check.go)、[internal/pipeline/pipeline.go](../../../../../internal/pipeline/pipeline.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 12 ブロック

## ブロック 1：正しい

対象：`internal/pipeline/analyze.go`

```text
This file implements the analysis stage shared by generate and check. It reads the repository with one set of rules and builds the structural graph.
```

判定の理由：analyze のコメントと実装のとおり、generate と check に共通の規則でリポジトリを読み、構造グラフを作る。

## ブロック 2：正しい

対象：`internal/pipeline/analyze.go`

```text
The analysis type embeds the Go analysis result, which holds the graph. It adds a Schema field that records where the table schema came from.
```

判定の理由：analysis は *golang.Result を埋め込み、スキーマの出どころを表す Schema フィールドを持つ。

## ブロック 3：正しい

対象：`internal/pipeline/analyze.go`

```text
Before analysis, analyze warns once about symbolic links that point outside the repository. Those files are not read, and the warning leaves out the link target because it is the user's local path.
```

判定の理由：解析の前に repofs.OutsideLinks の結果を一度だけ警告しており、読まないこととリンク先を含めないことはコメントと警告文に合う。

## ブロック 4：正しい

対象：`internal/pipeline/analyze.go`

```text
The analyzers run in a fixed order: Go, then CI, VCS, docs and infra, then API definitions, then SQL. API definitions run after Go because they link to endpoints and gRPC services. The SQL schema runs last because it must link ORM models and sqlc generated types to Go types. Any error stops the run.
```

判定の理由：呼び出し順は golang、ci、vcs、docs、infra、apidef、sql で、順序の理由もコメントと一致し、どのエラーでも即座に返る。

## ブロック 5：正しい

対象：`internal/pipeline/check.go`

```text
This file implements the check command, which is stage 11 (evidence verification). It checks an existing wiki against a structural graph built from the current repository.
```

判定の理由：Check は工程 11（根拠検査）で、生成済みの wiki を今のリポジトリの構造グラフに照らして検査する。

## ブロック 6：正しい

対象：`internal/pipeline/check.go`

```text
CheckRequest carries the repo and output paths, optional GOOS and GOARCH overrides, and a warning callback. Validate checks the GOOS and GOARCH values and returns a UsageError that names the flag.
```

判定の理由：CheckRequest のフィールドと、Validate が GOOS と GOARCH を確かめて Flag 付きの UsageError を返す動作は、コードと一致する。

## ブロック 7：正しい

対象：`internal/pipeline/check.go`

```text
Check validates the request, resolves absolute paths and reads the evidence file from the output directory. If the file is missing, it returns a usage error that tells the user to run generate first. It then loads the config, applies flag overrides, and runs analyze with the VTA call graph.
```

判定の理由：検証、絶対パス化、根拠ファイルの読み込み、設定の読み込み、フラグの上書き、CallGraphVTA での analyze という順序と、ファイルがないときの UsageError はコードのとおりである。

## ブロック 8：正しい

対象：`internal/pipeline/check.go`

```text
Check reads the pages named in the evidence and loads the reference features. It expands them against the graph to get the excluded set. It then calls verify.Check with the evidence, pages, graph, Go version, whether the repository has tags, and the excluded set.
```

判定の理由：根拠にあるページを読み、reference.Load と Expand で Excluded を得て、挙げられた入力で verify.Check を呼んでいる。

## ブロック 9：正しい

対象：`internal/pipeline/pipeline.go`

```text
This file holds the package-level documentation and the helpers shared by generate and check. The package calls the steps of generate and check in the order of the pipeline stages. Flag parsing and the display of results and warnings are left to cmd/repowiki.
```

判定の理由：パッケージコメントの内容（工程の順に呼ぶこと、フラグの読み取りと表示は cmd/repowiki が受け持つこと）と一致し、共通の補助の型と関数もこのファイルにある。

## ブロック 10：正しい

対象：`internal/pipeline/pipeline.go`

```text
UsageError marks a failure to start because of bad input, such as a flag, the config file or the .repowiki/ listing. Its message is prefixed with the flag name when one is set, and it unwraps to the underlying error.
```

判定の理由：UsageError のコメント、Flag があるときに名前を前に付ける Error、Err を返す Unwrap と一致する。

## ブロック 11：正しい

対象：`internal/pipeline/pipeline.go`

```text
The file defines default values for concurrency, usage limit and call graph mode. It also defines two sentinel errors, one for stopping at the usage limit and one for an LLM stage failure. The reason has already been reported through Warn when either is returned, so callers print nothing more.
```

判定の理由：3 つの既定値の定数と、ErrUsageLimit と ErrLLMFailed の定義があり、理由を Warn で伝え終えていて呼び出し側は文を出さないこともコメントに書かれている。

## ブロック 12：正しい

対象：`internal/pipeline/pipeline.go`

```text
absPaths converts the user-given repo and output paths to absolute paths.
```

判定の理由：absPaths は repo と out をそれぞれ filepath.Abs で絶対パスにして返す。

