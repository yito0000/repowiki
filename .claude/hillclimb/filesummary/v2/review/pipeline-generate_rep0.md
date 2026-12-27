# pipeline-generate（1 回目）

ソース：[internal/pipeline/generate.go](../../../../../internal/pipeline/generate.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 2・細かい矛盾 0・確かめられない 0・全 15 ブロック

## ブロック 10：重い矛盾

```text
assemble decides which packages and databases get their own pages, using the recorded layout from .repowiki/pages.yaml. In frozen mode it keeps only the recorded file pages and warns about files that now exceed the threshold but were not recorded.
```

判定の理由：「どのパッケージが独自のページを持つかを決める」が誤りで、実際に決めるのはどのファイルをパッケージのページから分けるかである。通常の実行で常に成り立たない。

```go
	filePages := render.DecideFilePages(an.Graph, recorded, s.llm.FilePageLines, s.llm.FilePageDecls)
```

## ブロック 12：重い矛盾

```text
splitReference decides whether the feature reference is split by module, using the recorded setting. When frozen, it does not split and warns; otherwise it logs the moved feature pages and saves the choice unless the run is frozen.
```

判定の理由：「frozen なら分割せず警告する」が誤り。分割をやめて警告するのは、分割の条件を満たすのに記録がないときだけである。pages.yaml に split_reference が記録済みで --frozen を付けた場合は、警告せずに分割の決定をそのまま使う。

```go
	if split.ByModule && !recorded {
		if req.Frozen {
```

## ブロック 1：正しい

```text
Generate analyzes a Go repository and writes its wiki. Its doc comment says it runs stages 1 to 10 in order, from analysis through LLM summarization to the product overview.
```

判定の理由：Generate は解析、要約、プロダクト概要の順に処理して wiki を書き出し、doc コメントにも工程 1 から 10 を順に呼ぶとある。

## ブロック 2：正しい

```text
GenerateRequest carries the command-line options for a run, such as paths, dry-run, no-llm, and frozen flags. Optional overrides are pointers, so nil means the flag was not given and the config file or default applies.
```

判定の理由：GenerateRequest のフィールドと、nil は指定なしで設定ファイルの値か既定値を使うというコメントに一致する。

## ブロック 3：正しい

```text
GenerateResult reports whether the run was a dry run, how many pages were written, and whether some LLM calls failed. The partial flag means the pages were written and failed parts will be retried on the next run.
```

判定の理由：DryRun、Pages、Partial の各フィールドとそのコメントの内容に一致する。

## ブロック 4：正しい

```text
Validate rejects combining dry-run with no-llm and checks each provided numeric and string option against its config validator. Failures are returned as UsageError so the caller can report them as usage mistakes.
```

判定の理由：DryRun と NoLLM の併用を拒み、指定された数値と文字列の値を config の検証関数で確かめ、失敗は UsageError で返している。

## ブロック 5：正しい

```text
loadSettings reads .repowiki/config.yaml, applies the GOOS, GOARCH, and pkgsite flags over it, and resolves call graph mode, concurrency, and usage limit. It uses pick so that flag values win over file values, and file values win over defaults.
```

判定の理由：設定を読んで GOOS、GOARCH、Pkgsite を重ね、残りの三つを pick でフラグ、ファイル、既定値の順に決めている。

## ブロック 6：正しい

```text
pick returns the flag value if set, otherwise the file value if it is not the zero value, otherwise the default. The doc comment notes that a zero value in the config file means the setting was not written.
```

判定の理由：pick の switch 文と doc コメントの内容に一致する。

## ブロック 7：正しい

```text
settings.lang chooses the language for fixed page text and the .repowiki/ listings. If the config has no language, it falls back to the same default language used for LLM-generated text.
```

判定の理由：既定値を入れた s.llm.Language から言語を決めており、コメントにも LLM の本文と同じ既定の言語にするとある。

## ブロック 8：正しい

```text
loadUnits reads the component, feature, and domain registries that the LLM step grouped into units. It stops before analysis on errors such as reserved slugs, so the user sees the mistake early.
```

判定の理由：components、features、domain の一覧を読み、誤りがあれば UsageError を返す。Generate では analyze より前に呼ばれる。

## ブロック 9：正しい

```text
In dry-run mode, Generate returns right after analysis and the LLM cost estimate. It skips page assembly, saving the page layout, running coverage, and creating the output directory.
```

判定の理由：DryRun では解析の後に estimateLLM の結果を返して戻り、ページの組み立て、保存、カバレッジの実行、出力の書き出しはすべてその後にある。

## ブロック 11：正しい

```text
pageLayout holds the decisions about file pages and split database pages. save writes them to .repowiki/pages.yaml, and Generate calls it only when the run is not frozen.
```

判定の理由：pageLayout は filePages と splitDB を持ち、save は両方を保存する。Generate での呼び出しは !req.Frozen の条件の中にある。

## ブロック 13：正しい

```text
referenceMoves lists each feature page whose URL changes when the reference is split by module, written as the old path and the new path. It returns nothing when the reference is not split.
```

判定の理由：分割時に各機能のページを「前 -> 後」の形で返し、split.ByModule が偽なら nil を返す。doc コメントの内容にも一致する。

## ブロック 14：正しい

```text
coverage runs go test with a coverage profile for each module when --with-coverage is set and returns statement coverage per package. If the analysis target differs from the host OS or architecture, or any test run fails, it warns and returns no coverage.
```

判定の理由：モジュールごとに RunCoverage を実行し、GOOS か GOARCH が実行環境と違うとき、またはどれかの実行が失敗したときは警告して nil を返す。

## ブロック 15：正しい

```text
releaseTargetWarnings compares the build targets in release automation config with the GOOS and GOARCH used for analysis. It warns when the analysis target is missing from those targets, since some files may be excluded, and skips configs that list no targets.
```

判定の理由：GOOS と GOARCH をそれぞれ対象の一覧と比べ、含まれなければ警告を加える。一覧が空なら判定しない。

