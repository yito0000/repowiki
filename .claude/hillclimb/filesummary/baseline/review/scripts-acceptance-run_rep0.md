# scripts-acceptance-run（1 回目）

ソース：[scripts/acceptance/run.go](../../../../../scripts/acceptance/run.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：重い矛盾

```text
This file implements the run-time half of the acceptance check. It takes the approved commits, works out which test functions each one added or removed, and runs them with go test. Tests added by an approval must fail at the approval commit. Approved tests that are still alive must pass at HEAD.
```

判定の理由：「承認で足したテストは承認コミットの時点で落ちなければならない」という主張が誤り。Pinned のコミットが足したテストや、前のテストを置き換えたテスト(移動・名前の変更)では成り立たず、Plan はこれらを red から外すので、承認の時点で通っても問題にならない。

```go
				if !replaced && !c.Commit.Pinned {
					r[dir] = append(r[dir], name)
				}
```

## ブロック 2：正しい

```text
Suite groups the test function names of one approved commit by package directory. Change records the test functions that a commit added and removed in _test.go files, also by package directory.
```

判定の理由：Suite と Change の構造体の定義、および changedTests が _test.go だけを対象にする処理と一致する。

## ブロック 3：正しい

```text
RunProblem reports an approved test that did not fail at approval time, or that does not pass at HEAD. Its String method gives a message for each of the two cases. A test that never ran is shown as not run.
```

判定の理由：String は AtHead で二つの文面を使い分け、Status が空なら "not run" と表示するので、記述どおりである。

## ブロック 4：正しい

```text
readChanges runs git diff-tree on each approved commit, limited to _test.go files, with rename detection off. It passes the patch to changedTests. changedTests scans the diff for added and removed top-level Test functions that take *testing.T, and it maps them to the directory of the file. A renamed test appears as one removal and one addition.
```

判定の理由：readChanges は承認したコミットだけに --no-renames 付きの git diff-tree を *_test.go に限って実行し、changedTests が正規表現で足した関数と消した関数をディレクトリごとに集めるので、記述どおりである。

## ブロック 5：正しい

```text
Plan walks the changes from oldest to newest and keeps a map of tests that are still approved. The red suites hold only tests that a non-pinned commit newly added. Tests that replace an earlier approved test are left out, either by moving between files or by renaming in a package where the same commit removed an approved test. Pinned commits are left out too, because they lock in current behaviour and so should pass at approval time. The head suites hold every approved test that no later approval removed, grouped by the commit that approved it.
```

判定の理由：Plan は alive を更新しながら、Pinned のコミットのテスト、移動したテスト、承認済みテストを消したパッケージに足したテストを red から外し、残った承認済みテストをコミットごとに head にまとめるので、記述どおりである。

## ブロック 6：正しい

```text
Verify checks out each red commit into a temporary git worktree, runs its tests there, and removes the worktree afterwards. It runs the head suites in the working directory. goTest runs go test with -json and an anchored -run pattern, and ignores the exit code. results keeps the last pass, fail or skip for each top-level test. judge turns a mismatch into a RunProblem: a pass at approval time or a non-pass at HEAD.
```

判定の理由：Verify の worktree の作成と削除、作業ディレクトリでの head の実行、goTest の引数と終了コードの無視、results と judge の動作は、いずれもコードと一致する。

## ブロック 7：正しい

```text
The small helpers set, sortedKeys and unionKeys make name sets and give sorted key lists. They keep the planning and verification order stable.
```

判定の理由：set は名前の集合を作り、sortedKeys と unionKeys は整列したキーを返し、Plan と Verify の走査順を安定させるために使われている。

