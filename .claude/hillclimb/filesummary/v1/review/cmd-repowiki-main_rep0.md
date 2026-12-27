# cmd-repowiki-main（1 回目）

ソース：[cmd/repowiki/main.go](../../../../../cmd/repowiki/main.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 8 ブロック

## ブロック 1：正しい

```text
This file is the entry point of the repowiki command, which generates a wiki from a repository. It dispatches subcommands, parses the flags of generate, calls the pipeline, and turns the outcome into a process exit code.
```

判定の理由：main と run によるサブコマンドの振り分け、parseGenerate、pipeline.Generate の呼び出し、終了コードへの変換はいずれもコードで確認できる。

## ブロック 2：正しい

```text
run dispatches to generate, check, html, version and help. With no arguments or an unknown command, it writes the usage text to stderr and returns the usage exit code. main passes its result to os.Exit.
```

判定の理由：run の switch は記述どおりのコマンドを振り分け、引数なしと未知のコマンドでは usage を stderr に書いて exitUsage を返す。main はその結果を os.Exit に渡す。

## ブロック 3：正しい

```text
The version string appears in .evidence.json and in the --version output. Release binaries override it with -ldflags. If it is empty, init takes the main module version from the embedded build information, and buildVersion falls back to devel when no version is recorded.
```

判定の理由：version のコメント、init、buildVersion の内容と一致する。版の記録がなければ devel を返す。

## ブロック 4：正しい

```text
parseGenerate accepts flags both before and after positional arguments by parsing repeatedly and collecting each positional argument. It also records which flags were explicitly set, in the set field of generateFlags.
```

判定の理由：ループで fs.Parse を繰り返して位置引数を一つずつ集め、fs.Visit で明示されたフラグを set に記録している。

## ブロック 5：正しい

```text
runGenerate requires exactly one repository path and a non-empty --out. It passes the GOOS, GOARCH, pkgsite, call graph, concurrency and usage limit values to the pipeline request only when the flag was set explicitly.
```

判定の理由：位置引数が 1 個で out が空でないことを確認し、挙げられた 6 つの値は f.set にあるときだけ req に設定している。

## ブロック 6：正しい

```text
The exit codes are 0 for success, 1 for an error and 2 for a usage error. Code 3 means the run stopped at the usage limit and no pages were written. Code 4 means some LLM calls failed but pages were written, and the failed parts are called again on the next run.
```

判定の理由：終了コードの定数とそのコメントの説明に一致する。

## ブロック 7：正しい

```text
exitFor maps pipeline errors to exit codes. For the usage limit and LLM failure errors it prints nothing more, because the reason has already been reported as a warning. Other errors are written to stderr with the command name.
```

判定の理由：exitFor は ErrUsageLimit と ErrLLMFailed では何も書かずにコードを返し、その他のエラーはコマンド名付きで stderr に書く。

## ブロック 8：正しい

```text
The package variable newClient creates the LLM client passed to the pipeline. When it is nil, the pipeline calls Claude Code, and tests replace it with a fake client.
```

判定の理由：newClient の宣言とコメント、および req.NewClient への受け渡しと一致する。

