# scripts-acceptance-main（1 回目）

ソース：[scripts/acceptance/main.go](../../../../../scripts/acceptance/main.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 10 ブロック

## ブロック 4：細かい矛盾

```text
The `Acceptance-Pinned` trailer approves tests that fix current behavior, and these need not fail at approval. Files they touch stay frozen even if approved before the base, for commits in any pull request. Tests approved with `Acceptance-Approved` are frozen only within the same pull request.
```

判定の理由：「触れたファイルは base より前に承認したものでも凍結される」とあるが、readPinned は履歴の Pinned コミットの Files をテストのファイルだけに絞るため、テスト以外のファイルは凍結されない。base より前の Pinned コミットがテスト以外のファイルにも触れていた場合にだけ成り立たない。

```go
	for i, c := range commits {
		var tests []string
		for _, f := range c.Files {
			if isTest(f) {
				tests = append(tests, f)
			}
		}
		commits[i].Files = tests
	}
```

## ブロック 1：正しい

```text
The acceptance command checks that later commits have not changed acceptance tests that a human already approved. Its entry point runs both a static check over commit history and a test-execution verification, then reports any problems.
```

判定の理由：main は Check による履歴の検査と Verify によるテスト実行の検証を行い、report で問題を報告しており、記述と一致する。

## ブロック 2：正しい

```text
Acceptance tests are written in a separate commit before the implementation, and a human reviews only that commit. Approval is recorded with the `Acceptance-Approved` trailer. Files touched by an approved commit must not change in later commits unless a human approves the fix again with the same trailer.
```

判定の理由：パッケージコメントにある承認の手順、trailer、凍結と再承認の説明と一致し、反するコードはない。

## ブロック 3：正しい

```text
Test functions added by an approved commit must fail at that commit and pass at HEAD, because a test that already passes is no evidence that it was written before the implementation. In a package where a re-approving commit deletes previously approved tests, the added tests are treated as replacements and are not run at approval time.
```

判定の理由：パッケージコメントにある、承認時点で落ちて HEAD で通るという要件と、置き換えとみなす場合の例外の説明に一致する。

## ブロック 5：正しい

```text
The command examines non-merge commits from `-base` (default `main`) to HEAD, oldest first. It exits with 0 when there are no problems, 1 when there are problems, and 2 when it cannot run.
```

判定の理由：-base の既定値は main で、--no-merges と --reverse で base..HEAD を読み、終了コードも 0、1、2 で記述どおりである。

## ブロック 6：正しい

```text
`main` rejects positional arguments, then passes the pinned history commits followed by the range commits to `Check`. Only the range commits are read into changes, planned and verified, and problems from both stages are reported together.
```

判定の理由：main は NArg() > 0 なら終了し、append(pinned, commits...) を Check に渡し、readChanges には commits だけを渡して、両方の問題をまとめて report に渡す。

## ブロック 7：正しい

```text
`report` prints each problem, then a summary line counting commits, approved commits and problems. It returns 1 if there is any problem and 0 otherwise.
```

判定の理由：report は各問題と、コミット数・承認数・問題数の要約行を出力し、問題があれば 1、なければ 0 を返す。

## ブロック 8：正しい

```text
`readPinned` collects the commits carrying `Acceptance-Pinned` in the history up to the base and narrows their file lists to test files. These history commits serve only to start the freeze, and their own problems are not examined.
```

判定の理由：readPinned は base までの履歴から Pinned のコミットを選び、Files を isTest で絞る。凍結を始めるためだけに使うこともコメントと一致する。

## ブロック 9：正しい

```text
`logCommits` parses `git log` output using NUL and record-separator bytes and fails if a record does not have four fields. A pinned commit also counts as approved. For each commit the caller keeps, it lists the touched files with `git diff-tree`, with rename detection disabled.
```

判定の理由：\x1e と \x00 で分割し、4 項目でなければエラーを返す。pinned なら Approved も真になり、keep したコミットにだけ --no-renames 付きの diff-tree を実行する。

## ブロック 10：正しい

```text
`git` runs a git command and returns its standard output. On failure the error includes the arguments and, when git exits unsuccessfully, its standard error.
```

判定の理由：git は標準出力を返し、失敗時のエラーには引数を含め、ExitError の場合は標準エラー出力も含める。

