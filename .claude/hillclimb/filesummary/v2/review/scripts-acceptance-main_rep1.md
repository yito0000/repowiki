# scripts-acceptance-main（2 回目）

ソース：[scripts/acceptance/main.go](../../../../../scripts/acceptance/main.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 8 ブロック

## ブロック 4：重い矛盾

```text
Commits with the Acceptance-Pinned trailer freeze the files they touch, even when they were approved before the base. Only pinned history from the base is used for this, and the pinned commits' own problems are not checked.
```

判定の理由：「凍結に使うのは base の履歴の pinned コミットだけで、pinned コミット自身の問題は検査しない」という主張が誤り。main は base の履歴の pinned と base..HEAD の全コミットを合わせて Check に渡し、logCommits は範囲内の Pinned コミットも Approved とするため、PR 内に Acceptance-Pinned のコミットがある通常の場合に、それも凍結と検査の対象になり、この主張は成り立たない。

```go
	for _, p := range Check(append(pinned, commits...)) {
```

## ブロック 1：正しい

```text
This file is the entry point of the acceptance command. It checks that approved acceptance tests are not changed by later commits in the range from the base branch to HEAD.
```

判定の理由：main.go は main 関数を持つ入口で、base..HEAD のコミットを読んで Check に渡しており、パッケージコメントの説明とも一致する。

## ブロック 2：正しい

```text
main reads the commits and pinned history, runs the commit check and the test-run verification, prints the results through report, and exits with the returned code.
```

判定の理由：main は readCommits、readPinned、Check、readChanges、Verify(Plan(...)) の順に実行し、report の戻り値を os.Exit に渡しているので、記述どおりである。

## ブロック 3：正しい

```text
A commit approved with the Acceptance-Approved trailer locks the files it touches, so a later commit that changes them makes the check fail. Re-approving a changed file records a new approval with the same trailer.
```

判定の理由：承認したコミットが触れたファイルを後のコミットが変えると検査が落ち、直したときは同じ trailer で承認し直す、というパッケージコメントの説明と一致し、これに反するコードもない。

## ブロック 5：正しい

```text
readPinned keeps only the pinned commits from the base history and narrows each commit's file list to test files, using isTest.
```

判定の理由：readPinned は c.Pinned が真のコミットだけを base の履歴から取り、isTest で Files をテストのファイルに絞っている。

## ブロック 6：正しい

```text
logCommits runs git log with custom trailer formats, skips merge commits, filters commits with a predicate, and lists each kept commit's changed files with diff-tree. It returns an error when the log output cannot be split into the expected fields.
```

判定の理由：logCommits は trailer の書式と --no-merges を付けて git log を実行し、keep で絞ったコミットごとに diff-tree でファイルを得て、フィールドが 4 個でなければエラーを返す。

## ブロック 7：正しい

```text
readCommits returns the non-merge commits from the base to HEAD, oldest first, and git wraps failing git commands with their arguments and stderr.
```

判定の理由：readCommits は --reverse と base..HEAD を logCommits に渡してマージを除くコミットを古い順に返し、git は失敗したコマンドの引数と stderr をエラーに含める。

## ブロック 8：正しい

```text
report writes each problem and a summary of commits, approved commits, and problems, and returns 1 when there are problems and 0 otherwise. The command exits with 2 when it cannot run.
```

判定の理由：report は各問題と件数の要約を書き、問題があれば 1、なければ 0 を返す。main は引数の誤りや読み取り・実行の失敗のときに 2 で終了する。

