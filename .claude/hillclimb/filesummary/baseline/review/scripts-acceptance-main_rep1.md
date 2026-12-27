# scripts-acceptance-main（2 回目）

ソース：[scripts/acceptance/main.go](../../../../../scripts/acceptance/main.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
This file is the command-line entry point of the acceptance checker. It verifies that acceptance tests approved in earlier commits are not changed by later commits, and that newly approved tests fail at approval time and pass at HEAD.
```

判定の理由：main が Check と Verify を呼び、冒頭コメントにも、承認済みテストの変更の検査と、承認時点で落ちて HEAD で通ることの検査が書かれている。

## ブロック 2：正しい

```text
Approval is recorded with the commit trailer Acceptance-Approved. A second trailer, Acceptance-Pinned, approves tests that freeze current behavior. Pinned tests need not fail at approval, and their files stay frozen across PRs, even for approvals made before the base.
```

判定の理由：2 つの trailer の役割、Pinned は承認時点で落ちなくてよいこと、base より前の承認でも凍結が続くことは、冒頭コメントと readPinned の処理に合う。

## ブロック 3：正しい

```text
main parses the -base flag (default main) and rejects positional arguments. It reads the commits since base and the pinned commits from history. It runs Check on the pinned and regular commits together, then runs Plan and Verify on the changes. It prints all problems through report. The exit code is 0 for no problems, 1 for problems, and 2 when the check cannot run.
```

判定の理由：-base の既定値、位置引数の拒否、Check、Plan、Verify、report の順序、終了コード 0/1/2 は、いずれも main のコードどおりである。

## ブロック 4：正しい

```text
report prints each problem, then a summary line with the counts of commits, approved commits and problems. It returns 1 if any problem exists and 0 otherwise. It accepts fmt.Stringer values so static-check problems and run problems can be reported together.
```

判定の理由：report は各問題を出力し、続けてコミット数、承認数、問題数の要約行を出す。問題があれば 1、なければ 0 を返し、引数は []fmt.Stringer である。

## ブロック 5：正しい

```text
readCommits returns the non-merge commits from base to HEAD, oldest first. readPinned returns the pinned commits in the history up to base. It narrows their Files to test files, because those commits only start the freeze and are not themselves checked.
```

判定の理由：readCommits は --reverse と --no-merges で base..HEAD を古い順に返す。readPinned は base までの Pinned コミットを返し、Files を isTest で絞る。理由の説明もコメントと合う。

## ブロック 6：正しい

```text
logCommits runs git log with a custom NUL- and record-separator-delimited format that includes the hash, subject and both trailers. It builds Commit values, treating a pinned commit as also approved. It filters them with keep and fills in the touched files using git diff-tree. It returns an error if a record cannot be parsed, for example when the subject contains control characters.
```

判定の理由：NUL と 0x1e で区切る書式、Pinned を Approved としても扱うこと、keep での選別、diff-tree によるファイル取得、フィールド数が 4 でないときのエラーは、いずれもコードどおりである。

## ブロック 7：正しい

```text
git is a thin wrapper around the git executable that returns its standard output. On failure it returns an error carrying the command line and, when available, the stderr text.
```

判定の理由：git は標準出力を文字列で返す。失敗時のエラーにはコマンドの引数が入り、ExitError の場合は stderr も含まれる。

