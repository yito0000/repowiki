# scripts-acceptance-main（1 回目）

ソース：[scripts/acceptance/main.go](../../../../../scripts/acceptance/main.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
This file is the entry point of the acceptance command. It checks that acceptance tests approved by a human reviewer are not changed by later commits. It also checks that approved tests fail at the approval commit and pass at HEAD.
```

判定の理由：パッケージコメントと main の処理(Check、続いて Plan と Verify)に合致する。置き換えや Pinned の例外を省いているが、概要として誤りではない。

## ブロック 2：正しい

```text
Approval is recorded with the commit trailer Acceptance-Approved. A second trailer, Acceptance-Pinned, approves tests that lock in current behavior. Pinned commits need not fail at approval, and their files stay frozen across PRs, including commits before the base.
```

判定の理由：2つの trailer の意味、Pinned は承認時点で落ちなくてよいこと、base より前の承認でも凍結が続くことは、コメントと readPinned の処理に合致する。

## ブロック 3：正しい

```text
main parses the -base flag (default main) and rejects positional arguments. It reads the commits and the pinned history, runs Check on pinned plus current commits, then builds changes and runs Plan and Verify. It collects all problems and exits with the code from report. Any execution error exits with 2.
```

判定の理由：-base の既定値 main、位置引数の拒否、readCommits・readPinned・Check・readChanges・Plan・Verify の順序、エラー時の終了コード 2 は、いずれも main のコードどおりである。

## ブロック 4：正しい

```text
report prints each problem, then a summary line with the counts of commits, approved commits and problems. It returns 1 if any problem exists and 0 otherwise.
```

判定の理由：report は各問題を出力した後、コミット数・承認数・問題数の要約行を出し、問題があれば 1、なければ 0 を返す。

## ブロック 5：正しい

```text
readCommits returns the non-merge commits from base to HEAD, oldest first. readPinned returns the commits in history up to base that carry the pinned trailer. It narrows their Files to test files, because they only serve to start the freeze.
```

判定の理由：readCommits は --reverse と base..HEAD を --no-merges 付きの logCommits に渡し、readPinned は Pinned のコミットだけを選んで Files を isTest で絞るので、記述どおりである。

## ブロック 6：正しい

```text
logCommits runs git log with a custom format that uses NUL and record-separator bytes. It extracts the hash, subject and both trailers, and fails if a record has an unexpected field count. A pinned commit is also treated as approved. For each commit that keep accepts, it fills Files from git diff-tree.
```

判定の理由：NUL と 0x1e で区切る書式、フィールド数が 4 でないときのエラー、Pinned を Approved とも扱うこと、keep が真のコミットだけ diff-tree で Files を埋めることは、コードと一致する。

## ブロック 7：正しい

```text
git is a thin wrapper around exec.Command that returns stdout. On failure it wraps the error with the command line and, for exit errors, the stderr text.
```

判定の理由：git は exec.Command の Output で標準出力を返し、失敗時はコマンド行を付けてエラーを包み、ExitError なら stderr も加える。

