# Proposal

## Why

生成する wiki は Markdown のディレクトリで、図は Mermaid のコードブロックとして書いている。
この形は GitHub 上でそのまま読め、`check` がブロックを読み直して検査できるので、正本としては変えない。
一方で、図の読みやすさには Markdown の範囲では越えられない限界がある。
アーキテクチャの依存の図や ER 図はノードが数十を超えると自動配置が崩れ、全体を一度に見ても読めない。
GitHub は Mermaid の `click` を無効にしているので、図のノードからソースや説明のページへも飛べない。
根拠の一覧 `.evidence.json` と構造グラフのノード ID はすでにあるので、それを使えば、図を操作できる閲覧用の HTML を Markdown とは別に書き出せる。

## What Changes

- `repowiki html <リポジトリのパス> --out <wiki の出力先> --dest <HTML の出力先>` を足す。
  出力先の Markdown と `.evidence.json`、新設する `.diagrams.json` だけを読み、閲覧用の静的な HTML を書き出す。リポジトリの解析も LLM の呼び出しもしない
- `generate` は、図のブロックごとに、図の中の名前（`n0` など）と構造グラフのノード ID の対応、ノードと辺ごとの記述の行を
  `.diagrams.json` に書き出す。Markdown のページと `.evidence.json` の内容は変えない
- HTML の図は、拡大縮小と移動、ノードのクリックでソースと説明のページへのリンクを出すこと、
  ノードを選んでその近傍（1〜2 辺）だけを描き直すことができる
- HTML の本文は、`.evidence.json` の根拠の種類を使い、LLM の判断と文書の記載のブロックに印を付ける
- HTML は `file://` で開いても動くよう、外部の資源を読まず、必要な JavaScript と CSS を出力先に同梱する
- `--source-url` を指定すると、ソースへのリンクを、リポジトリ内の相対パスから指定した URL の下へのリンクに書き換える（GitHub Pages などに置く場合）

## Non-goals

- Markdown を正本とする方針と、`wiki-output` の既存の要件（ブロックの分け方、根拠を埋め込まない、図は構造グラフから描く）は変えない
- `check` の検査対象を HTML や `.diagrams.json` に広げない。`check` は従来どおり Markdown と `.evidence.json` だけを見る
- ローカルの HTTP サーバ（`repowiki serve`）、変更の監視と自動の再生成は作らない。静的なファイルなので、既存の任意のサーバで配れる
- GitHub Pages などへの配備の手順やワークフローは作らない（README に例を載せるだけにする）
- 全文検索、表の並べ替えと絞り込み、テーマの切り替えは作らない
- 大きなグラフ向けの別の配置アルゴリズム（ELK など）は入れない。近傍だけを描き直す操作で代える
- シーケンス図の近傍の描き直しはしない（呼び出しの順に意味があり、一部を抜くと誤読を招くため）。拡大縮小と参加者のクリックだけを対象にする

## Capabilities

### New Capabilities

- `html-viewer`: 生成済みの wiki から、図を操作できる閲覧用の静的な HTML を書き出す

### Modified Capabilities

- `wiki-output`: 図のブロックの補助データ `.diagrams.json` を出力先に書き出す要件を足す
- `cli`: `html` サブコマンドを足す

## Impact

- 新設ファイル:
  - `cmd/repowiki/html.go`（`html` サブコマンドのフラグの解釈と実行）
  - `cmd/repowiki/html_test.go`
  - `internal/render/diagrams.go`（`.diagrams.json` の型、決定的な直列化、読み取り、記述の組み立て直し）
  - `internal/render/diagrams_test.go`
  - `internal/htmlview/htmlview.go`（ページのブロックを HTML に組み立てる、リンクの書き換え、索引のページ）
  - `internal/htmlview/inline.go`（render が書く範囲のインラインの構文を HTML にする）
  - `internal/htmlview/write.go`（HTML の出力先への書き出しと、前回の出力の片付け）
  - `internal/htmlview/htmlview_test.go`、`internal/htmlview/inline_test.go`
  - `internal/htmlview/assets/viewer.js`、`internal/htmlview/assets/viewer.css`
  - `internal/htmlview/assets/mermaid.min.js`、`internal/htmlview/assets/LICENSE.mermaid`（Mermaid 11.4.1 を同梱）
  - `internal/htmlview/assets/README.md`（同梱物の取得元、SHA-256、版を上げるときの確認の手順）
  - `internal/htmlview/testdata/golden/`（HTML の golden）
- 更新ファイル:
  - `internal/render/mermaid/mermaid.go`（各図の関数が、記述と一緒にノード、辺、枠ごとの行と ID の対応を返す）
  - `internal/render/mermaid/mermaid_test.go`
  - `internal/designdoc/designdoc.go`（`diagram` が図の補助データをページに持たせる）
  - `internal/designdoc/architecture.go`、`builddeploy.go`、`buildsteps.go`、`database.go`、`domain.go`、`infrastructure.go`、`usecase.go`
    （図の関数の戻り値の変更に合わせる。ノードに説明のページがあればそのパスを渡す）
  - `internal/render/site.go`（`Build` が `.diagrams.json` を出力のファイルに加える）
  - `cmd/repowiki/main.go`（使い方の文言と `html` の振り分け）
  - `README.md`（`html` の使い方、フラグの表、GitHub Pages に置く例）
  - `docs/design/documents.md`（「出力形式」の、HTML は既存の静的サイト生成器に任せるという一文を、`html` サブコマンドの説明に改める）
- golden の再生成:
  - `internal/render/testdata/golden`、`internal/render/testdata/golden_llm`（`.diagrams.json` が増える。既存の `.md` と `.evidence.json` は変わらないことを確かめる）
  - `internal/designdoc/testdata`（図の補助データを含めた golden にする場合のみ。Markdown の内容は変わらない）
- 出力・設定の形の変更:
  - wiki の出力先の直下に `.diagrams.json` が増える。ページのパスと `.repowiki/*.yaml` は変わらない
  - HTML の出力先は新設で、`<dest>/<ページのパス>.html`（`.md` を `.html` に替えたもの）、`<dest>/index.html`、`<dest>/assets/`、`<dest>/.repowiki-html` を置く
- 依存: Go のモジュールの依存は増やさない。Mermaid の JavaScript はリポジトリに置いて埋め込む（ネットワークには出ない）
- 後続 proposal への引き継ぎ:
  - 大きなグラフ向けの配置（`@mermaid-js/layout-elk` の同梱）は、近傍の描き直しで足りない場合の差し替え点として残す。`viewer.js` の描画の呼び出しを一か所にまとめておく
  - `repowiki serve`（変更の監視と再生成）を作る場合は、`internal/htmlview` の書き出しをそのまま使える
  - 全文検索を足す場合は、`html` がページの本文の索引（JSON）を `assets/` に書き出す形で足せる
