# pipeline-generate（2 回目）

ソース：[internal/pipeline/generate.go](../../../../../internal/pipeline/generate.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
generate.go is the entry point of the generate pipeline. It validates the request, loads settings and LLM units, runs repository analysis, and then either stops after a dry-run estimate or assembles the site and writes the wiki pages.
```

判定の理由：Generate は Validate、loadSettings、loadUnits、analyze の順に呼び、DryRun なら見積もりだけで戻り、そうでなければ assemble を経て render.Write で書き出すので、記述どおりである。

## ブロック 2：正しい

```text
Generate is documented as running stages 1 through 10 in order: analysis, summarization and grouping, reference and design-doc descriptions, and finally the product overview written after all other summaries and pages are decided.
```

判定の理由：Generate のコメントに工程 1 から 10 までを順に呼ぶとあり、解析、要約と束ね、リファレンスと設計書の説明、最後にプロダクト概要という順序もコードと一致する。

## ブロック 3：正しい

```text
GenerateRequest.Validate rejects combining the dry-run and no-LLM flags and checks the concurrency, usage-limit, callgraph, GOOS, GOARCH, and pkgsite values, wrapping failures as usage errors that name the flag.
```

判定の理由：Validate は --dry-run と --no-llm の併用を拒み、挙げられた 6 つの値を検証して、失敗を Flag 付きの UsageError で返す。併用のエラーは Flag を設定しないが、メッセージに両方のフラグ名が入る。

## ブロック 4：正しい

```text
Settings are resolved in layers: command-line flags override the config file, and the pick helper chooses flag value, then file value, then default. The language used for fixed labels falls back to the same default as the LLM output language.
```

判定の理由：loadSettings はフラグを設定ファイルより優先し、pick はフラグ、ファイル、既定値の順に選ぶ。lang() は既定値を入れた s.llm.Language を使うので、LLM の本文と同じ既定の言語になる。

## ブロック 5：正しい

```text
loadUnits reads the component, feature, and domain registries before analysis, so invalid units such as reserved slugs stop the run early as usage errors.
```

判定の理由：loadUnits は components、features、domain の一覧を analyze の前に読み、誤りを UsageError で返す。--no-llm では呼ばれないが、記述はそれと矛盾しない。

## ブロック 6：正しい

```text
assemble decides which files and databases get their own pages, honoring recorded layouts when frozen and warning about new candidates, and builds the render site with facts and options. Coverage is measured only when the coverage flag is set.
```

判定の理由：assemble はファイルとデータベースのページの分け方を決め、Frozen では記録にある分け方を保って新たな候補を警告し、Facts と Options を持つ render.Site を作る。カバレッジは WithCoverage のときだけ測る。

## ブロック 7：正しい

```text
splitReference decides whether the feature reference is split by module, and records the decision unless the run is frozen. referenceMoves reports the URL changes this causes for each feature page.
```

判定の理由：splitReference は DecideSplit で分割を決め、Frozen でなければ SaveSplitReference で記録する。referenceMoves は機能ごとに「前 -> 後」のパスを返す。

## ブロック 8：正しい

```text
coverage runs go test with coverage profiles per module and maps statement coverage per package. It skips measurement with a warning when the analysis target differs from the host platform, and drops all coverage with a warning if a test run fails.
```

判定の理由：coverage はモジュールごとに RunCoverage を呼び、パッケージごとの文単位のカバレッジを返す。GOOS か GOARCH が実行環境と違うときと、テストが失敗したときは、警告して nil を返す。

## ブロック 9：正しい

```text
releaseTargetWarnings warns when release automation builds for OS or architecture values that do not include the analysis target, suggesting the config or flag change to make. Configurations with no listed targets are not checked.
```

判定の理由：releaseTargetWarnings は、対象の GOOS か GOARCH に解析の値が含まれないとき、フラグか設定の変更を勧める警告を返す。対象の一覧が空なら len の条件により判定しない。

