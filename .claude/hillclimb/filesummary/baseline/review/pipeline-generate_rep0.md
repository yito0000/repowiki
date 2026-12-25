# pipeline-generate（1 回目）

ソース：[internal/pipeline/generate.go](../../../../../internal/pipeline/generate.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 10 ブロック

## ブロック 1：正しい

```text
This file defines the entry point of the generate command. Generate analyzes the repository, optionally runs the LLM stages, and writes the wiki pages to the output directory. It also holds the request and result types and the logic for settings, units, and page layout.
```

判定の理由：Generate が解析、任意の LLM 工程、ページの書き出しを行い、要求・結果の型や settings、units、pageLayout もこのファイルにあるため、記述どおりである。

## ブロック 2：正しい

```text
Generate runs in order: validate the request, resolve absolute paths, check that the repository is a directory, load settings, and load units unless NoLLM is set. It then analyzes the repository and warns about release targets that don't match the build configuration. A dry run returns after the LLM estimate and writes nothing. Otherwise it assembles the site, runs the LLM stages (summaries, grouping, reference split, overview), builds the files, and writes them.
```

判定の理由：検証、絶対パス化、ディレクトリ確認、設定、単位の読み込み、解析、警告、dry-run の戻り、組み立て、LLM 工程、書き出しの順はコードと一致する。

## ブロック 3：正しい

```text
GenerateRequest carries the repository and output paths, mode flags (NoLLM, DryRun, Frozen, WithCoverage, UserSettings, AllowCredits), and optional pointer overrides for GOOS, GOARCH, pkgsite, call graph, concurrency and usage limit. A nil override means the config file value or the default applies. It also carries the version string, an optional LLM client factory, and log and warn callbacks.
```

判定の理由：GenerateRequest のフィールドと、nil なら設定ファイルの値か既定値を使うという説明はコードと一致する。

## ブロック 4：正しい

```text
GenerateResult reports whether the run was a dry run, how many pages were written, and whether the result is partial. Partial means some LLM calls failed but the pages were still written, and the failed parts are retried on the next run. The page count excludes .evidence.json and .diagrams.json, which is why Generate subtracts two from the file count.
```

判定の理由：DryRun、Pages、Partial の意味と、len(files) - 2 で 2 つの JSON を除く点はコードと一致する。

## ブロック 5：正しい

```text
Validate rejects the combination of dry-run and no-llm. It also checks the concurrency, usage-limit, callgraph, goos, goarch and pkgsite values with the config validators. Failures are returned as a UsageError that names the flag.
```

判定の理由：dry-run と no-llm の併用の拒否と 6 つの値の検証はコードどおりで、失敗は UsageError になる。併用の場合は Flag は空だが、メッセージに両フラグの名前が入る。

## ブロック 6：正しい

```text
loadSettings reads the config file, forwards its warnings, and overlays command-line values for GOOS, GOARCH and pkgsite. The generic pick helper chooses the call graph mode, concurrency and usage limit in the order flag, file value, default, treating a zero value in the file as unset. The settings struct also keeps a copy of the config with defaults filled in, and its lang method derives the fixed-text language from it.
```

判定の理由：loadSettings の上書き、pick の優先順とゼロ値の扱い、既定値入りの llm から言語を決める lang は、いずれもコードと一致する。

## ブロック 7：正しい

```text
The units struct holds the component, feature and domain registries that the LLM grouped. loadUnits reads them before analysis, so mistakes such as a reserved slug stop the run early as usage errors.
```

判定の理由：units は 3 つの一覧を持ち、loadUnits は解析の前に呼ばれ、誤りを UsageError で返すため、記述どおりである。

## ブロック 8：正しい

```text
assemble prepares the site from analysis facts only. It decides which files and databases get their own pages, using recorded decisions and thresholds. Under Frozen it keeps the recorded layout and only warns about newly qualifying files or databases. It then fills in the render facts and options, and measures coverage when WithCoverage is set. pageLayout holds the decision, and its save method writes it to pages.yaml, which Generate skips under Frozen.
```

判定の理由：記録としきい値による分け方の決定、Frozen での警告、カバレッジの測定、Frozen では save を呼ばない点はコードと一致する。

## ブロック 9：正しい

```text
splitReference decides whether the feature reference is split per module and stores the site's split. Unless Frozen, it records the decision and logs which feature pages moved, using referenceMoves. Under Frozen, a split that was not previously recorded is dropped with a warning.
```

判定の理由：分割の決定と site への格納、Frozen でないときの記録と移動のログ、Frozen で未記録の分割を警告して取り消す点はコードと一致する。

## ブロック 10：正しい

```text
coverage runs go test with a coverage profile for each module and returns statement coverage per package. It warns and returns nothing if the analysis GOOS/GOARCH differs from the host or if a test run fails. releaseTargetWarnings compares the GOOS and GOARCH of release automation targets with the analysis build configuration and warns on a mismatch.
```

判定の理由：coverage は GOOS/GOARCH がホストと違うときやテストの失敗時に警告して nil を返し、releaseTargetWarnings は対象と解析の構成を比べて不一致の警告を返すため、記述どおりである。

