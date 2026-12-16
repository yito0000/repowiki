# ブランチとマージの運用

main に入る変更は、すべて PR を通る。手元でマージした main を直接 push する道は、2026-12-16 に閉じた。受け入れテストの検査（CI の `acceptance` の job）を、どの変更にも必ず通すためである。

## main を守る設定

GitHub のルールセット `protect-main` は、main に次の三つを課している。例外の対象者（bypass）はいない。

- main を消せない
- force push（non-fast-forward の push）ができない
- `acceptance` の job が成功していないコミットは、main に入れられない

`acceptance` は PR のときだけ走る。そのため三つめの規則により、PR で `acceptance` が通っていないコミットは main に push できない。
管理者も例外にしていないのは、エージェントが人間と同じ GitHub の名前で動くからである。管理者を例外にすると、`acceptance` が落ちた PR をエージェントもマージできてしまう。

必須にしているのは `acceptance` だけである。`test` の job（`go vet` と `go test`）は必須ではなく、落ちていてもマージできる。マージする前に、CI の結果を見る。

## ブランチの名前

`<種類>/<内容>` の形にする。Issue があるときは、内容の頭に番号を付ける（`feat/40-scenario-pins`、`test/35-pathprefix-acceptance`）。種類には、コミットの件名と同じ語を使う。

| 種類 | 使う場面 |
| --- | --- |
| `feat` | 機能を足す |
| `fix` | バグを直す |
| `test` | テストだけを変える。受け入れテストを実装より先に出す PR も含む |
| `docs` | 文書だけを変える |
| `chore` | 依存、ツール、CI など、利用者から見える振る舞いを変えない |

## コミットの書き方

件名は英語で、Conventional Commits の `<種類>(<範囲>): <要約>` の形にする（`fix(analyze): resolve StripPrefix prefixes nested with chi's Mount`）。範囲には、変えたパッケージかツールの短い名前（`analyze`、`cli`、`scripts`、`summarize` など）を書く。
本文には、何をなぜ変えたかを書き、Issue を `Refs #40` の形で指す。

trailer はメッセージの最後の段落に置く。`scripts/acceptance` が読むのは次の二つである。

- `Acceptance-Approved: <名前>`：実装より先に書いた受け入れテストを、人間が承認した
- `Acceptance-Pinned: <名前>`：今の振る舞いを固めるテストを、人間が承認した

検査の中身は、[テスト](testing.md#受け入れテストの承認)に書いた。最後の段落にない trailer は git が trailer として読まないので、承認は記録されない。

バグを直すときは、受け入れテストのコミットと実装のコミットを分ける。テストのコミットにはテストのファイル（`_test.go` と `testdata/` の下）だけを入れ、人間が承認してから実装のコミットを積む。承認したテストのファイルを、後のコミットが承認なしに変えると、`acceptance` が落ちる。

## PR のマージ

PR はマージコミットでマージする。squash マージは、リポジトリの設定で選べなくしてある。
squash すると PR のコミットが一つにまとまり、各コミットの trailer はメッセージの途中に埋もれる。GitHub の squash の既定のメッセージに似せて試すと、`Acceptance-Pinned` は trailer として読まれなかった。その後に別の PR が承認なしにテストの期待を書き換えても、検査は通った。

rebase マージは設定では選べるが、使わない。rebase マージは PR のコミットを作り直すので、レビューで承認したコミットと main に入るコミットのハッシュが食い違う。

## リリースとタグ

リリースは、main のコミットに `v` で始まるタグ（`v1.2.0` など）を付けて push すると始まる。`.github/workflows/release.yml` が `go vet ./...` と `go test ./...` を流し、GoReleaser で GitHub の Release と Homebrew の cask を作る。

`v` で始まるタグは、ルールセット `protect-release-tags` で守っている。付けたタグは、別のコミットへ動かすことも消すこともできない（例外の対象者なし）。間違ったコミットにタグを付けたときは、次の番号で出し直す。

## 手元の準備

clone したら、コミットのたびにシークレットと個人情報を検査するフックを入れる。

```bash
git config core.hooksPath .githooks
```

検査の設定は、README の[シークレットと個人情報の検査](../README.md#シークレットと個人情報の検査)に書いた。
