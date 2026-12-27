# scripts-acceptance-run（2 回目）

ソース：[scripts/acceptance/run.go](../../../../../scripts/acceptance/run.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
This file checks that approved tests really were written before their implementation and that they pass now. It decides which test functions to run from the changes in approved commits, runs them with go test, and reports each test whose result is not the expected one.
```

判定の理由：Plan が走らせるテストを決め、goTest が go test で走らせ、judge が期待と違う結果を RunProblem として返すので、記述どおりである。

## ブロック 2：正しい

```text
readChanges skips commits that are not approved. For each approved commit it takes the diff of the _test.go files from git diff-tree, with rename detection turned off, and turns it into a Change listing added and removed tests.
```

判定の理由：readChanges は Approved でないコミットを飛ばし、--no-renames 付きの git diff-tree で *_test.go の差分を取って Change にまとめている。

## ブロック 3：正しい

```text
changedTests collects added and removed test functions per package directory from a commit's patch. A renamed test appears as removal of the old name plus addition of the new one.
```

判定の理由：changedTests は path.Dir をキーに追加と削除のテスト関数を集めるので、名前の変更は古い名前の削除と新しい名前の追加として現れる。

## ブロック 4：正しい

```text
Plan produces the red set, the tests that must fail at the time of approval, from test functions newly added by approved commits. Tests added by Pinned commits are excluded because they fix current behavior and are expected to pass at approval.
```

判定の理由：red に入るのは承認したコミットが新しく足したテストで、`!c.Commit.Pinned` の条件により Pinned のコミットのものは除かれる。

## ブロック 5：正しい

```text
Plan also leaves replacements of earlier tests out of the red set. These are a test moved between files, or tests added to a package where the same commit removes a previously approved test. On re-approval the implementation already exists, so a replacement is expected to pass.
```

判定の理由：同じ名前を消して足したテストは moved として、承認済みのテストを消したパッケージに足したテストは replaced として、red から除かれる。

## ブロック 6：正しい

```text
The head set, which must pass at HEAD, is every approved test that no later approval has removed. Each test is grouped under the commit that approved it, and a moved test that was already approved keeps its original commit.
```

判定の理由：head は alive に残ったテストを承認したコミットごとにまとめたもので、移動したテストが既に alive にあれば元のコミットが保たれる。

## ブロック 7：正しい

```text
Verify runs each red suite in a temporary detached git worktree checked out at the approving commit, then removes the worktree. It runs the head suites in the working directory.
```

判定の理由：Verify は red を git worktree add --detach した一時ディレクトリで走らせてから worktree を消し、head は dir を空にして作業ディレクトリで走らせる。

## ブロック 8：正しい

```text
goTest ignores the exit status of go test, since it is non-zero both for failing tests and for build failures, and decides the outcome from the output alone. The results function keeps the last pass, fail or skip result of each top-level test from the JSON events and ignores subtests.
```

判定の理由：goTest は cmd.Output のエラーを捨てて出力だけを results に渡し、results は "/" を含むサブテストを除いて最後の pass、fail、skip を残す。

## ブロック 9：正しい

```text
judge reports a RunProblem when a red test passed at approval or a head test did not pass at HEAD. A red test that was skipped or never ran, for example because the build failed, therefore counts as not passing and raises no problem.
```

判定の理由：judge の条件は `(res[name] == "pass") != atHead` なので、red では pass のときだけ問題になり、skip や未実行は問題にならない。

