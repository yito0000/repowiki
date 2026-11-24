# html-viewer Specification

## Purpose
生成済みの wiki（Markdown のページ、`.evidence.json`、`.diagrams.json`）から、図を操作できる閲覧用の静的な HTML を書き出す。
Markdown を正本としたまま、図の拡大縮小、ノードからソースと説明のページへの移動、近傍だけの描き直しを、GitHub の外で使えるようにする。

## Requirements

### Requirement: 生成済みの wiki だけを入力にする

`html` は、wiki の出力先にある Markdown のページ、`.evidence.json`、`.diagrams.json` だけを入力にしなければならない（SHALL）。
リポジトリの解析、LLM の呼び出し、ネットワークへの接続をしてはならない（MUST NOT）。
wiki の出力先のファイルを書き換えてはならない（MUST NOT）。

#### Scenario: Go のツールチェーンも Claude Code もない環境

- **WHEN** `go` と `claude` のどちらのコマンドもない環境で、生成済みの `wiki/` を指定して `repowiki html ./repo --out wiki --dest site` を実行する
- **THEN** `site/` に HTML が書き出され、終了コードは 0 になり、`wiki/` のファイルは一つも変わらない

### Requirement: ページの対応

`.evidence.json` に記録された Markdown のページごとに、拡張子を `.html` に替えた同じパスの HTML を書き出さなければならない（SHALL）。
HTML の出力先の直下には、すべてのページへのリンクをディレクトリの階層に沿って並べた `index.html` を書き出さなければならない（SHALL）。

#### Scenario: パッケージのページ

- **WHEN** `wiki/modules/example.com/mod/pkg/server/index.md` がある wiki から HTML を書き出す
- **THEN** `site/modules/example.com/mod/pkg/server/index.html` ができ、`site/index.html` からそのページへのリンクが辿れる

### Requirement: ページ間のリンク

Markdown のページから wiki の別のページへの相対リンクは、対応する HTML のページへの相対リンクに書き換えなければならない（SHALL）。
リンクの見出しの部分（`#` 以降）は保たなければならない（SHALL）。

#### Scenario: モジュールのページへのリンク

- **WHEN** パッケージのページに、モジュールのページ `../../index.md` へのリンクがある
- **THEN** HTML のパッケージのページでは、そのリンクは `../../index.html` を指す

### Requirement: ソースへのリンク

wiki の外のファイルへの相対リンク（ソースへのリンク）は、HTML の出力先の位置から同じファイルを指す相対リンクに書き換えなければならない（SHALL）。
`--source-url <URL>` を指定した場合は、リポジトリのルートからのパスを `<URL>` の後ろにつないだリンクにしなければならない（SHALL）。
どちらの場合も行番号（`#L<行>`）は保たなければならない（SHALL）。

#### Scenario: 出力先の位置が違う

- **WHEN** リポジトリ直下の `wiki/` から、リポジトリ直下の `build/site/` に HTML を書き出す
- **THEN** `server.go#L12` へのリンクは、`build/site/` のページの位置から `server.go` を指す相対パスに `#L12` を付けたものになる

#### Scenario: GitHub に置く

- **WHEN** `--source-url https://github.com/o/r/blob/abc123/` を指定して HTML を書き出す
- **THEN** `internal/server/server.go#L12` へのリンクは `https://github.com/o/r/blob/abc123/internal/server/server.go#L12` になる

### Requirement: 根拠の種類の印

本文のブロックを `check` と同じ規則で分け、`.evidence.json` に記録された根拠の種類が判断のブロックには「LLM の判断」、
文書の記載のブロックには「文書の記載」と読める印を付けなければならない（SHALL）。
事実のブロックには印を付けてはならない（MUST NOT）。

#### Scenario: 判断の段落

- **WHEN** パッケージ要約の判断の段落と、依存一覧の事実の表の行を持つページを HTML にする
- **THEN** 段落には「LLM の判断」の印が付き、表の行には印が付かない

### Requirement: 一覧にない記述

`.evidence.json` に記録のないブロック（手で書き換えたか足したブロック）は、HTML に書き出したうえで「一覧にない記述」と読める印を付け、
ページのパスと件数を標準エラーに出さなければならない（SHALL）。
この場合も終了コードは 0 にしなければならない（SHALL）。

#### Scenario: 手で段落を足したページ

- **WHEN** 生成後にパッケージのページへ段落を一つ手で足し、HTML を書き出す
- **THEN** 足した段落は「一覧にない記述」の印付きで HTML に現れ、標準エラーにそのページのパスと 1 件が出て、終了コードは 0 になる

### Requirement: 図の描画

Mermaid のコードブロックは、HTML の中で図として描かなければならない（SHALL）。
描いた図は Markdown の記述と同じノードと辺を持たなければならない（SHALL）。

#### Scenario: ジョブの依存の図

- **WHEN** `design/build-deploy.md` のジョブの依存の図を持つ wiki から HTML を書き出し、ブラウザで開く
- **THEN** 図はコードではなく描かれた図として表示され、Markdown の図と同じジョブと矢印を持つ

### Requirement: 図の拡大縮小と移動

すべての図は、ホイールでの拡大縮小、ドラッグでの移動、元の表示に戻す操作ができなければならない（SHALL）。

#### Scenario: 大きな依存の図を拡大する

- **WHEN** アーキテクチャの依存の図の上でホイールを回し、ドラッグしたあと、元に戻す操作をする
- **THEN** 図は拡大されて移動し、元に戻す操作で最初の表示の大きさと位置に戻る

### Requirement: ノードからの移動

図のノードをクリックすると、そのノードのラベル、ソースへのリンク、説明のページがあればそのページへのリンクを表示しなければならない（SHALL）。
ソースへのリンクは、`.evidence.json` の図のブロックに記録された、そのノードの生成時の位置を指さなければならない（SHALL）。
シーケンス図では参加者を、ER 図ではエンティティをノードとして扱わなければならない（SHALL）。

#### Scenario: パッケージのノードをクリックする

- **WHEN** アーキテクチャの依存の図で、パッケージ `internal/server` のノードをクリックする
- **THEN** そのパッケージのソースへのリンクと、HTML のパッケージのページへのリンクが表示される

### Requirement: 近傍だけの描き直し

フローチャート、クラス図、ER 図では、選んだノードから 1 辺または 2 辺で辿れるノードと、その間の辺だけで図を描き直し、
元の図に戻せなければならない（SHALL）。
入れ子の枠を持つフローチャートでは、残したノードを含む枠だけを残さなければならない（SHALL）。
シーケンス図では、近傍だけの描き直しを提供してはならない（MUST NOT）。

#### Scenario: 依存の図の近傍

- **WHEN** 依存の図で `internal/server` のノードを選び、1 辺の近傍だけを描く操作をする
- **THEN** 図は `internal/server` と、それと矢印で直接つながるノードと、その間の矢印だけになり、元に戻す操作で全体の図に戻る

#### Scenario: シーケンス図

- **WHEN** ユースケースのシーケンス図の参加者をクリックする
- **THEN** 参加者のリンクは表示されるが、近傍だけを描く操作は表示されない

### Requirement: 補助データのない図

`.diagrams.json` に記録がないか、記録の内容から組み立てた記述がページの図の記述と一致しない図は、
拡大縮小と移動だけができる図として描き、ページのパスと件数を標準エラーに出さなければならない（SHALL）。

#### Scenario: 手で書き換えた図

- **WHEN** 生成後に図のコードブロックの矢印を一本手で消し、HTML を書き出す
- **THEN** その図は描かれるがノードのクリックと近傍の描き直しはできず、標準エラーにそのページのパスと 1 件が出る

### Requirement: 外部の資源を読まない

書き出した HTML は、HTML の出力先の外にある資源（CDN の JavaScript、Web フォントなど）を読んではならない（MUST NOT）。
図の描画に要るデータはページの中に埋め込み、`file://` で開いても、図の描画と操作がすべて動かなければならない（SHALL）。

#### Scenario: ネットワークのない環境で開く

- **WHEN** ネットワークに接続していない環境で、`site/index.html` をブラウザで `file://` として開き、図を持つページへ移る
- **THEN** 図が描かれ、拡大縮小、ノードのクリック、近傍の描き直しが動く

### Requirement: 決定的な出力

同じ wiki の出力先と同じ指定からは、同じバイト列の HTML の出力を書き出さなければならない（SHALL）。

#### Scenario: 二回続けて書き出す

- **WHEN** wiki を変えずに `repowiki html` を二回実行する
- **THEN** 二回目の実行で HTML の出力先のファイルに差分は生じない

### Requirement: HTML の出力先の片付け

HTML の出力先の直下に目印のファイル `.repowiki-html` を書き出さなければならない（SHALL）。
出力先が空でなく目印もない場合は、何も書かずに 0 以外の終了コードで終わらなければならない（SHALL）。
目印がある場合は、前回書き出したファイルのうち今回作らなかったものを消さなければならない（SHALL）。

#### Scenario: 別の内容のディレクトリを指定する

- **WHEN** 目印のない、ファイルを含むディレクトリを `--dest` に指定する
- **THEN** ファイルは書き出されず、標準エラーに理由が出て、終了コードは 1 になる

#### Scenario: ページが減った

- **WHEN** wiki から `design/database.md` がなくなったあとで、前回と同じ `--dest` に書き出す
- **THEN** `design/database.html` は HTML の出力先から消える
