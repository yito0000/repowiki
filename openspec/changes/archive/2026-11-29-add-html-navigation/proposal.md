# Proposal

## Why

`repowiki html` の HTML は、上の帯の「トップ」へのリンクしか移動の手段を持たない。
memos（135 ページ）で確かめると、別のページへ移るたびにトップへ戻って一覧を探す必要があり、ページの中にも見出しの目次がなかった。
本文の幅を 980px に絞っていたので、広い画面では左右が空き、段落の末尾に続く「根拠：」のリンクの列が本文と同じ大きさで並んで読みにくかった。
また、repowiki を更新して同梱の CSS が変わっても、ブラウザがキャッシュの古い CSS を使い続け、新しい見た目にならないことがあった。

## What Changes

- 各ページの左に、すべてのページをディレクトリの階層で並べた一覧を置き、今のページに印を付ける。
  一覧では、ディレクトリの `index.md` をディレクトリの名前のリンクにし、ページを持たず一つのディレクトリだけを持つ階層を一行にまとめる
- 各ページの右に、そのページの h2 と h3 の見出しの目次を置く。同じ文言で繰り返される h3 は目次に載せない
- 狭い画面では右の目次を隠し、左の一覧をボタンで開け閉めする
- 判断と文書の記載のブロックの末尾にある「根拠：」「出典：」からのリンクの列を、本文と別の要素に入れ、小さく薄い色で示す
- 同梱の CSS と JavaScript の URL に、内容のハッシュから作った版の印（`?v=<10 桁>`）を付ける
- 本文の文字の大きさと行間、表、コードブロックの見た目を整える

## Non-goals

- LLM が書く本文の言語は変えない。`language` の設定と、見出しなどの決まった文言が日本語であることはそのままにする
- 全文検索、表の並べ替えと絞り込み、テーマの切り替えは作らない（`add-html-viewer` の Non-goals のまま）
- Markdown のページ、`.evidence.json`、`.diagrams.json` の形は変えない。`generate` の出力は変わらない
- 図の描画と操作（拡大縮小、近傍の描き直し）は変えない

## Capabilities

### New Capabilities

なし

### Modified Capabilities

- `html-viewer`: ページの一覧と目次、根拠のリンクの分離、同梱物の版の印の要件を足す

## Impact

- 新設ファイル: なし
- 更新ファイル:
  - `internal/htmlview/htmlview.go`（ページの骨組み、左の一覧、右の目次、根拠のリンクの分離）
  - `internal/htmlview/write.go`（同梱物の版の印 `assetVersion`）
  - `internal/htmlview/assets/viewer.css`（三列の配置、狭い画面、本文の見た目）
  - `internal/htmlview/assets/viewer.js`（左の一覧の開け閉めと、今のページの位置への移動）
  - `internal/htmlview/htmlview_test.go`（`TestBuild_Navigation` を足す）
- golden の再生成: `internal/htmlview/testdata/golden`
- 出力・設定の形の変更: なし（HTML の出力先のファイルの構成は変わらない）
- 後続 proposal への引き継ぎ: 左の一覧はすべてのページに同じものを埋め込むので、ページ数に比例して HTML が大きくなる。
  数千ページの wiki で重くなる場合は、一覧を一つの JavaScript のファイルに分けて読む形に差し替える
