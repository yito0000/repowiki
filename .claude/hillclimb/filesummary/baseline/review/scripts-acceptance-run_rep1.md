# scripts-acceptance-run（2 回目）

ソース：[scripts/acceptance/run.go](../../../../../scripts/acceptance/run.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
run.go is the execution half of the acceptance tool. It turns approved commits into plans of Go tests, then runs them to check two things. Tests must fail at the commit that approved them, and they must pass at HEAD.
```

判定の理由：Plan が承認したコミットから走らせるテストを決め、Verify が承認の時点での失敗と HEAD での成功を確かめるので、記述はコードと一致する。

## ブロック 2：正しい

```text
Suite groups the test function names of one approved commit by package directory. Change records the test functions that a commit added and removed in _test.go files, also by package directory.
```

判定の理由：Suite と Change のフィールドはどちらもパッケージのディレクトリごとにテスト関数名を持ち、changedTests は _test.go だけを対象にするので正しい。

## ブロック 3：正しい

```text
RunProblem reports an approved test that did not fail at approval time, or that does not pass at HEAD. Its String method gives a message for each case and prints "not run" when the test produced no status.
```

判定の理由：RunProblem.String は AtHead で二つのメッセージを使い分け、Status が空なら "not run" と表示するので正しい。

## ブロック 4：正しい

```text
changedTests scans the patch text from git diff-tree. It tracks the old and new _test.go file names and collects added and removed Test functions per package directory. A renamed test appears as a removal plus an addition. readChanges calls it for each approved commit and skips commits that are not approved.
```

判定の理由：changedTests は ---/+++ 行で新旧の _test.go を追って足した関数と消した関数を集め、readChanges は Approved でないコミットを飛ばすので正しい。

## ブロック 5：正しい

```text
Plan walks the changes from oldest to newest. It builds a red list of newly added tests that must fail at approval time. Tests from Pinned commits, tests moved between files, and tests that replace an earlier approved test are left out of that list. It also builds a head list of every approved test that no later approval has removed.
```

判定の理由：Plan は Pinned のコミットのテスト、移動したテスト、前に承認したテストの置き換えを red から除き、消されずに残った承認済みテストを head にするので正しい。

## ブロック 6：正しい

```text
Verify checks out each red commit in a temporary git worktree and runs its tests there. It then runs the head tests in the working directory. It removes each worktree afterwards and collects the problems it finds.
```

判定の理由：Verify は red のコミットごとに一時的な worktree を作ってテストを走らせてから削除し、その後 head のテストを作業ディレクトリで走らせるので正しい。

## ブロック 7：正しい

```text
goTest runs go test with -json for the chosen tests in one package. It ignores the exit code, because a failure or a build error also exits non-zero. results reduces the JSON output to the last pass, fail or skip status of each top-level test. judge flags a test that passed at approval time or did not pass at HEAD.
```

判定の理由：goTest は cmd.Output のエラーを捨て、results はトップレベルのテストの最後の結果を残し、judge は承認の時点で pass のものと HEAD で pass でないものを問題にするので正しい。

