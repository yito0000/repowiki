# Tasks

## 1. ページの骨組み

- [x] 1.1 `internal/htmlview/htmlview.go` の `document` を更新し、上の帯、左の一覧、本文、右の目次の骨組みにする。完了の判定：`go build ./...` が通る
- [x] 1.2 `pageTree` を更新し、左の一覧では今のページに印を付ける。完了の判定：1.8 のテストが通る
- [x] 1.3 `pageTree` を更新し、左の一覧ではディレクトリの `index.md` をディレクトリの名前のリンクにする。完了の判定：1.8 のテストが通る
- [x] 1.4 `pageTree` を更新し、左の一覧ではページを持たず一つのディレクトリだけを持つ階層を一行にまとめる。完了の判定：1.8 のテストが通る
- [x] 1.5 h2 と h3 の見出しを集め、繰り返される h3 を除いて右の目次に載せる。完了の判定：1.8 のテストが通る
- [x] 1.6 印の付くブロックの「根拠：」「出典：」からのリンクの列を `span.basis-links` に入れる。完了の判定：1.8 のテストが通る
- [x] 1.7 `internal/htmlview/write.go` に `assetVersion` を足し、同梱物の URL に付ける。完了の判定：1.8 のテストが通る
- [x] 1.8 `internal/htmlview/htmlview_test.go` に `TestBuild_Navigation` を足す。完了の判定：`go test ./internal/htmlview/...` が通る

## 2. 見た目

- [x] 2.1 `internal/htmlview/assets/viewer.css` を三列の配置にする。完了の判定：目視
- [x] 2.2 狭い画面で右の目次を隠し、左の一覧を開け閉めの対象にする。完了の判定：目視
- [x] 2.3 `internal/htmlview/assets/viewer.js` に、左の一覧の開け閉めと今のページの位置への移動を足す。完了の判定：目視
- [x] 2.4 本文の文字、表、コードブロック、根拠のリンクの列の見た目を整える。完了の判定：目視

## 3. 確認

- [x] 3.1 `go test ./internal/htmlview/... -update` で golden を再生成する。完了の判定：差分が `internal/htmlview/testdata/golden` の HTML だけである
- [x] 3.2 memos と microservices-demo の wiki から HTML を書き出し、幅 1440px、ダークモード、幅 375px で見る。完了の判定：目視で、一覧、目次、開け閉めが動く
- [x] 3.3 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 3.4 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
