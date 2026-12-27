# pipeline-generate（1 回目）

ソース：[internal/pipeline/generate.go](../../../../../internal/pipeline/generate.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 12 ブロック

## ブロック 1：正しい

```text
This file is the entry point of wiki generation. It validates the request, merges the configuration file with command-line overrides, analyzes the repository, optionally runs the LLM stages, and writes the rendered pages.
```

判定の理由：Generate は検証、設定の重ね合わせ、解析、任意の LLM 工程、ページの書き出しを順に行っており、記述どおりである。

## ブロック 2：正しい

```text
GenerateRequest carries the repository and output paths, mode switches such as NoLLM, DryRun and Frozen, optional overrides where nil means unspecified, an LLM client factory, and logging callbacks. GenerateResult reports whether the run was a dry run, how many pages were written, and whether it was partial because some LLM calls failed. Failed parts are called again on the next run.
```

判定の理由：GenerateRequest と GenerateResult のフィールドとコメントの内容に一致する。失敗した部分を次の実行で呼び直すことも Partial のコメントにある。

## ブロック 3：正しい

```text
Validate rejects the combination of --dry-run and --no-llm, and checks each supplied flag value with the matching config validator. Every failure is returned as a UsageError.
```

判定の理由：--dry-run と --no-llm の併用を拒否し、nil でない各フラグを config の検証関数で確かめ、失敗はすべて UsageError で返している。

## ブロック 4：正しい

```text
Settings are resolved in the order of flag, configuration file, then default, where a zero value in the file means it was not written. The language of fixed page text follows the same default language as the LLM-written body when none is configured.
```

判定の理由：pick はフラグ、設定ファイル、既定値の順に選び、ゼロ値を未記載として扱う。lang は既定値を入れた s.llm.Language を使うため、言語の説明も正しい。

## ブロック 5：正しい

```text
Unless NoLLM is set, the component, feature and domain unit lists are loaded before analysis, so that errors such as a reserved slug stop the run early.
```

判定の理由：NoLLM でないときだけ、analyze より前に loadUnits が components、features、domain を読み、誤りがあれば止める。

## ブロック 6：正しい

```text
A dry run returns right after analysis with only the LLM estimate. Page assembly, saving the lists and pages.yaml, running coverage and creating .repowiki/ all come after that point.
```

判定の理由：DryRun は解析の直後に estimateLLM の結果だけで戻り、assemble、保存、カバレッジの実行はその後にある。

## ブロック 7：正しい

```text
With the LLM enabled, Generate summarizes the repository, decides the reference split, saves the page layout unless Frozen, and then has the product overview written after all other summaries and pages are settled. A failure in either LLM stage marks the result as partial.
```

判定の理由：summarizeRepo、splitReference、layout.save(Frozen 以外)、describeOverview の順で呼ばれる。lo.failed と failed のどちらかが真なら Partial になる。

## ブロック 8：正しい

```text
The reported page count is the number of built files minus two, because .evidence.json and .diagrams.json are not counted as pages.
```

判定の理由：Pages は len(files) - 2 で、.evidence.json と .diagrams.json を除くためとコメントにもある。

## ブロック 9：正しい

```text
assemble builds the render.Site from analysis facts and decides which files and databases get their own pages. Under Frozen, the recorded layout is kept and newly qualifying files or databases only produce warnings. The layout is persisted to .repowiki/pages.yaml by pageLayout.save.
```

判定の理由：assemble は分け方を決めて render.Site を作り、Frozen では記録にないファイルやデータベースを警告だけにする。pages.yaml への記録は pageLayout.save が行う。

## ブロック 10：正しい

```text
splitReference decides whether the feature reference is divided by module and records the decision unless Frozen. When the split is newly applied, it logs the old and new URL of each moved feature page. Under Frozen, a new split is not applied and a warning is issued instead.
```

判定の理由：splitReference は分割を決め、Frozen でなければ保存する。新たに分割するときは移動をログに出し、Frozen では警告して分割を適用しない。

## ブロック 11：正しい

```text
With --with-coverage, coverage runs the tests of each module with go test -coverprofile and returns statement coverage per package. If the analysis build target differs from the host machine, or the tests fail, it warns and omits coverage altogether.
```

判定の理由：coverage はモジュールごとにテストを実行し、パッケージごとの文単位の値を返す。環境の不一致やテストの失敗では、警告して nil を返す。

## ブロック 12：正しい

```text
releaseTargetWarnings warns when the release automation configuration builds for a GOOS or GOARCH set that does not include the one used for analysis. Configurations that list no targets are not judged.
```

判定の理由：GOOS と GOARCH のそれぞれについて、対象の一覧が空でなく解析の値を含まないときだけ警告を加えている。

