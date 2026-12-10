---
name: execute
description: >-
  オーダーを実装するための手順。範囲の確定、worktree での作業、検証、コミット規約を定める。
  "execute"、"implement"、"実装して" で使う。
schedule: "When open backlog items are ready for implementation"
---

# Execute

何を作るかはオーダーの prompt が決める。このスキルは進め方だけを定める。完全に自律で動き、ユーザーに確認を求めない。

## 1. 範囲を決める

オーダーの prompt を読み、変更するファイルと変更しないものを最初に書き出す。prompt が曖昧で仕様を推測しないと進めないときは、実装せずにその点を出力に書いて終える。

## 2. worktree で作業する

main では編集しない。カレントディレクトリが `.worktrees/` の中ならそこを使い、そうでなければ次で作る。

```sh
noodle worktree create <内容を表す名前>
```

worktree には `cd` しない。絶対パスを使うか、`noodle worktree exec <name> <command>` で実行する。

## 3. 検証する

コミット前に次をすべて通す。CI（ubuntu と windows）と同じコマンドである。

```sh
go vet ./...
go test ./...
```

- 失敗したままコミットしない。直して再実行する。
- テストから本物の `claude` CLI を呼ばない。テストにはその呼び出しを防ぐ仕組みがあるので、回避しない。
- 依存を変えたときは `go tool govulncheck ./...` も通す。

## 4. コミットする

- 形式は `<type>(<scope>): <description>`。type は `feat` `fix` `refactor` `test` `docs` `chore` のいずれか。説明は英語の小文字で始める。
- 1 つの論理的な変更につき 1 コミット。
- pre-commit フック（gitleaks）を `--no-verify` で飛ばさない。引っかかったら内容を直す。

終わったら `noodle worktree merge <name>` で統合する。

## 5. 完了を知らせる

```sh
noodle event emit --session $NOODLE_SESSION_ID stage_yield --payload '{"message": "Implemented: <要約>"}'
```

## 範囲の規律

- 範囲内のものだけを変える。防御的なコード、互換用の仕組み、頼まれていない機能を足さない。
- 範囲外で見つけた問題は出力に書き残し、手を付けない。
