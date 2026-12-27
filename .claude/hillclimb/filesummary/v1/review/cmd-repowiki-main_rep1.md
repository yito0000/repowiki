# cmd-repowiki-main（2 回目）

ソース：[cmd/repowiki/main.go](../../../../../cmd/repowiki/main.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 10 ブロック

## ブロック 1：正しい

```text
Entry point of the repowiki command, which generates a wiki from a repository. It dispatches subcommands, parses the flags of generate, and turns pipeline results into exit codes.
```

判定の理由：main と run によるサブコマンドの振り分け、parseGenerate によるフラグ解釈、exitFor と runGenerate による終了コードへの変換が、いずれもコードと一致する。

## ブロック 2：正しい

```text
The run function selects among generate, check, html, version and help based on the first argument. With no arguments or an unknown command, it prints the usage text to stderr and returns the usage exit code. It takes its context, arguments and output writers as parameters, while main only supplies the process values and exits.
```

判定の理由：run は args[0] で分岐し、引数なしと未知のコマンドでは usage を stderr に出して exitUsage を返す。main は context、os.Args、標準出力と標準エラーを渡して os.Exit するだけである。

## ブロック 3：正しい

```text
The version is shown by --version and recorded in .evidence.json. Release binaries override it with -ldflags. If it is empty, it is taken from the build information embedded by go install and similar tools.
```

判定の理由：version 変数のコメントと、空のときだけ debug.ReadBuildInfo から版を取る init の処理に一致する。

## ブロック 4：正しい

```text
buildVersion returns the main module version recorded in the build information. It returns devel when the information is missing, the version is empty, or the version is (devel).
```

判定の理由：info が nil、版が空、版が (devel) のいずれかなら devel を返し、それ以外は info.Main.Version を返すコードと一致する。

## ブロック 5：正しい

```text
parseGenerate accepts flags both before and after positional arguments by parsing repeatedly and collecting each positional argument. It also records which flags were set explicitly in the set field of generateFlags.
```

判定の理由：ループで fs.Parse を繰り返して位置引数を 1 つずつ集め、fs.Visit で明示されたフラグを f.set に記録しており、記述どおりである。

## ブロック 6：正しい

```text
runGenerate requires exactly one repository path and a non-empty --out, then builds a pipeline.GenerateRequest and calls pipeline.Generate. The goos, goarch, pkgsite, callgraph, concurrency and usage-limit values are passed only when the user set them, so the request can distinguish an unset flag from an explicit value.
```

判定の理由：位置引数が 1 つで --out が空でないことを確認し、挙げられた 6 つの値は f.set にあるときだけポインタで渡しており、記述どおりである。

## ブロック 7：正しい

```text
Exit code 3 means the run stopped at the usage limit and no pages were written. Exit code 4 means some LLM calls failed but the pages were written, and the failed parts are called again on the next run. A failure that wrote no pages uses the general error code 1.
```

判定の理由：exitUsageLimit と exitPartial の定数のコメント、および ErrLLMFailed で exitError を返す exitFor の処理に一致する。

## ブロック 8：正しい

```text
exitFor maps a pipeline error to an exit code and reports whether the command should stop. It prints nothing for ErrUsageLimit and ErrLLMFailed, whose reasons were already reported as warnings. A UsageError yields the usage code, and other errors are printed and yield the general error code.
```

判定の理由：ErrUsageLimit と ErrLLMFailed では何も出力せず、UsageError は exitUsage、その他のエラーは出力して exitError を返すコードと一致する。

## ブロック 9：正しい

```text
The newClient variable creates the LLM client. When it is nil, the pipeline calls Claude Code, and tests replace it with a fake client.
```

判定の理由：newClient の宣言とコメント（nil なら pipeline が Claude Code を呼び、テストでは偽の Client に差し替える）に一致する。

## ブロック 10：正しい

```text
warnTo returns a function that writes warnings to stderr with a repowiki warning prefix.
```

判定の理由：warnTo は "repowiki: warning: " を付けて stderr に書く関数を返しており、記述どおりである。

