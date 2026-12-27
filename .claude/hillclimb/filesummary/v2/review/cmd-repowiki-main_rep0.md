# cmd-repowiki-main（1 回目）

ソース：[cmd/repowiki/main.go](../../../../../cmd/repowiki/main.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 7 ブロック

## ブロック 4：細かい矛盾

```text
The generate subcommand parses its flags with the standard flag package, allowing flags before or after the repository path. runGenerate then copies only the flags the user actually set into a pipeline request, so unset options keep the pipeline defaults.
```

判定の理由：「ユーザーが設定したフラグだけをコピーする」は不正確で、f.set を確認するのは goos、goarch、pkgsite、callgraph、concurrency、usage-limit の6つだけである。no-llm や frozen などの真偽値フラグは、未指定の場合でも無条件に false としてコピーされるが、既定値と同じなので意味の理解には影響しない。

```go
		NoLLM: f.noLLM, DryRun: f.dryRun, Frozen: f.frozen, WithCoverage: f.withCoverage,
		UserSettings: f.userSettings, AllowCredits: f.allowCredits,
```

## ブロック 1：正しい

```text
This file is the entry point of the repowiki command. It dispatches the generate, check, html, and version subcommands and maps pipeline results to process exit codes.
```

判定の理由：run が generate、check、html、version を振り分け、exitFor と runGenerate が pipeline の結果を終了コードに変換しており、記述どおりである。

## ブロック 2：正しい

```text
The package doc describes the command as generating a wiki from a repository. The usage text lists the four commands: generate, check, html, and version.
```

判定の理由：パッケージコメントは「リポジトリから wiki を生成する」とあり、usage には generate、check、html、version の4つが並んでいる。

## ブロック 3：正しい

```text
The version string comes from a package variable that release builds override with ldflags. When it is empty, init reads the build info and buildVersion returns the main module version, or devel when none is recorded.
```

判定の理由：version が空のときだけ init がビルド情報を読み、buildVersion が本体モジュールの版か devel を返す。ldflags での上書きもコメントに記されている。

## ブロック 5：正しい

```text
Exit codes: 0 for success, 1 for errors, 2 for usage errors, 3 when the usage limit stopped the run without writing pages, and 4 for a partial run where some LLM calls failed but pages were written.
```

判定の理由：終了コード 0〜4 の意味は定数の定義とコメント、および exitFor と runGenerate の返り値に一致する。

## ブロック 6：正しい

```text
exitFor converts pipeline errors into exit codes. Errors that already reported a warning to the user, such as the usage limit and LLM failures, print nothing more. Usage errors and other errors print a message prefixed with the command name.
```

判定の理由：ErrUsageLimit と ErrLLMFailed では何も出力せず、UsageError とその他のエラーでは「repowiki <cmd>:」を付けて stderr に出力しており、記述どおりである。

## ブロック 7：正しい

```text
The newClient variable lets tests replace the LLM client with a fake. When it is nil, the pipeline calls Claude Code directly. warnTo wraps stderr so that warnings are printed with a repowiki warning prefix.
```

判定の理由：newClient のコメントに、nil なら pipeline が Claude Code を呼び、テストでは偽の Client に差し替えるとある。warnTo も「repowiki: warning:」を付けて stderr に書く。

