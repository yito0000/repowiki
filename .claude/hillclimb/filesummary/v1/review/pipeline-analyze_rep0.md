# pipeline-analyze（1 回目）

ソース：[internal/pipeline/analyze.go](../../../../../internal/pipeline/analyze.go)、[internal/pipeline/check.go](../../../../../internal/pipeline/check.go)、[internal/pipeline/pipeline.go](../../../../../internal/pipeline/pipeline.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 15 ブロック

## ブロック 1：正しい

対象：`internal/pipeline/analyze.go`

```text
This file holds the analysis stage (stage 1). It reads the repository under rules shared by generate and check and builds the structure graph.
```

判定の理由：analyze のコメントと、Check からの呼び出しおよび構造グラフを組み立てる処理に一致する。

## ブロック 2：正しい

対象：`internal/pipeline/analyze.go`

```text
The analysis type embeds the Go analysis result, whose graph collects the whole structure graph, and adds Schema, which records where the schema used to build the tables came from.
```

判定の理由：analysis は *golang.Result を埋め込み、スキーマの出どころを表す Schema を持つ。

## ブロック 3：正しい

対象：`internal/pipeline/analyze.go`

```text
analyze first warns once about each symbolic link pointing outside the repository, since no analysis reads such files. The warning leaves out the link target because it is a path on the user's machine.
```

判定の理由：最初に repofs.OutsideLinks の結果を1件ずつ警告し、リンク先は警告に含めていない。

## ブロック 4：正しい

対象：`internal/pipeline/analyze.go`

```text
analyze runs the Go analysis first, then the CI, VCS, docs, infra, API definition and SQL analyses, which all add to the same graph. It stops at the first error.
```

判定の理由：Go、CI、VCS、docs、infra、apidef、SQL の順に同じ res.Graph を渡して呼び、エラーがあればその時点で返す。

## ブロック 5：正しい

対象：`internal/pipeline/analyze.go`

```text
The order matters in two places. API definitions are read after the Go analysis so they can be linked to endpoints and gRPC services, and tables are built after Go types are read so ORM models and sqlc-generated types can be linked.
```

判定の理由：API 定義とテーブルを Go の解析の後に読む理由は、コード中のコメントと呼び出し順に一致する。

## ブロック 6：正しい

対象：`internal/pipeline/check.go`

```text
This file implements the check command, the evidence verification stage (stage 11). It verifies an already generated wiki against the structure graph obtained by analyzing the current repository.
```

判定の理由：Check は工程 11 の根拠検査で、生成済みの wiki を今のリポジトリの構造グラフに照らして検査する。

## ブロック 7：正しい

対象：`internal/pipeline/check.go`

```text
CheckRequest carries the repository and output paths as the user gave them, optional GOOS and GOARCH values that override the config file (nil means unset), and a warning callback.
```

判定の理由：CheckRequest のフィールドとコメント、および Check での GOOS/GOARCH の上書き処理に一致する。

## ブロック 8：正しい

対象：`internal/pipeline/check.go`

```text
CheckRequest.Validate checks the GOOS and GOARCH values only when they are given, and reports an invalid one as a UsageError naming the flag.
```

判定の理由：nil の値は飛ばし、不正な値はフラグ名を入れた UsageError で返す。

## ブロック 9：正しい

対象：`internal/pipeline/check.go`

```text
Check reads the evidence file from the output directory before analyzing. If the file is missing, it returns a UsageError telling the user to run repowiki generate first. Failures to read the evidence, config or reference list are also usage errors.
```

判定の理由：根拠ファイルは解析の前に読み、無ければ generate の実行を促す UsageError を返す。根拠、設定、reference.Load の失敗も UsageError になる。

## ブロック 10：正しい

対象：`internal/pipeline/check.go`

```text
Check analyzes the repository with the VTA call graph and loads the pages listed in the evidence, silently skipping any it cannot read. It then calls verify.Check with the graph, Go version, tag presence and the items excluded by the reference split.
```

判定の理由：CallGraphVTA で解析し、読めないページは黙って飛ばし、グラフ、Go のバージョン、タグの有無、Excluded を verify.Check に渡している。

## ブロック 11：正しい

対象：`internal/pipeline/pipeline.go`

```text
The package calls the steps of generate and check in the order of the stages in the processing flow (docs/design/pipeline.md). Reading flags and displaying results and warnings are left to cmd/repowiki.
```

判定の理由：パッケージコメントの内容と一致する。

## ブロック 12：正しい

対象：`internal/pipeline/pipeline.go`

```text
UsageError means a run could not start because of bad input: a flag, the config file, or a list under .repowiki/. Its message is prefixed with the flag name when a flag was at fault, and Unwrap exposes the underlying error.
```

判定の理由：UsageError のコメントと、Error のフラグ名の接頭辞、Unwrap の実装に一致する。

## ブロック 13：正しい

対象：`internal/pipeline/pipeline.go`

```text
ErrUsageLimit and ErrLLMFailed mark stops whose reason has already been reported through Warn, so the caller prints nothing more. The former means the LLM usage limit was reached and no pages were written; the latter means an LLM stage failed and pages could not be written.
```

判定の理由：ErrUsageLimit と ErrLLMFailed の宣言に付いたコメントの内容と一致する。

## ブロック 14：正しい

対象：`internal/pipeline/pipeline.go`

```text
The file defines the defaults used when neither a flag nor the config file sets a value: concurrency 4, usage limit 50 and call graph mode vta.
```

判定の理由：定数 DefaultConcurrency=4、DefaultUsageLimit=50、DefaultCallGraph="vta" とそのコメントに一致する。

## ブロック 15：正しい

対象：`internal/pipeline/pipeline.go`

```text
absPaths converts the user-supplied repository and output paths to absolute paths.
```

判定の理由：absPaths は repo と out をそれぞれ filepath.Abs で絶対パスにして返す。

