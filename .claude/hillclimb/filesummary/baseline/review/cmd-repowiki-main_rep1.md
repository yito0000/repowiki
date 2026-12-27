# cmd-repowiki-main（2 回目）

ソース：[cmd/repowiki/main.go](../../../../../cmd/repowiki/main.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
This file is the entry point of the repowiki command-line tool, which generates a wiki from a repository. It dispatches the subcommands generate, check, html, and version, and turns pipeline results into process exit codes.
```

判定の理由：パッケージコメント、run の switch、exitFor と runGenerate の終了コード処理がすべて記述と一致する。

## ブロック 2：正しい

```text
The main function calls run with the process arguments and standard streams, and exits with the returned code. The run function prints usage and returns the usage code when no command is given or the command is unknown. It also handles help flags and the version output.
```

判定の理由：main は run の戻り値で os.Exit し、run は引数なしと未知のコマンドで usage を出して exitUsage を返す。help と version の処理も記述どおり。

## ブロック 3：正しい

```text
The version string can be overridden at link time for release binaries. If it is empty, init reads the embedded build info, and buildVersion returns the main module version, or devel when the version is missing or is a development build.
```

判定の理由：version が空のときだけ init がビルド情報を読み、buildVersion は版が空か (devel) なら devel を、それ以外は本体モジュールの版を返す。

## ブロック 4：正しい

```text
Exit codes are 0 for success, 1 for error, 2 for usage mistakes, 3 when a usage limit stopped the run without writing pages, and 4 when some LLM calls failed but pages were still written. Failed parts are retried on the next run.
```

判定の理由：終了コードの定数 0〜4 の値と意味、失敗した部分を次の実行で呼び直すことは、定数とそのコメントに一致する。

## ブロック 5：正しい

```text
The parseGenerate function defines the generate flags, such as out, no-llm, dry-run, goos, goarch, pkgsite, concurrency, user-settings, usage-limit, allow-credits, callgraph, frozen, and with-coverage. It accepts flags before or after positional arguments by parsing repeatedly. It records which flags were explicitly set in the generateFlags struct.
```

判定の理由：列挙されたフラグはすべて定義されており、ループで繰り返し Parse して位置引数の前後のフラグを受け付け、fs.Visit で明示されたフラグを set に記録する。

## ブロック 6：正しい

```text
The runGenerate function requires exactly one repository path and the out flag. It builds a pipeline request and passes optional settings (goos, goarch, pkgsite, callgraph, concurrency, usage-limit) only when the user set them, so pipeline defaults apply otherwise. It then calls the pipeline, reports the number of pages written, and returns the partial code if the result was partial.
```

判定の理由：位置引数が1つであることと out を必須とし、6つの設定は f.set にあるときだけポインタで渡す。ページ数の出力と Partial 時の exitPartial も記述どおり。

## ブロック 7：正しい

```text
The exitFor function maps pipeline errors to exit codes. Usage-limit errors give code 3 and LLM-failure errors give code 1, both without extra output because the reason was already reported as a warning. Usage errors print a message and give code 2, and any other error prints a message and gives code 1.
```

判定の理由：exitFor の各分岐は、ErrUsageLimit が 3、ErrLLMFailed が 1 で出力なし、UsageError が 2、その他が 1 でメッセージありとなっており、記述と一致する。

## ブロック 8：正しい

```text
The warnTo function returns a callback that writes warnings to stderr with a repowiki warning prefix. The newClient hook is a package variable that tests can replace with a fake LLM client. When it is nil, the pipeline calls Claude Code.
```

判定の理由：warnTo は "repowiki: warning: " を付けて stderr に書く関数を返す。newClient がテストで差し替え可能で、nil なら Claude Code を呼ぶこともコメントに書かれている。

## ブロック 9：正しい

```text
The check and html subcommands are implemented in separate files of the package, runCheck and runHTML, and are only dispatched from run.
```

判定の理由：宣言一覧で runCheck は check.go、runHTML は html.go にあり、このファイルでは run の switch から呼び出されるだけである。

