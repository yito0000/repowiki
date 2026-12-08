---
name: verify-repowiki
description: repowiki の CLI（generate、check、html）を、使う人と同じ手順で小さな Go のリポジトリに対して実行し、終了コード、出力、書き出したファイルを証拠に残す。repowiki の変更が実際の CLI で動くことを示すとき、テストだけでは足りない振る舞い（ページの中身、check の報告、HTML の書き出し）を確かめるときに使う。
---

# repowiki の動作確認

repowiki は Go のリポジトリから wiki を書き出す CLI である。
使う人が触れるのは `repowiki generate`、`repowiki check`、`repowiki html` の三つのコマンドで、どれも対象のリポジトリのディレクトリで実行する。
このスキルは、作業中のチェックアウトからバイナリを作り、テストデータの Go モジュールを使い捨ての git リポジトリにコピーして、その上でコマンドを実行する。

補助スクリプトは `.claude/skills/verify-repowiki/verify.sh` で、Git Bash（Bash ツール）からリポジトリのルートで実行する。
以下の例では `S=.claude/skills/verify-repowiki/verify.sh` と置く。

## 起動

```bash
S=.claude/skills/verify-repowiki/verify.sh
ID=$($S setup)            # 既定の対象は internal/analyze/golang/testdata/simple
ID=$($S setup internal/analyze/golang/testdata/entry)   # 別のテストデータを対象にする場合
```

`setup` は次のことをして、最後の行に実行の ID を出す。

- `go build` で `.verify/runs/<ID>/bin/repowiki.exe` を作る。作業ツリーの変更はそのまま入る
- テストデータを `.verify/runs/<ID>/target` にコピーし、`git init` とコミットをして、`go mod download` を実行する
- 元のコミットと作業ツリーの変更の有無を `.verify/evidence/<ID>/meta` に記録する

対象を独立した git リポジトリにするのは、repowiki がリポジトリのルートを git から決め、`.repowiki/` の設定やキャッシュをそこに書くからである。
このリポジトリ自体を対象にすると、利用者の `.repowiki/`（未コミットのキャッシュを含む）を書き換えてしまう。

実行ごとに別の ID のディレクトリを使うので、二つの実行を並べて動かしても状態は混ざらない。
サーバは起動しないので、待つべき準備完了の合図はない。`setup` が ID を出して終われば使える。

## 診断

何かおかしいと思ったら、まずこれを実行する。読み取りだけで、何も書き換えない。

```bash
$S doctor $ID
```

- バイナリの版に HEAD のコミットの短いハッシュが含まれるか（違えば `setup` をやり直す）
- 対象が独立した git リポジトリか
- `go` の版と、`GOROOT` が設定されていればその値（`PATH` の `go` と版が違うと、`generate` と `check` は解析を始めずに失敗する）
- `claude` の版（LLM を使う `generate` のときだけ要る。2.1.317 で確認済み）

最後に `doctor: OK` が出れば使える。

## 操作

コマンドは `run` を通して実行する。対象のディレクトリで `repowiki <引数>` を実行し、証拠を `.verify/evidence/<ID>/<名前>/` に残す。

```bash
$S run $ID gen-nollm -- generate . --out wiki --no-llm
$S run $ID check -- check . --out wiki
$S run $ID check-json -- check . --out wiki --format json
$S run $ID html -- html . --out wiki --dest site
```

書き出したファイルは `snap` で証拠にコピーする。パスは対象のディレクトリからの相対パスである。

```bash
$S snap $ID wiki-after-gen wiki
$S snap $ID site-after-html site/index.html site/design
```

対象のソースや生成済みのページを書き換える操作（`check` に報告させるための変更など）は、`.verify/runs/<ID>/target` の中で普通のコマンドで行う。
戻すときは対象の中で `git checkout -- <パス>` を使う。生成物の `wiki/` と `site/` はコミットしていないので、消してよい。

機能ごとの手順は [features/README.md](features/README.md) から辿る。

## 証拠

`run` は一つの名前ごとに、`cmd.txt`（実行した引数）、`stdout.txt`、`stderr.txt`、`exit.txt` を残す。
証拠の場所は `.verify/evidence/<ID>/` で、後始末では消えない（`.verify/` は `.gitignore` 済み）。

証拠として扱う基準は次のとおりである。

- 使う人と同じ入口（CLI のコマンドとフラグ）から動かす。内部のパッケージを呼ぶテストや関数の直接呼び出しは、この確認の代わりにならない
- 操作と、その結果の状態の両方を残す。終了コードと出力に加え、書き出したファイル（`wiki/` のページ、`.evidence.json`、`site/` の HTML）を `snap` で残す
- 書いたはずのもの、書かないはずのものを、ファイルの有無で確かめる。たとえば `--dry-run` は「何も書かない」と出力するが、`wiki/` も `.repowiki/` もできていないことを `ls` で確かめてから、書かないことの証拠にする
- 報告を確かめるときは、その報告を起こす変更を加え、報告が出ることと、変更を戻すと消えることの両方を残す
- LLM を使う `generate` は `claude -p` を実際に呼び、利用者のサブスクリプションの利用上限を使う。呼び出しを差し替える仕組みは CLI にないので、確認では本物を呼ぶ。呼び出しの数を `--dry-run` で先に見積もり、`--concurrency 1` で回す

## 後始末

```bash
$S cleanup $ID
```

`.verify/runs/<ID>`（バイナリと対象のコピー）だけを消し、`.verify/evidence/<ID>` は残す。
プロセスを残すコマンドはないので、止めるものはない。
LLM を使う `generate` を途中で止めた場合だけ、その `claude` の子プロセスが残っていないかを確かめる。名前で一括して止めず、自分が起動したものだけを止める。

試行が失敗したときも、次の試行の前に `cleanup` を実行する。

## 補助スクリプト

| サブコマンド | 働き |
| --- | --- |
| `setup [テストデータのパス]` | バイナリを作り、対象を用意して ID を出す |
| `doctor ID` | 読み取りだけの診断。問題がなければ終了コード 0 |
| `run ID 名前 -- 引数...` | 対象で `repowiki 引数...` を実行し、証拠を残す。repowiki の終了コードは `exit.txt` と出力の先頭に出し、スクリプト自身は 0 で終わる |
| `snap ID 名前 パス...` | 対象のファイルやディレクトリを証拠にコピーし、`files.txt` に一覧を書く |
| `cleanup ID` | 実行のディレクトリを消す。証拠は残す |
