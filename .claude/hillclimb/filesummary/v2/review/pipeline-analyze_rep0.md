# pipeline-analyze（1 回目）

ソース：[internal/pipeline/analyze.go](../../../../../internal/pipeline/analyze.go)、[internal/pipeline/check.go](../../../../../internal/pipeline/check.go)、[internal/pipeline/pipeline.go](../../../../../internal/pipeline/pipeline.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 15 ブロック

## ブロック 1：正しい

対象：`internal/pipeline/analyze.go`

```text
analyze runs the analysis stage that generate and check share. It reads the repository under one set of rules and builds the structural graph that later stages use.
```

判定の理由：analyze のコメントと処理のとおり、generate と check に共通の規則でリポジトリを読み、構造グラフを作る。

## ブロック 2：正しい

対象：`internal/pipeline/analyze.go`

```text
The stage is described as stage 1 (analysis), and generate and check both call it so that they apply the same rules.
```

判定の理由：コメントに工程 1(解析)とあり、generate と check で共通の規則で読むと書かれている。check.go からの呼び出しも確認できる。

## ブロック 3：正しい

対象：`internal/pipeline/analyze.go`

```text
The analyzers run in a fixed order: Go code first, then CI, VCS, docs, infrastructure, and SQL. API definitions run after Go because they attach to endpoints and gRPC services, and the SQL schema is built last because it joins ORM models with sqlc generated types.
```

判定の理由：コードの順序は Go、CI、VCS、docs、infra、apidef、SQL であり、API 定義が Go の後、SQL が最後という記述と一致する。理由もコメントに沿っている。

## ブロック 4：正しい

対象：`internal/pipeline/analyze.go`

```text
Symbolic links that point outside the repository are reported once as warnings and are not read. The warning leaves out the link target, because that path belongs to the user's machine.
```

判定の理由：OutsideLinks の結果をここで一度だけ警告し、読まないと伝えている。リンク先を警告に含めない理由もコメントのとおりである。

## ブロック 5：正しい

対象：`internal/pipeline/analyze.go`

```text
The analysis type embeds the Go analysis result, which holds the structural graph in its Graph field, and adds the Schema result from the SQL analyzer.
```

判定の理由：analysis は *golang.Result を埋め込み、sqlanalyze.Result 型の Schema を持つ。グラフは Result.Graph に入る。

## ブロック 6：正しい

対象：`internal/pipeline/check.go`

```text
Check is the evidence verification stage. It checks an already generated wiki against the structural graph of the repository as it is now.
```

判定の理由：Check は生成済みの wiki を、今のリポジトリを解析した構造グラフに照らして検査する。

## ブロック 7：正しい

対象：`internal/pipeline/check.go`

```text
CheckRequest carries the repository and output paths as the user gave them, optional GOOS and GOARCH values that override the config file when set, and a warning callback.
```

判定の理由：CheckRequest のフィールドとコメントに一致する。GOOS と GOARCH は nil でなければ設定ファイルの値を上書きする。

## ブロック 8：正しい

対象：`internal/pipeline/check.go`

```text
Validate checks the GOOS and GOARCH values when they are given. An invalid value is returned as a UsageError that names the flag.
```

判定の理由：nil の値は飛ばし、不正な値は Flag にフラグ名を入れた UsageError で返す。

## ブロック 9：正しい

対象：`internal/pipeline/check.go`

```text
Check reads the evidence file from the output directory. If that file is missing, it returns a usage error telling the user to run generate first. It then loads the config, runs the analysis with the VTA call graph, and reads the generated pages listed in the evidence.
```

判定の理由：根拠ファイルの読み込み、欠落時の UsageError、設定の読み込み、CallGraphVTA での解析、ページの読み込みという順序がコードと一致する。

## ブロック 10：正しい

対象：`internal/pipeline/check.go`

```text
Check loads the reference features and excludes the parts they mark. It passes the evidence, pages, graph, Go version, and tag presence to the verifier, which returns the result.
```

判定の理由：reference.Load と Expand で除外対象を求め、根拠、ページ、グラフ、Go のバージョン、タグの有無とともに verify.Check に渡し、その結果を返す。

## ブロック 11：正しい

対象：`internal/pipeline/pipeline.go`

```text
The pipeline package runs the generate and check steps in the order of the stages in the design document. Reading flags and displaying results and warnings are left to the cmd/repowiki entry point.
```

判定の理由：パッケージコメントの、設計文書の工程の順に呼び、フラグの読み取りと表示は cmd/repowiki が受け持つという説明に一致する。

## ブロック 12：正しい

対象：`internal/pipeline/pipeline.go`

```text
UsageError marks a run that could not start because the input was wrong: flags, the config file, or the list in .repowiki/. Its Flag field is set only for flag errors. Error formats the message as the flag name followed by the cause, and Unwrap returns the cause.
```

判定の理由：UsageError の意味、Flag がフラグの誤りのときだけ入ること、Unwrap が原因を返すことはコードと一致する。Error はフラグがあればその名前に続けて原因を出し、Flag が空なら原因だけになる。

## ブロック 13：正しい

対象：`internal/pipeline/pipeline.go`

```text
The package sets defaults used when neither a flag nor the config file gives a value: concurrency 4, usage limit 50, and call graph mode vta.
```

判定の理由：定数は DefaultConcurrency = 4、DefaultUsageLimit = 50、DefaultCallGraph = "vta" であり、コメントの用途とも一致する。

## ブロック 14：正しい

対象：`internal/pipeline/pipeline.go`

```text
ErrUsageLimit and ErrLLMFailed are sentinel errors. They mean the run stopped after the reason was already reported through warnings, so callers should print nothing more. ErrUsageLimit means the LLM usage limit was reached and no pages were written. ErrLLMFailed means the LLM stage failed before pages could be written.
```

判定の理由：二つのエラー変数のコメントに、理由を Warn で伝え終えていること、呼び出し側はこれ以上の文を出さないこと、ページを書き出していないことが書かれている。

## ブロック 15：正しい

対象：`internal/pipeline/pipeline.go`

```text
absPaths converts the repository and output paths that the user gave into absolute paths.
```

判定の理由：absPaths は repo と out をそれぞれ filepath.Abs で絶対パスにして返す。

