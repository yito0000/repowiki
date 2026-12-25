# pipeline-generate（2 回目）

ソース：[internal/pipeline/generate.go](../../../../../internal/pipeline/generate.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 11 ブロック

## ブロック 1：正しい

```text
This file holds the entry point of the generate command. Generate analyzes a repository and writes the wiki, running stages 1 to 10 in order: analysis, LLM summarization and grouping, reference and design-document descriptions, then the product overview.
```

判定の理由：Generate は解析、要約と束ね、リファレンスと設計書の説明、プロダクト概要の順に工程を呼んで wiki を書き出しており、記述と一致する。

## ブロック 2：正しい

```text
GenerateRequest carries the inputs: repo and output paths, mode flags such as NoLLM, DryRun, Frozen and WithCoverage, and optional overrides that beat the config file. GenerateResult reports whether it was a dry run, how many pages were written, and whether any LLM call failed so the output is partial.
```

判定の理由：GenerateRequest と GenerateResult のフィールドとコメントが記述と一致する。

## ブロック 3：正しい

```text
Generate first validates the request and resolves absolute paths. It checks that the repo is a directory, loads settings, and loads the unit registries unless NoLLM is set. After analysis it emits release-target warnings. In dry-run mode it returns only the LLM estimate, before any page, layout file or coverage run is produced.
```

判定の理由：検証、絶対パス、ディレクトリの確認、設定、単位の一覧、解析、警告の順であり、DryRun ではページの組み立ての前に見積もりだけを出して戻る。

## ブロック 4：正しい

```text
Unless NoLLM is set, Generate summarizes the repo, splits the reference and saves the page layout (unless Frozen). It writes the overview last, after all other summaries and pages are fixed. It then builds the site and writes the files. The page count excludes .evidence.json and .diagrams.json.
```

判定の理由：NoLLM でなければ要約、リファレンスの分割、Frozen でないときの layout.save、概要の順に進み、ページ数は len(files)-2 で返すので記述と一致する。

## ブロック 5：正しい

```text
GenerateRequest.Validate rejects combining dry-run with no-llm. It also checks concurrency, usage-limit, callgraph, goos, goarch and pkgsite when they are given, and wraps each failure in a UsageError that names the flag.
```

判定の理由：DryRun と NoLLM の併用を拒み、指定された 6 つのフラグの値を検証して、失敗を Flag 付きの UsageError で返している。

## ブロック 6：正しい

```text
loadSettings reads the config file and warns about problems in it. It lets the goos, goarch and pkgsite flags override it, and resolves call graph mode, concurrency and usage limit through pick. pick returns the flag value, else the config value, else the default, and treats a zero config value as unset. The settings lang method returns the language for fixed page text.
```

判定の理由：loadSettings の警告と上書き、pick の優先順位とゼロ値の扱い、lang の役割がいずれもコードと一致する。

## ブロック 7：正しい

```text
loadUnits loads the component, feature and domain registries. Errors such as reserved slugs are reported as usage errors before analysis starts.
```

判定の理由：loadUnits は 3 つの一覧を読み、エラーを UsageError で返す。Generate では analyze の前に呼ばれる。

## ブロック 8：正しい

```text
assemble builds the render site from analysis facts alone. It decides which files and databases get their own pages, using the layout recorded in pages.yaml. Under Frozen it keeps the recorded layout and only warns about newly qualifying items. If WithCoverage is set it measures coverage. pageLayout holds the decision and saves it to the repo.
```

判定の理由：assemble は記録を使ってファイルとデータベースのページの分け方を決め、Frozen では記録にないものを警告だけにし、WithCoverage ならカバレッジを測る。pageLayout.save が決定を保存する点も一致する。

## ブロック 9：正しい

```text
splitReference decides whether the feature reference is split by module and logs the pages whose URL changed. Under Frozen it warns and keeps the reference unsplit if no record exists. Otherwise it records the decision.
```

判定の理由：新たにモジュールごとに分けるときは移動したページをログに出し、Frozen で記録がなければ警告して分けない。Frozen でなければ SaveSplitReference で記録するので記述と一致する。

## ブロック 10：正しい

```text
coverage runs go test with a coverprofile for each module and returns statement coverage per package. It warns and returns nothing if the analysis target differs from the host OS and architecture, or if a test run fails.
```

判定の理由：coverage はモジュールごとに tests.RunCoverage を呼び、パッケージごとの文単位の値を返す。GOOS/GOARCH が実行環境と違うときや失敗したときは警告して nil を返す。

## ブロック 11：正しい

```text
releaseTargetWarnings compares the GOOS and GOARCH lists in release automation configs against the build configuration used for analysis. It warns when the analysis configuration is not among them, because files for those targets may be excluded.
```

判定の理由：releaseTargetWarnings は設定の GOOS と GOARCH の一覧に解析の値が含まれないときに警告を返し、対象のファイルが除外されうることも文言にある。

