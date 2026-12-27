# pipeline-generate（2 回目）

ソース：[internal/pipeline/generate.go](../../../../../internal/pipeline/generate.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 12 ブロック

## ブロック 10：重い矛盾

```text
splitReference decides whether to split the feature reference by module and records the choice unless frozen. When a split is first introduced, it logs the feature page URLs that moved, as listed by referenceMoves. Under frozen with no recorded split, it warns and keeps the reference unsplit.
```

判定の理由：「frozen で分割の記録がなければ警告する」は誤り。警告は DecideSplit がモジュール別の分割を選んだとき（split.ByModule が真）だけ出るので、分割の条件を満たさない通常のリポジトリでは、frozen で記録がなくても警告は出ない。

```go
	if split.ByModule && !recorded {
		if req.Frozen {
```

## ブロック 1：正しい

```text
This file implements the generate command of the pipeline. It validates the request, layers command-line flags over the repository configuration, analyzes the repository, assembles the wiki pages, optionally enriches them with LLM output, and writes the result to the output directory.
```

判定の理由：検証、設定の重ね合わせ、解析、組み立て、LLM による補強、書き出しの流れは Generate のコードと一致する。

## ブロック 2：正しい

```text
GenerateRequest is the input of generate: the repository and output paths as the user gave them, mode switches, optional overrides, the tool version, an optional LLM client factory, and progress and warning callbacks. A nil override means the configuration file value is used, or else the default. A nil client factory means Claude Code is run as a subprocess.
```

判定の理由：GenerateRequest のフィールドとコメント、および pick の動作と一致する。

## ブロック 3：正しい

```text
GenerateResult reports whether the run was a dry run, how many pages were written, and whether the result is partial. Partial means some LLM calls failed but the pages were still written, and the failed parts are retried on the next run. The evidence and diagram JSON files are not counted as pages.
```

判定の理由：GenerateResult の各フィールドの説明と、len(files) - 2 でページを数える処理に一致する。

## ブロック 4：正しい

```text
Validate rejects combining dry-run with no-LLM, and checks each supplied concurrency, usage limit, call graph, GOOS, GOARCH and pkgsite value with the config package validators. Failures are returned as UsageError, naming the flag for invalid values.
```

判定の理由：Validate は dry-run と no-LLM の併用を拒み、指定された各値を config の検証関数で確かめ、フラグ名付きの UsageError を返す。

## ブロック 5：正しい

```text
loadSettings reads the repository configuration, forwards its warnings, and applies the GOOS, GOARCH and pkgsite flags over it. For call graph mode, concurrency and usage limit, pick takes the flag first, then a non-zero file value, then the default. The language of fixed page text follows the LLM body language, including its default.
```

判定の理由：loadSettings と pick の優先順位、および既定値を入れた s.llm.Language を使う lang の動作と一致する。

## ブロック 6：正しい

```text
loadUnits reads the component, feature and domain lists that the LLM grouped earlier. It runs only when the LLM is enabled and happens before analysis, so errors such as a reserved slug stop the run early.
```

判定の理由：loadUnits は NoLLM でないときだけ analyze の前に呼ばれ、誤りがあれば UsageError で止まる。

## ブロック 7：正しい

```text
Generate analyzes the repository and warns about release target mismatches. A dry run returns right after estimating LLM calls, before pages are assembled, lists are saved, coverage is run or the workspace directory is created.
```

判定の理由：解析と警告の後、DryRun なら estimateLLM の結果とともに assemble より前に戻るため、記述どおりである。

## ブロック 8：正しい

```text
With the LLM enabled, Generate summarizes the repository, decides the reference split, saves the page layout unless frozen, and writes the product overview last, after all other summaries and pages are settled. A failed overview or summary marks the result partial. The site is then built and written whether or not the LLM was used.
```

判定の理由：summarizeRepo、splitReference、layout.save、describeOverview の順序、partial の設定、共通の Build と Write はコードと一致する。

## ブロック 9：正しい

```text
assemble prepares the site from analysis facts alone. It decides which files and databases get their own pages from the thresholds and the recorded layout, and measures coverage when requested. Under frozen, newly qualifying files and databases only produce warnings and are not split out. Sequence diagrams are drawn even without the LLM.
```

判定の理由：しきい値と記録による分け方の決定、frozen 時の警告、カバレッジの測定、--no-llm でもシーケンス図を描く点はコードと一致する。

## ブロック 11：正しい

```text
coverage runs each module's tests with a cover profile and returns statement coverage per package. If the analysis target differs from the host machine, or the tests fail, it warns and omits coverage altogether.
```

判定の理由：coverage はモジュールごとにテストを実行し、環境の不一致やテストの失敗では警告して nil を返すため、記述どおりである。

## ブロック 12：正しい

```text
releaseTargetWarnings warns when the release automation builds for targets that do not include the GOOS or GOARCH used in the analysis. Release settings that list no targets are not judged.
```

判定の理由：GOOS と GOARCH のそれぞれについて、対象が書かれていて解析の値を含まないときだけ警告するため、記述どおりである。

