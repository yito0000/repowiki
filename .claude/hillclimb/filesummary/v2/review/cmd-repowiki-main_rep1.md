# cmd-repowiki-main（2 回目）

ソース：[cmd/repowiki/main.go](../../../../../cmd/repowiki/main.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 10 ブロック

## ブロック 1：正しい

```text
This file is the entry point of the repowiki command, which generates a wiki from a repository.
```

判定の理由：パッケージコメントと main 関数のとおり、リポジトリから wiki を生成する repowiki コマンドの入口である。

## ブロック 2：正しい

```text
main passes the process arguments to run and exits with the code it returns. run routes the first argument to generate, check, html, or version, and prints usage for help or for an unknown command.
```

判定の理由：main は os.Args[1:] を run に渡し、その戻り値で os.Exit する。run の振り分けと、help や未知のコマンドでの usage 表示も switch 文と一致する。

## ブロック 3：正しい

```text
The version string is set in init. A release binary can override it at link time with -ldflags; otherwise it comes from the module version in the build info, and buildVersion returns devel when that version is missing or marked as a development build.
```

判定の理由：init は version が空のときだけビルド情報から版を設定し、buildVersion は版が空または (devel) のとき devel を返す。-ldflags での上書きもコメントとコードに合う。

## ブロック 4：正しい

```text
Exit codes are fixed constants: 0 for success, 1 for errors, 2 for usage errors, 3 when the LLM usage limit stopped the run, and 4 for a partial run. A partial run means some LLM calls failed but pages were still written, and the failed parts are retried on the next run.
```

判定の理由：終了コード 0 から 4 の定数と意味は一致し、一部失敗時にページを書き出して次の実行で呼び直すことも exitPartial のコメントにある。

## ブロック 5：正しい

```text
exitFor maps pipeline errors to exit codes. Usage-limit and LLM-failure errors stop with their codes without an extra message, usage errors print a message and return 2, and any other error prints a message and returns 1.
```

判定の理由：exitFor は ErrUsageLimit で 3、ErrLLMFailed で 1 を何も書かずに返し、UsageError はメッセージを書いて 2、その他はメッセージを書いて 1 を返す。

## ブロック 6：正しい

```text
parseGenerate defines the flags of the generate command with the standard flag package. Flags may appear before or after the repository path, and it records which flags the user explicitly set.
```

判定の理由：flag.NewFlagSet でフラグを定義し、ループで位置引数の前後のフラグを解釈し、fs.Visit で明示されたフラグを set に記録している。

## ブロック 7：正しい

```text
runGenerate builds a pipeline.GenerateRequest from the parsed flags. Optional settings such as goos, goarch, pkgsite, callgraph, concurrency, and usage-limit are passed only when the user set them, so the pipeline defaults apply otherwise.
```

判定の理由：挙げられた 6 つの設定は f.set にあるときだけポインタで渡され、指定がなければ nil のままで、値の決定は pipeline 側に任される。

## ブロック 8：正しい

```text
After the pipeline runs, runGenerate returns success without printing a page count in dry-run mode. Otherwise it prints the number of pages written and returns the partial exit code when some LLM calls failed.
```

判定の理由：res.DryRun ならページ数を出さずに exitOK を返し、それ以外はページ数を出力して res.Partial なら exitPartial を返す。

## ブロック 9：正しい

```text
The newClient variable selects the LLM client. When it is nil, the pipeline calls Claude Code; tests replace it with a fake client.
```

判定の理由：newClient のコメントに、nil なら pipeline が Claude Code を呼び、テストでは偽の Client に差し替えるとあり、記述と一致する。

## ブロック 10：正しい

```text
warnTo returns a function that writes warnings to stderr with a repowiki warning prefix. runGenerate uses it as the pipeline's warning sink.
```

判定の理由：warnTo は "repowiki: warning: " を付けて stderr に書く関数を返し、runGenerate はそれを GenerateRequest の Warn に渡している。

