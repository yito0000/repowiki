# pipeline-analyze（2 回目）

ソース：[internal/pipeline/analyze.go](../../../../../internal/pipeline/analyze.go)、[internal/pipeline/check.go](../../../../../internal/pipeline/check.go)、[internal/pipeline/pipeline.go](../../../../../internal/pipeline/pipeline.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 12 ブロック

## ブロック 1：正しい

対象：`internal/pipeline/analyze.go`

```text
analyze is the analysis stage shared by generate and check. It reads the repository under one set of rules and builds the structural graph.
```

判定の理由：analyze のコメントとコードのとおり、generate と check に共通の規則でリポジトリを読み、構造グラフを作る。

## ブロック 2：正しい

対象：`internal/pipeline/analyze.go`

```text
The Go analysis runs first. The CI, VCS, docs, infra, and API definition analyzers then add to the graph. The SQL schema is built last, because it links ORM models to sqlc generated types found in the Go analysis.
```

判定の理由：golang.Analyze の後に ci、vcs、docs、infra、apidef が続き、最後に sqlanalyze.Analyze を呼ぶ。SQL を最後にする理由も、ORM のモデルと sqlc の生成型を結ぶためというコメントに沿う。

## ブロック 3：正しい

対象：`internal/pipeline/analyze.go`

```text
Symbolic links that point outside the repository are reported once as warnings. The warning omits the link target, because that path is local to the user.
```

判定の理由：repofs.OutsideLinks の結果を一度だけ warn で伝えており、リンク先は利用者の手元のパスなので警告に含めないとコメントにある。

## ブロック 4：正しい

対象：`internal/pipeline/analyze.go`

```text
The analysis type embeds the Go analysis result and adds the SQL schema result, so callers can reach the graph and the schema from one value.
```

判定の理由：analysis は *golang.Result を埋め込み、sqlanalyze.Result 型の Schema を持つため、一つの値からグラフとスキーマに届く。

## ブロック 5：正しい

対象：`internal/pipeline/check.go`

```text
Check is the evidence verification stage. It checks an already generated wiki against the structural graph of the current repository.
```

判定の理由：Check は生成済み wiki の根拠とページを読み、今のリポジトリを解析した構造グラフに照らして verify.Check で検査する。

## ブロック 6：正しい

対象：`internal/pipeline/check.go`

```text
CheckRequest.Validate checks the GOOS and GOARCH flags when they are set. An invalid value is returned as a UsageError that names the flag.
```

判定の理由：Validate は nil でない GOOS と GOARCH だけを検証し、誤りがあれば Flag にフラグ名を入れた UsageError を返す。

## ブロック 7：正しい

対象：`internal/pipeline/check.go`

```text
Check needs the evidence file written by a previous generate run. If that file is missing, it returns a UsageError that tells the user to run generate first.
```

判定の理由：根拠ファイルが os.ErrNotExist のとき、repowiki generate を先に実行するよう伝える UsageError を返す。

## ブロック 8：正しい

対象：`internal/pipeline/check.go`

```text
Check lets the GOOS and GOARCH flags override the configuration file, analyzes the repository with the VTA call graph, and reads each page listed in the evidence. It then verifies those pages against the graph, the Go version, the repository tags, and the features excluded by the reference rules.
```

判定の理由：フラグによる設定の上書き、CallGraphVTA での解析、ev.Pages() の各ページの読み取り、Graph・GoVersion・HasTags・Excluded を渡す検査のいずれもコードと一致する。

## ブロック 9：正しい

対象：`internal/pipeline/pipeline.go`

```text
This package runs the generate and check steps in the order of the pipeline stages. Reading flags and showing results or warnings is left to cmd/repowiki.
```

判定の理由：パッケージコメントに、工程の順に手順を呼び、フラグの読み取りと結果や警告の表示は cmd/repowiki が受け持つとある。

## ブロック 10：正しい

対象：`internal/pipeline/pipeline.go`

```text
UsageError marks an input mistake, such as a bad flag, a bad configuration file, or a bad .repowiki/ listing, that stops the run before it starts. It names the flag when the mistake comes from one, and it unwraps to the underlying error.
```

判定の理由：UsageError はフラグ、設定ファイル、.repowiki/ の一覧の誤りで始められなかったことを表す型で、フラグの誤りなら Flag に名前を持ち、Unwrap は元のエラーを返す。

## ブロック 11：正しい

対象：`internal/pipeline/pipeline.go`

```text
The package sets defaults for concurrency (4), the LLM usage limit (50), and the call graph mode (vta), used when neither a flag nor the configuration file sets them. It also defines two sentinel errors: one for stopping at the usage limit and one for an LLM stage failure. Both are used after the reason has already been reported as a warning, and no pages are written in those cases.
```

判定の理由：既定値 4、50、vta と、ErrUsageLimit と ErrLLMFailed の定義が一致する。理由を Warn で伝えた後に使い、ページは書き出さないこともコメントに沿う。

## ブロック 12：正しい

対象：`internal/pipeline/pipeline.go`

```text
absPaths converts the repository and output paths given by the user into absolute paths.
```

判定の理由：absPaths は repo と out をそれぞれ filepath.Abs で絶対パスにして返す。

