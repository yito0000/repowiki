# cmd-repowiki-main（1 回目）

ソース：[cmd/repowiki/main.go](../../../../../cmd/repowiki/main.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
This file is the entry point of the repowiki command. It dispatches the subcommands generate, check, html and version, and turns the results of the pipeline into process exit codes.
```

判定の理由：run が generate、check、html、version を振り分け、exitFor と runGenerate が pipeline の結果を終了コードに変換しており、記述どおりである。

## ブロック 2：正しい

```text
The command generates a wiki from a repository. The generate command runs the pipeline, while check and html are implemented in other files of the package.
```

判定の理由：runGenerate は pipeline.Generate を呼び、runCheck は check.go、runHTML は html.go に宣言されているため、記述どおりである。

## ブロック 3：正しい

```text
main calls run with the process arguments and standard streams, then exits with the returned code. run prints the usage and returns the usage exit code when no command is given. It also handles version and help forms, and rejects unknown commands with the usage text.
```

判定の理由：main は os.Args[1:] と標準出力・標準エラーを run に渡して戻り値で終了する。引数なし、version、help、不明なコマンドの扱いも記述どおりである。

## ブロック 4：正しい

```text
The version string can be overridden at link time for release binaries. If it is empty, init reads the embedded build info, and buildVersion returns the main module version, or devel when no usable version is recorded.
```

判定の理由：version が空のときだけ init がビルド情報を読み、buildVersion は本体モジュールの版か devel を返すため、記述どおりである。

## ブロック 5：正しい

```text
The exit codes are 0 for success, 1 for error, 2 for usage errors, 3 when a usage limit stopped the run and no pages were written, and 4 when some LLM calls failed but pages were still written. Failed parts are retried on the next run.
```

判定の理由：終了コード 0 から 4 の値と意味、失敗した部分を次の実行で呼び直すことは、定数の定義とコメントに一致する。

## ブロック 6：正しい

```text
parseGenerate defines the flags of generate on its own FlagSet and accepts flags before or after the positional arguments by parsing repeatedly. It records which flags were explicitly set in the generateFlags struct.
```

判定の理由：parseGenerate は専用の FlagSet を使い、ループで繰り返し Parse して位置引数の前後のフラグを受け付け、fs.Visit で明示されたフラグを set に記録している。

## ブロック 7：正しい

```text
runGenerate requires exactly one repository path and the out flag. It builds a pipeline request and sets the optional overrides (goos, goarch, pkgsite, callgraph, concurrency, usage-limit) only when the flag was given. It then runs the pipeline, reports the number of pages written, and returns the partial code if the result is partial. A dry run returns success without a report.
```

判定の理由：位置引数が1つであることと out の必須チェック、6つの任意フラグの条件付き設定、ページ数の表示、Partial 時の exitPartial、DryRun 時にページ数を表示せず exitOK を返すことは、いずれもコードと一致する。

## ブロック 8：正しい

```text
exitFor maps pipeline errors to exit codes. The usage limit and LLM failure errors return their codes silently because a warning has already explained them. Usage errors print the message and return the usage code, and any other error prints the message and returns the error code. A nil error means the run is not done.
```

判定の理由：ErrUsageLimit と ErrLLMFailed は何も書かずにコードを返し、UsageError とその他のエラーはメッセージを書いてそれぞれのコードを返す。nil のとき done は false であり、記述どおりである。

## ブロック 9：正しい

```text
warnTo returns a function that writes warnings to stderr with a repowiki warning prefix. The LLM client factory is a package variable. When it is nil the pipeline calls Claude Code, and tests replace it with a fake client.
```

判定の理由：warnTo は "repowiki: warning: " を付けて stderr に書く関数を返す。newClient がパッケージ変数で、nil なら Claude Code を呼び、テストで差し替えることもコメントに一致する。

