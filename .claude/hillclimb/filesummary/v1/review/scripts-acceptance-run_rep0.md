# scripts-acceptance-run（1 回目）

ソース：[scripts/acceptance/run.go](../../../../../scripts/acceptance/run.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：重い矛盾

```text
This file checks that tests from approved commits are real evidence. Each newly added test should fail at the commit where it was approved and pass at HEAD. It extracts test function changes from commit diffs, plans which tests to run, runs them with go test, and reports the mismatches.
```

判定の理由：「新しく足したテストはどれも承認の時点で落ちるべき」という主張が誤り。Pinned のコミットが足したテスト(と置き換えのテスト)は red に入らず、承認の時点で落ちることを求められないので、Pinned のコミットでテストを足した場合に成り立たない。

```go
				if !replaced && !c.Commit.Pinned {
					r[dir] = append(r[dir], name)
				}
```

## ブロック 2：正しい

```text
readChanges considers only approved commits. For each, it takes the diff of _test.go files with rename detection disabled and records the test functions added and removed per package directory in a Change.
```

判定の理由：readChanges は Approved でないコミットを飛ばし、--no-renames と *_test.go を指定した diff-tree の結果から、足したテストと消したテストをパッケージのディレクトリごとに Change に入れる。

## ブロック 3：正しい

```text
changedTests finds added and removed lines that declare a Test function taking *testing.T, and groups the names by the file's directory. A renamed test appears as the old name removed and the new name added.
```

判定の理由：正規表現 testFunc が *testing.T を取る Test 関数の追加行と削除行に一致し、path.Dir でディレクトリごとにまとめる。名前の変更は古い名前の削除と新しい名前の追加として現れる。

## ブロック 4：正しい

```text
Plan builds the red set, the tests that must fail at approval time, only from test functions newly added by approved commits. Tests added by Pinned commits are excluded because they fix current behavior and are expected to pass at approval.
```

判定の理由：red には新しく足されたテストだけが入り、!c.Commit.Pinned の条件で Pinned のコミットのテストは除かれる。理由もコメントと一致する。

## ブロック 5：正しい

```text
Plan also leaves replacements out of the red set. These are tests moved between files, and tests added to a package where the same commit removed a previously approved test. The implementation already exists at re-approval, so such tests are expected to pass.
```

判定の理由：同じ名前を消して足したテストは moved として continue され、承認済みのテストを消したパッケージに足したテストは replaced により red から除かれる。理由もコメントと一致する。

## ブロック 6：正しい

```text
The head set, the tests that must pass at HEAD, is every approved test that no later approval removed. Each test is grouped under the Suite of the commit that approved it, and a moved test keeps its original commit.
```

判定の理由：head は alive に残ったテストを承認したコミットの Suite ごとにまとめたもので、ファイル間で移動した承認済みのテストは alive の元のコミットを保つ。

## ブロック 7：正しい

```text
Verify runs each red suite in a temporary detached git worktree of the approving commit, then removes the worktree. It runs the head suites in the current working directory.
```

判定の理由：Verify は red の Suite ごとに一時ディレクトリへ worktree add --detach で取り出して走らせた後に削除し、head は dir を空にして作業ディレクトリで走らせる。

## ブロック 8：正しい

```text
goTest ignores the exit status of go test, because failing tests and build errors both exit non-zero, and decides outcomes from the output alone. results keeps the last pass, fail or skip result of each top-level test and ignores subtests.
```

判定の理由：goTest は cmd.Output のエラーを捨てて出力だけで判定し、results は名前に "/" を含むサブテストを飛ばして、最後の pass、fail、skip を残す。

## ブロック 9：正しい

```text
judge reports a RunProblem when a red test passed or a head test did not pass. A test that never ran therefore satisfies the red check but fails the HEAD check, where its status is shown as "not run".
```

判定の理由：judge は (res[name] == "pass") != atHead のときに問題を報告する。走らなかったテストは red では問題にならず、HEAD では問題になり、String が空の状態を "not run" と表示する。

