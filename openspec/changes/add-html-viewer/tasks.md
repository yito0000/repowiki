# Tasks

## 1. 図の行と対応表

- [ ] 1.1 `internal/render/mermaid/mermaid.go` を更新し、図の値の型（行の列、図の中の名前とノード ID とラベルの対応、枠の親子）を足す。完了の判定：`go build ./internal/render/mermaid/...` が通る
- [ ] 1.2 `internal/render/mermaid/mermaid.go` を更新し、`Flowchart` と `NestedFlowchart` が行ごとに持ち主（ノード、辺、枠の開きと閉じ）を付けた図の値を返し、記述の文字列はその値の全行の連結から作るようにする。完了の判定：既存の `go test ./internal/render/mermaid/...` が記述を変えずに通る
- [ ] 1.3 `internal/render/mermaid/mermaid.go` を更新し、`ERDiagram` と `ClassDiagram` の複数行のエンティティとクラスの定義の全行を同じノードの持ち主にし、関係の行を辺の持ち主にする。完了の判定：既存の `go test ./internal/render/mermaid/...` が記述を変えずに通る
- [ ] 1.4 `internal/render/mermaid/mermaid.go` を更新し、`SequenceDiagram` の参加者の行をノードの持ち主にし、呼び出しとメモの行には持ち主を付けない。完了の判定：既存の `go test ./internal/render/mermaid/...` が記述を変えずに通る
- [ ] 1.5 `internal/render/mermaid/mermaid_test.go` に、図の値のテストを追加する。完了の判定：`go test ./internal/render/mermaid/...` が通る
  - 五種類の図のそれぞれで、全行の `text` の連結が記述の文字列とバイト単位で一致する
  - `Flowchart` で、両端のどちらかがない矢印は行にも現れない
  - `NestedFlowchart` で、枠の開きと閉じの行が同じ枠の名前を持ち、入れ子の枠の親が記録される
  - `ERDiagram` で、一つのエンティティの属性の行がすべて同じノードの持ち主になる
  - `SequenceDiagram` で、呼び出しの行に持ち主が付かない
  - ノードの入力の順序だけを変えても、図の値が一致する

## 2. `.diagrams.json` の書き出し

- [ ] 2.1 `internal/render/diagrams.go` を新設し、`.diagrams.json` の型（ページ、ハッシュ、図の種類、ノード、行、枠）、ページのパスとハッシュの順に並べる決定的な直列化、読み取りを実装する。完了の判定：`go build ./internal/render/...` が通る
- [ ] 2.2 `internal/render/diagrams.go` に、図の記録から、全体の記述と、残すノードの集合を与えた近傍の記述を組み立てる関数を実装する（`viewer.js` と同じ選び方の規則の基準にする）。完了の判定：2.4 のテストが通る
- [ ] 2.3 `internal/designdoc/designdoc.go` を更新し、`diagram` が図の値を受け取って、図のブロックに加えてページに図の補助データを持たせるようにする。完了の判定：`go build ./internal/designdoc/...` が通る
- [ ] 2.4 `internal/render/diagrams_test.go` を新設し、補助データのテストを追加する。完了の判定：`go test ./internal/render/...` が通る
  - 直列化を二回行うと同じバイト列になる
  - 図のブロックがないとき、`diagrams` は空の一覧として書き出される
  - 全体の記述の組み立てが、元の記述と一致する
  - 入れ子の枠の図で一つのノードだけを残すと、そのノードを含む枠と祖先の枠だけが残る
  - 両端の片方を残さない辺の行は、近傍の記述から外れる
- [ ] 2.5 `internal/designdoc/architecture.go` を更新し、図の値を `diagram` に渡し、パッケージのノードに説明のページのパスを付ける。完了の判定：`go test ./internal/designdoc/...` が通る
- [ ] 2.6 `internal/designdoc/builddeploy.go` と `internal/designdoc/buildsteps.go` を更新し、図の値を `diagram` に渡す。完了の判定：`go test ./internal/designdoc/...` が通る
- [ ] 2.7 `internal/designdoc/database.go` を更新し、図の値を `diagram` に渡し、テーブルのノードに、テーブル定義書を分けた場合はそのページのパスを付ける。完了の判定：`go test ./internal/designdoc/...` が通る
- [ ] 2.8 `internal/designdoc/domain.go` を更新し、図の値を `diagram` に渡し、型のノードに型を定義したパッケージのページのパスを付ける。完了の判定：`go test ./internal/designdoc/...` が通る
- [ ] 2.9 `internal/designdoc/infrastructure.go` と `internal/designdoc/usecase.go` を更新し、図の値を `diagram` に渡す。完了の判定：`go test ./internal/designdoc/...` が通る
- [ ] 2.10 `internal/render/site.go` を更新し、`Build` がページの図の補助データを集めて `.diagrams.json` を出力のファイルに加えるようにする。完了の判定：`go build ./...` が通る
- [ ] 2.11 `go test ./internal/render/... -update` で golden を再生成する。完了の判定：`git diff --stat internal/render/testdata/golden internal/render/testdata/golden_llm` で、増えたのが `.diagrams.json` だけで、`.md` と `.evidence.json` に差分がないこと
- [ ] 2.12 `internal/render/site_test.go` に、図のブロックごとに `.diagrams.json` の記録から組み立てた記述が、同じページの図のコードブロックの中身と一致することを確かめるテストを追加する。完了の判定：`go test ./internal/render/...` が通る

## 3. Markdown から HTML への変換

- [ ] 3.1 `internal/htmlview/inline.go` を新設し、render が書く範囲のインラインの構文（リンク、コードスパン、強調、バックスラッシュのエスケープ）を HTML にし、範囲外の文字は HTML としてエスケープする。完了の判定：3.2 のテストが通る
- [ ] 3.2 `internal/htmlview/inline_test.go` を新設し、インラインの変換のテストを追加する。完了の判定：`go test ./internal/htmlview/...` が通る
  - `` `a|b` `` のコードスパンが `<code>a|b</code>` になる
  - `\|` と `\#` のエスケープが元の文字に戻る
  - `[x](../index.md)` がリンクになり、リンクの書き換えの関数に `../index.md` が渡る
  - `<script>` を含む本文がエスケープされて文字として出る
  - 画像の構文 `![a](b.png)` は文字のまま出る
- [ ] 3.3 `internal/htmlview/htmlview.go` を新設し、design.md の Decisions の 7 の規則でリンクを書き換える関数（ページ間、ソース、`--source-url`、そのまま残すもの）を実装する。完了の判定：3.6 のテストが通る
- [ ] 3.4 `internal/htmlview/htmlview.go` に、ページを `internal/render/block` で分けてブロックごとに HTML の要素を作り、`.evidence.json` のハッシュから根拠の種類を引いて「LLM の判断」「文書の記載」「一覧にない記述」の印を付ける処理を実装する。完了の判定：3.6 のテストが通る
- [ ] 3.5 `internal/htmlview/htmlview.go` に、Mermaid のコードブロックを、`.diagrams.json` の記録と図の種類をページに埋め込んだ図の要素にする処理と、記録がないか組み立てた記述が一致しない図を拡大縮小だけの図にして件数を数える処理を実装する。完了の判定：3.6 のテストが通る
- [ ] 3.6 `internal/htmlview/htmlview_test.go` を新設し、ページの変換のテストを追加する。完了の判定：`go test ./internal/htmlview/...` が通る
  - モジュールのページへの `../../index.md` が `../../index.html` になり、`#` 以降が保たれる
  - リポジトリ直下の `wiki/` から `build/site/` に書き出すとき、`server.go#L12` へのリンクが `build/site/` のページからの相対パスになる
  - `--source-url https://github.com/o/r/blob/abc123/` で、ソースへのリンクがその URL の下になる
  - `https://` で始まるリンクは変わらない
  - 判断の段落に「LLM の判断」の印が付き、事実の表の行には印が付かない
  - 文書の記載のブロックに「文書の記載」の印が付く
  - `.evidence.json` にないブロックに「一覧にない記述」の印が付き、件数が 1 になる
  - 記録のある図は埋め込みデータを持ち、矢印を一本消した図は拡大縮小だけの図になり、件数が 1 になる
- [ ] 3.7 `internal/htmlview/htmlview.go` に、ディレクトリの階層に沿ってすべてのページへのリンクを並べた `index.html` を組み立てる処理を実装し、`internal/htmlview/htmlview_test.go` に、階層とリンクを確かめるテストを追加する。完了の判定：`go test ./internal/htmlview/...` が通る

## 4. 同梱物と閲覧の操作

- [ ] 4.1 `npm pack mermaid@11.4.1` で取得した `dist/mermaid.min.js` を `internal/htmlview/assets/mermaid.min.js` に、ライセンスを `internal/htmlview/assets/LICENSE.mermaid` に置く。完了の判定：`sha256sum` の値を 4.2 の README に書き、ファイルがリポジトリにある
- [ ] 4.2 `internal/htmlview/assets/README.md` を新設し、同梱物の取得元、版、SHA-256、版を上げるときにブラウザで確かめる操作（6.4 の確認と同じもの）を書く。完了の判定：目視
- [ ] 4.3 `internal/htmlview/assets/viewer.css` を新設し、本文、表、印、図の枠、ノードの情報の表示の見た目を書く。完了の判定：6.4 のブラウザでの確認
- [ ] 4.4 `internal/htmlview/assets/viewer.js` を新設し、ページに埋め込んだ記述を Mermaid で描く処理（`securityLevel: "strict"`、描画の呼び出しは一つの関数にまとめる）を実装する。完了の判定：6.4 のブラウザでの確認
- [ ] 4.5 `internal/htmlview/assets/viewer.js` に、SVG の `viewBox` を書き換えるホイールでの拡大縮小、ドラッグでの移動、元に戻す操作を実装する。完了の判定：6.4 のブラウザでの確認
- [ ] 4.6 `internal/htmlview/assets/viewer.js` に、図の種類ごとに図の中の名前から SVG の要素を探す関数と、クリックでラベル、ソースへのリンク（`.evidence.json` の図のブロックの位置）、説明のページへのリンクを表示する処理を実装する。完了の判定：6.4 のブラウザでの確認
- [ ] 4.7 `internal/htmlview/assets/viewer.js` に、2.2 と同じ規則で 1 辺または 2 辺の近傍の行を選んで描き直す処理と、元の図に戻す処理を実装し、シーケンス図では近傍の操作を出さない。完了の判定：6.4 のブラウザでの確認

## 5. `html` サブコマンド

- [ ] 5.1 `internal/htmlview/write.go` を新設し、`assets/` の同梱物を `go:embed` で埋め込み、ページ、`index.html`、`assets/`、`.repowiki-html`（書き出したファイルの一覧）を HTML の出力先に書き出す。目印のない空でない出力先には書かず、目印があれば前回の一覧にあって今回作らなかったファイルと空のディレクトリを消す。完了の判定：5.2 のテストが通る
- [ ] 5.2 `internal/htmlview/htmlview_test.go` に、書き出しのテストを追加する。完了の判定：`go test ./internal/htmlview/...` が通る
  - 目印のない、ファイルを含む出力先ではエラーになり、何も書かれない
  - 空の出力先に書き出すと `.repowiki-html` ができる
  - ページが一つ減った wiki から同じ出力先に書き出すと、そのページの HTML が消える
  - 二回続けて書き出すと、出力先のファイルに差分が生じない
  - `.diagrams.json` がない wiki では、すべての図が拡大縮小だけの図になり、警告が一度だけ出る
- [ ] 5.3 `internal/htmlview/testdata/golden/` に、`internal/render/testdata/golden` を入力にした HTML の出力を golden として置き、`-update` で再生成できるテストを `internal/htmlview/htmlview_test.go` に追加する。完了の判定：`go test ./internal/htmlview/... -update` のあと `git diff internal/htmlview/testdata/golden` で意図した内容だけであること
- [ ] 5.4 `cmd/repowiki/html.go` を新設し、`html <リポジトリのパス> --out --dest [--source-url]` のフラグの解釈、`.evidence.json` がない場合の終了コード 1、`--source-url` の検査、一覧にない記述と補助データのない図の標準エラーへの報告を実装する。完了の判定：5.6 のテストが通る
- [ ] 5.5 `cmd/repowiki/main.go` を更新し、使い方の文言に `html` を足して `runHTML` に振り分ける。完了の判定：5.6 のテストが通る
- [ ] 5.6 `cmd/repowiki/html_test.go` を新設し、CLI のテストを追加する。完了の判定：`go test ./cmd/repowiki/...` が通る
  - `generate --no-llm` の直後に `html` を実行すると終了コード 0 で、`wiki/` のファイルが変わらない
  - `--dest` がないと終了コード 2 で、使い方が標準エラーに出る
  - `.evidence.json` のない `--out` では終了コード 1 で、`generate` の実行を求める文言が出る
  - `--source-url github.com/o/r` では終了コード 2 で、受け付ける値が出る
  - 引数なしの実行で、サブコマンドの一覧に `html` が載る
  - 手で段落を足したページがあると、標準エラーにページのパスと 1 件が出て、終了コードは 0 になる
- [ ] 5.7 `README.md` を更新し、構成に `internal/htmlview` を足し、`html` の使い方、フラグの表（`--out`、`--dest`、`--source-url`）、GitHub Pages に置くワークフローの例を書く。完了の判定：README の手順のコマンドが書いたとおりに動く
- [ ] 5.8 `docs/design/documents.md` の「出力形式」を更新し、HTML は既存の静的サイト生成器に任せるという一文を、`html` サブコマンドと `.diagrams.json` の説明に改める。完了の判定：目視

## 6. 結合の確認

- [ ] 6.1 `go vet ./...` を実行する。完了の判定：エラーが出ない
- [ ] 6.2 `go test ./...` を実行する。完了の判定：すべて通る
- [ ] 6.3 `go run ./cmd/repowiki generate . --out <一時ディレクトリ>/wiki --no-llm` でこのリポジトリ自身を生成し、`go run ./cmd/repowiki check . --out <一時ディレクトリ>/wiki` が報告なしで終了コード 0 になることを確かめる。完了の判定：終了コード 0
- [ ] 6.4 `go run ./cmd/repowiki html . --out <一時ディレクトリ>/wiki --dest <一時ディレクトリ>/site` を実行し、ネットワークを切った状態で `site/index.html` を `file://` で開く。完了の判定：目視で、次の操作がすべて動く
  - `design/architecture.html` の図の拡大縮小、移動、元に戻す
  - パッケージのノードのクリックでソースとパッケージのページへのリンクが出て、両方のリンクが開く
  - 1 辺と 2 辺の近傍の描き直しと、元の図に戻す
  - `design/build-deploy.html`、`design/usecases.html` の図が描かれ、シーケンス図には近傍の操作が出ない
  - ブラウザの開発者ツールのネットワークの記録に、出力先の外への読み込みがない
- [ ] 6.5 `go run ./cmd/repowiki html` を同じ指定でもう一度実行し、出力先に差分が出ないことを確かめる。完了の判定：二回の出力をディレクトリごと比べて差分がない

## Workflow follow-up

- archive の前に `openspec validate add-html-viewer` が通ることを確かめる
- 実装の差分と spec の差分の対応を、archive 時のサマリに残す
