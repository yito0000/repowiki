# scripts-acceptance-run（1 回目）

ソース：[scripts/acceptance/run.go](../../../../../scripts/acceptance/run.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 11 ブロック

## ブロック 1：正しい

```text
run.go checks approved commits in the acceptance script. It finds the test functions each approved commit added or removed, runs them at the approval commit and at HEAD, and reports tests whose results contradict the approval.
```

判定の理由：readChanges、Plan、Verify、judge の流れと一致する。承認時点と HEAD でテストを走らせ、期待と異なる結果を報告する。

## ブロック 2：正しい

```text
Suite groups the tests of one approved commit by package directory. RunProblem records an approved test that either passed at approval time or did not pass at HEAD.
```

判定の理由：Suite の Tests はディレクトリごとのテスト名であり、judge は承認時点で pass、または HEAD で pass 以外の場合に RunProblem を作る。

## ブロック 3：正しい

```text
Change holds, for one approved commit, the test functions added and removed in _test.go files, keyed by package directory. readChanges builds these from each approved commit's diff.
```

判定の理由：Change のフィールドと、readChanges が承認済みコミットごとに diff-tree の差分から組み立てる処理に一致する。

## ブロック 4：正しい

```text
changedTests parses a git diff-tree patch and collects Test functions added or removed in _test.go files. A renamed test shows up as a removal plus an addition.
```

判定の理由：changedTests は _test.go の差分から Test 関数の追加行と削除行を集めるので、名前の変更は削除と追加として現れる。

## ブロック 5：正しい

```text
Plan selects the red set: tests newly added by an approved commit that must fail at that commit. It excludes tests from Pinned commits, which lock in existing behavior and should pass at approval, and it excludes replacements, such as a test moved between files or renamed when a test is re-approved.
```

判定の理由：Plan は Pinned のコミット、同じ名前を消して足したもの、承認済みテストを消したパッケージへの追加を red から除いており、記述と一致する。

## ブロック 6：正しい

```text
Plan also builds the head set: for each approved commit, the tests it approved that no later approval removed. These must pass at HEAD.
```

判定の理由：head は alive に残ったテストを承認したコミットごとにまとめたもので、後の承認で消されたテストは含まれない。

## ブロック 7：正しい

```text
Verify runs red tests in a temporary git worktree checked out at the approval commit, and runs head tests in the working directory. It removes the worktree afterward and returns the problems found, or an error if git fails.
```

判定の理由：Verify は red を一時的な worktree で、head を作業ディレクトリで走らせ、worktree を削除し、git の失敗時はエラーを返す。

## ブロック 8：正しい

```text
goTest runs the named tests of one package with go test -json and parses the results. It ignores the exit code, because failing or unbuildable tests also exit non-zero, so the outcome comes only from the output.
```

判定の理由：goTest は go test -json を実行し、cmd.Output のエラーを捨てて、出力を results で解析した結果だけを返す。

## ブロック 9：正しい

```text
results reads go test -json output and keeps the last pass, fail, or skip action for each top-level test, ignoring subtests. judge compares those results with the expected outcome and creates a RunProblem for each mismatch.
```

判定の理由：results は名前に「/」を含むサブテストを飛ばして最後の pass/fail/skip を残し、judge は期待と異なるものごとに RunProblem を作る。

## ブロック 10：正しい

```text
RunProblem.String formats a problem with the commit hash and subject, the package, and the test. It states whether the test passed at approval or failed at HEAD, and shows "not run" when no status was reported.
```

判定の理由：String は短縮したハッシュ、件名、パッケージ、テスト名、状態を出力し、Status が空なら「not run」と表示する。

## ブロック 11：正しい

```text
The small helpers set, unionKeys, and sortedKeys build a set from names and produce sorted key lists from maps of test names. Plan and Verify rely on them for deterministic ordering.
```

判定の理由：set は集合を作り、unionKeys と sortedKeys は整列済みのキーを返す。Plan は unionKeys を、Verify は sortedKeys を順序の固定に使っている。

