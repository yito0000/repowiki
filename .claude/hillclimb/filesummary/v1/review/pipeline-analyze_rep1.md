# pipeline-analyze（2 回目）

ソース：[internal/pipeline/analyze.go](../../../../../internal/pipeline/analyze.go)、[internal/pipeline/check.go](../../../../../internal/pipeline/check.go)、[internal/pipeline/pipeline.go](../../../../../internal/pipeline/pipeline.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 13 ブロック

## ブロック 1：正しい

対象：`internal/pipeline/analyze.go`

```text
Runs the analysis stage, which reads the repository and builds the structure graph using rules shared by generate and check.
```

判定の理由：analyze は generate と check に共通の規則でリポジトリを読み、構造グラフを作る工程であり、記述と一致する。

## ブロック 2：正しい

対象：`internal/pipeline/analyze.go`

```text
analyze first warns once about symbolic links that point outside the repository, which no analyzer reads. The warning omits the link target because it is a local path on the user's machine.
```

判定の理由：最初に repofs.OutsideLinks の結果を警告し、警告文にはリンク自体のパスだけが入りリンク先は含まれない。

## ブロック 3：正しい

対象：`internal/pipeline/analyze.go`

```text
The analyzers run in a fixed order and add to one graph: Go, CI, version control, documents, infrastructure, API definitions and SQL. Any analyzer error stops the stage.
```

判定の理由：Go、CI、VCS、docs、infra、apidef、SQL の順に同じグラフを渡して呼び、どのエラーでも直ちに返している。

## ブロック 4：正しい

対象：`internal/pipeline/analyze.go`

```text
API definitions are read after the Go analysis because they are linked to endpoints and gRPC services. Tables are built after Go types are read so that ORM models and sqlc generated types can be connected.
```

判定の理由：API 定義とテーブルを Go の解析の後に読む理由は、コードの順序とコメントのとおりである。

## ブロック 5：正しい

対象：`internal/pipeline/analyze.go`

```text
The analysis type embeds the Go analysis result, whose graph collects all findings, and adds the schema result that records where the tables came from.
```

判定の理由：analysis は *golang.Result を埋め込み、テーブルの出どころを表す Schema を加えている。

## ブロック 6：正しい

対象：`internal/pipeline/check.go`

```text
Implements the check command, the evidence verification stage that compares an already generated wiki against a structure graph built from the current repository.
```

判定の理由：Check は生成済みの wiki を、今のリポジトリを解析した構造グラフに照らして検査する。

## ブロック 7：正しい

対象：`internal/pipeline/check.go`

```text
CheckRequest carries the repository and output paths as the user gave them, optional GOOS and GOARCH values that override the config file, and a warning callback. Validate checks those two flag values and reports a bad one as a UsageError naming the flag.
```

判定の理由：CheckRequest のフィールドと、Validate が goos と goarch を確かめてフラグ名付きの UsageError を返す動作は記述と一致する。

## ブロック 8：正しい

対象：`internal/pipeline/check.go`

```text
Check reads the evidence file from the output directory before analyzing anything. If the file is missing, it returns a UsageError telling the user to run generate first. Failures to read the evidence, the configuration or the reference list are also usage errors.
```

判定の理由：根拠ファイルは解析より前に読まれ、ない場合は generate を促す UsageError になる。根拠、設定、reference.Load の失敗も UsageError で返る。

## ブロック 9：正しい

対象：`internal/pipeline/check.go`

```text
It then analyzes the repository with the VTA call graph, loads the pages listed in the evidence, and passes them to the verifier with the graph, Go version, tag presence and the nodes excluded by the reference split. Pages that cannot be read are left out of the input rather than causing an error here.
```

判定の理由：CallGraphVTA で解析し、読めたページだけを pages に入れ、グラフ、Go のバージョン、タグの有無、Excluded とともに verify.Check に渡している。

## ブロック 10：正しい

対象：`internal/pipeline/pipeline.go`

```text
Defines the pipeline package's shared pieces: default settings, error types and path resolution. The package calls the steps of generate and check in the order of the processing flow, while cmd/repowiki reads flags and displays results and warnings.
```

判定の理由：既定値、エラー型、absPaths を定義しており、cmd/repowiki との分担もパッケージコメントのとおりである。

## ブロック 11：正しい

対象：`internal/pipeline/pipeline.go`

```text
UsageError means a run could not start because of bad input in flags, the config file or the lists under .repowiki/. Its message is prefixed with the flag name when a flag is at fault, and Unwrap exposes the underlying error.
```

判定の理由：UsageError の意味、Flag があるときだけ付く接頭辞、Unwrap の動作はコードと一致する。

## ブロック 12：正しい

対象：`internal/pipeline/pipeline.go`

```text
ErrUsageLimit and ErrLLMFailed mean the reason has already been reported through Warn, so the caller should print nothing more. The first is a stop at the LLM usage limit with no pages written, and the second is an LLM stage failure that prevented writing pages.
```

判定の理由：二つのエラー変数の意味と、呼び出し側がこれ以上の文を出さないことは、宣言のコメントと一致する。

## ブロック 13：正しい

対象：`internal/pipeline/pipeline.go`

```text
When neither a flag nor the config file sets them, the defaults are a concurrency of 4, a usage limit of 50 and the vta call graph. absPaths turns the user's repository and output paths into absolute paths.
```

判定の理由：既定値の定数は 4、50、"vta" であり、absPaths は両方のパスを filepath.Abs で絶対パスにする。

