# scripts-acceptance-main（2 回目）

ソース：[scripts/acceptance/main.go](../../../../../scripts/acceptance/main.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 9 ブロック

## ブロック 3：細かい矛盾

```text
The `Acceptance-Pinned` trailer approves tests that fix current behavior, such as scenarios of generated output, and does not require them to fail at approval. Files touched by such a commit are frozen for every PR, even when approved before the base. Tests approved with `Acceptance-Approved` are frozen only within the same PR.
```

判定の理由：「そのコミットが触れたファイルは base より前の承認でも凍結される」とあるが、readPinned は base までの履歴のコミットの Files をテストのファイルだけに絞るので、テスト以外のファイルは凍結されない。base より前の Pinned コミットがテスト以外のファイルにも触れていた場合にだけ成り立たない。

```go
		for _, f := range c.Files {
			if isTest(f) {
				tests = append(tests, f)
			}
		}
		commits[i].Files = tests
```

## ブロック 1：正しい

```text
This file is the entry point of the `acceptance` command, which checks that approved acceptance tests have not been changed by later commits. Tests are written in their own commit before the implementation, and a human approves that commit with the trailer `Acceptance-Approved: <approver>`. Fixing an approved test requires a human to approve the fixing commit again.
```

判定の理由：パッケージコメントと main の処理が、後のコミットによる変更の検査、trailer による承認、直したコミットの再承認という記述を裏づけている。

## ブロック 2：正しい

```text
Test functions added by an approved commit must fail at that commit and pass at HEAD, because a test that already passes at approval time is no evidence that it was written before the implementation. In a package where a re-approving commit removes previously approved tests, the added tests are treated as replacements and are not run at the approval commit.
```

判定の理由：承認時点で落ち HEAD で通ること、承認し直しでテストを消したパッケージでは置き換えとみなして承認時点で走らせないことは、パッケージコメントの記述と一致する。

## ブロック 4：正しい

```text
The command is run as `go run ./scripts/acceptance [-base main]` and looks at the non-merge commits from the base to HEAD, oldest first. It exits with 0 when there are no problems, 1 when there are problems, and 2 when it cannot run; passing positional arguments also exits with 2.
```

判定の理由：使い方、--no-merges と --reverse による base..HEAD の取得、終了コード 0/1/2、位置引数があるときの os.Exit(2) は、いずれもコードと一致する。

## ブロック 5：正しい

```text
`main` combines two kinds of problems. `Check` receives the pinned history commits followed by the PR commits. `readChanges`, `Plan` and `Verify` receive only the PR commits, so older pinned commits are never re-run.
```

判定の理由：Check には append(pinned, commits...) が渡り、readChanges には commits だけが渡って、その結果が Plan と Verify に使われるので、記述どおりである。

## ブロック 6：正しい

```text
`report` prints each problem, then a summary line with the number of commits, approved commits and problems, and returns 1 if there is any problem and 0 otherwise. The counts cover only the PR commits, not the pinned history.
```

判定の理由：report は各問題と集計行を出力し、問題があれば 1、なければ 0 を返す。main が渡すのは PR の commits だけなので、コミット数と承認数に履歴の Pinned コミットは含まれない。

## ブロック 7：正しい

```text
`readPinned` collects the commits with `Acceptance-Pinned` in the history up to the base and narrows their files to test files. These commits serve only to start the freeze, and their own problems are not questioned.
```

判定の理由：readPinned は base までの履歴から Pinned のコミットを選び、Files を isTest で絞る。凍結を始めるためだけに使うという説明もコメントと一致する。

## ブロック 8：正しい

```text
`logCommits` reads hash, subject and both trailers from `git log` using NUL and record separators, and returns an error if a record does not split into four fields. A commit with the pinned trailer also counts as approved. Changed files are fetched with `git diff-tree` with rename detection disabled, only for commits the filter keeps.
```

判定の理由：NUL と \x1e による区切り、4 項目でないときのエラー、Pinned を Approved とみなすこと、keep が真のコミットだけに --no-renames 付きの diff-tree を実行することは、コードと一致する。

## ブロック 9：正しい

```text
`git` runs the git executable and returns its standard output. Errors include the arguments and, when git exits with a failure, its standard error.
```

判定の理由：git は標準出力を返し、エラーには引数を含め、ExitError のときは標準エラーの内容も含めるので、記述どおりである。

