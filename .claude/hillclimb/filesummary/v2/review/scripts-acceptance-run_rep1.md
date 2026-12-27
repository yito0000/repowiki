# scripts-acceptance-run（2 回目）

ソース：[scripts/acceptance/run.go](../../../../../scripts/acceptance/run.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 11 ブロック

## ブロック 9：重い矛盾

```text
judge compares each test's result with the expected outcome. At the approval commit, a test that passes is reported as a problem. At HEAD, a test that does not pass is reported. A test with no result is reported with an empty status.
```

判定の理由：「結果のないテストは空の状態で報告される」という主張は、HEAD でしか成り立たない。承認の時点（atHead が false）では、実装前でビルドできないなどの理由で結果がないテストは pass でないため条件が偽になり、問題として報告されない。

```go
		if (res[name] == "pass") != atHead {
```

## ブロック 1：正しい

```text
This file checks that tests approved in the commit history behave as the approval workflow requires. It defines the Suite, Change, and RunProblem types, plans which tests to run (Plan), and runs them against the approval commits and HEAD (Verify).
```

判定の理由：Suite、Change、RunProblem の定義と、Plan による計画、Verify による承認時点と HEAD での実行は、いずれもコードのとおりである。

## ブロック 2：正しい

```text
An approved test must fail at the commit where it was approved, so that it was written before the implementation, and it must pass at HEAD. Tests that pin existing behavior are excluded from the failing check.
```

判定の理由：red のテストは承認の時点で落ち、head のテストは HEAD で通ることを求めている。Pinned のコミットのテストは red に入らないので、記述は正しい。

## ブロック 3：正しい

```text
Suite groups the test function names of one approved commit by package directory. Change records the test functions that an approved commit added and removed in each package directory.
```

判定の理由：Suite と Change のフィールドは、パッケージのディレクトリごとにテスト関数名を持つという記述と一致する。

## ブロック 4：正しい

```text
readChanges runs git diff-tree on each approved commit, limited to _test.go files, and passes the patch to changedTests. changedTests reads the patch and collects added and removed Test functions per package. A renamed test appears as a removal plus an addition.
```

判定の理由：readChanges は承認済みコミットだけに _test.go 限定の git diff-tree を実行し、差分を changedTests に渡す。名前の変更は削除と追加として現れる。

## ブロック 5：正しい

```text
Plan walks the approved changes in commit order and tracks which tests are still alive per package. A test added and removed in the same commit is treated as a move and is not required to fail. A test that replaces an earlier approved test is also not required to fail, because the implementation already existed when it was re-approved. Pinned commits are never required to fail.
```

判定の理由：Plan は変更を順に処理して alive を更新し、移動したテスト、置き換えたテスト、Pinned のコミットのテストを red に入れない。記述はコードと一致する。

## ブロック 6：正しい

```text
Plan returns two lists. The red list holds suites whose tests must fail at their approval commit. The head list holds, for each approved commit, the tests it added that no later approval removed, and these must pass at HEAD.
```

判定の理由：red は承認の時点で落ちるべきテスト、head は後の承認で消されずに残ったテストをコミットごとにまとめたもので、記述のとおりである。

## ブロック 7：正しい

```text
Verify checks out each red commit into a temporary git worktree and runs its tests there, then removes the worktree. It runs the head tests in the current working directory. Both runs go through goTest and judge.
```

判定の理由：Verify は red を一時的な worktree で、head を作業ディレクトリで走らせ、どちらも goTest と judge を通す。worktree は実行後に削除される。

## ブロック 8：正しい

```text
goTest runs go test with -json for the named tests in one package, anchored as an exact-match regular expression. It ignores the exit code, because failing or unbuildable tests also exit non-zero, and decides outcomes only from the parsed output. results keeps the last pass, fail, or skip action for each top-level test and ignores subtests.
```

判定の理由：goTest は ^(...)$ の正規表現と -json で走らせ、終了コードのエラーを捨てて出力だけで判定する。results はサブテストを除き、最後の結果を残す。

## ブロック 10：正しい

```text
RunProblem.String formats a problem as the commit hash and subject, followed by a message saying either that the approved test does not pass at HEAD or that it already passes at its approval commit. A missing status is shown as not run.
```

判定の理由：String は短縮したハッシュと件名に続けて、HEAD で通らないか承認の時点で落ちていないかを示す文を出し、空の状態は not run と表示する。

## ブロック 11：正しい

```text
The small helpers set, unionKeys, and sortedKeys turn name lists into sets and return sorted key lists from the maps of test names. Plan and Verify use them to iterate in a stable order.
```

判定の理由：set は名前の一覧を集合にし、unionKeys と sortedKeys は整列したキーを返す。Plan は set と unionKeys を、Verify は sortedKeys を使っている。

