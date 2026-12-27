# scripts-acceptance-main（1 回目）

ソース：[scripts/acceptance/main.go](../../../../../scripts/acceptance/main.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 6 ブロック

## ブロック 5：細かい矛盾

```text
logCommits runs git log with a custom format that extracts the hash, subject, and both trailers. It parses each record, marks approval and pinning, lists the changed files of each commit, and filters with a caller-supplied predicate. git is a thin wrapper around exec.Command that wraps errors with the command's stderr.
```

判定の理由：「各コミットの変更ファイルを列挙し、その後 predicate で絞る」とあるが、実際は keep による選別が先で、変更ファイルを列挙するのは残ったコミットだけである。keep が偽を返すコミットがある場合（readPinned の呼び出し）に外れるが、返る結果の意味は変わらない。

```go
		if !keep(c) {
			continue
		}
		files, err := git("diff-tree", "--no-commit-id", "--name-only", "-r", "--no-renames", "--root", c.Hash)
```

## ブロック 1：正しい

```text
This file is the entry point of the acceptance-check command. It checks that approved acceptance tests are not changed by later commits, and it reports the result with an exit code.
```

判定の理由：main 関数を持つコマンドの入口であり、承認済みテストの変更を検査して終了コード 0/1/2 で結果を返すという説明は、コードとパッケージコメントに一致する。

## ブロック 2：正しい

```text
Approval is recorded with an Acceptance-Approved trailer, and pinned behavior tests use an Acceptance-Pinned trailer. Files touched by an approved commit cannot be changed later without a new approval.
```

判定の理由：二つの trailer の定数と用途、および承認したコミットが触れたファイルは承認し直さずには変えられないという規則は、パッケージコメントの記述と一致する。

## ブロック 3：正しい

```text
main reads commits from the base ref to HEAD, reads pinned commits from history, and runs Check on the combined list. It then reads changes, runs Verify on the plan from Plan, and prints every problem through report. Any failure to run exits with code 2.
```

判定の理由：readCommits、readPinned、Check、readChanges、Verify(Plan(changes))、report の順序と、各エラーで os.Exit(2) となることは main のコードどおりである。

## ブロック 4：正しい

```text
readCommits returns the non-merge commits from base to HEAD in oldest-first order. readPinned returns only the commits that carry the pinned trailer, and it keeps only test files from each of them, so that they serve only to freeze files.
```

判定の理由：readCommits は --no-merges と --reverse で base..HEAD を古い順に返し、readPinned は Pinned のコミットだけを選んで Files を isTest で絞るので、説明は正しい。

## ブロック 6：正しい

```text
report writes each problem on its own line, then a summary line with the counts of commits, approved commits, and problems. It returns 1 when there are problems and 0 otherwise.
```

判定の理由：report は問題を一行ずつ出力し、コミット数・承認したコミット数・問題数の要約行を書き、問題があれば 1、なければ 0 を返すので、説明どおりである。

