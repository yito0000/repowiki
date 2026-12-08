# 閲覧用の HTML の書き出し

`repowiki html <リポジトリ> --out <wiki の出力先> --dest <HTML の出力先>` は、生成済みの wiki から、図を操作できる静的な HTML を書き出す。
リポジトリの解析も LLM の呼び出しもせず、wiki の出力先のファイルは書き換えない。

## Sub-features

- `html-write` ページごとの `.html`、目次の `index.html`、同梱の Mermaid と閲覧用の JavaScript と CSS（`assets/`）を書く
- `html-marker` 出力先に目印 `.repowiki-html` を置き、次の回は同じ出力先に書き直せる
- `html-refuse` 空でなく目印もない出力先は拒み、終了コード `1`
- `html-no-evidence` `--out` に `.evidence.json` がなければ終了コード `1`
- `html-source-url` `--source-url` でソースへのリンクを絶対 URL にする

## How to get to it (user POV)

- 対象のリポジトリで `repowiki html . --out wiki --dest site` を実行し、`site/index.html` をブラウザで開く

## Driving it with verify.sh

Preconditions:

- `ID=$($S setup)` のあと、`$S run $ID gen -- generate . --out wiki --no-llm` が終了コード `0` で終わっている

- **書き出す。** `$S run $ID html -- html . --out wiki --dest site` を実行する。終了コード `0`、標準出力に `repowiki: wrote 7 pages to site`。
- **ファイルを残す。** `$S snap $ID html-site site` を実行する。`files.txt` に `site/.repowiki-html`、`site/index.html`、`site/assets/mermaid.min.js`、`site/assets/viewer.js`、`site/assets/viewer.css`、`site/design/usecases.html` と、各ページの `.html` が並ぶ。
- **wiki を書き換えない。** 書き出しの前後で `find .verify/runs/$ID/target/wiki -type f -exec md5sum {} + | sort` の結果が同じである。
- **書き直す。** もう一度 `$S run $ID html-again -- html . --out wiki --dest site` を実行する。終了コード `0`。
- **他人のディレクトリを拒む。** `mkdir .verify/runs/$ID/target/junk && echo x > .verify/runs/$ID/target/junk/a` のあと、`$S run $ID html-refuse -- html . --out wiki --dest junk` を実行する。終了コード `1`、標準エラーに `the destination is not empty and has no .repowiki-html`。`junk/a` は残っている。
- **ブラウザで見る。** 必要なら組み込みのブラウザで `file:///<対象の絶対パス>/site/index.html` を開き、`design/usecases.html` の図が描かれることをスクリーンショットで残す。外部の資源は読まないので、ネットワークなしで描ける。

## Gotchas

- 目印のある出力先に書き直すと、前回書き出して今回作らなかったファイルを消す。証拠にしたいファイルは、書き直す前に `snap` で残す
- `--source-url` は `http://` か `https://` で始まらないと失敗する
- 一覧にない記述と、`.diagrams.json` と食い違う図は、標準エラーに件数が出るが終了コードは `0` である。終了コードだけで「問題なし」と判定しない
