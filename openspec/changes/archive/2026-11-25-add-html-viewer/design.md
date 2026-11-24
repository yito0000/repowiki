# Design

## Context

出力形式の判断は [生成する文書](../../../docs/design/documents.md) の「出力形式」と「図と読みやすさ」にある。
そこでは「HTML が必要になったら、Markdown を入力とする既存の静的サイト生成器に任せる」としていた。
この change はその判断を改め、repowiki 自身が閲覧用の HTML を書き出す。理由は Decisions の 1 に書く。

現状の実装で、この設計を縛る事実は次のとおりである。

- 図は `internal/render/mermaid` の関数（`Flowchart`、`NestedFlowchart`、`ERDiagram`、`ClassDiagram`、`SequenceDiagram`）が書き出す。
  図の中の名前は ID の順に `n0`、`g0`、`p0` と振り直すので、Markdown の記述だけからは、どの名前がどのノード ID かを確実には戻せない
- 図のブロックは `internal/designdoc/designdoc.go` の `diagram` で事実のブロックとして積まれ、根拠には図に描いたノードの ID が入る
- ブロックの分割とハッシュは `internal/render/block` にあり、`render` と `check` が同じ規則を使っている
- `render.Write` は、前回の `.evidence.json` にあって今回作らなかった `.md` だけを消す。`.md` 以外のファイルは毎回上書きする
- 一つの図のノード数は `diagram_max_nodes`（既定 30）で畳んでいるので、極端に大きな図はもともと出ない。近傍の描き直しは、30 前後の図を読み解く助けとして使う

## Goals / Non-Goals

**Goals:**

- `html` は wiki の出力先だけを入力にし、Go のツールチェーンも `claude` もない環境（GitHub Pages を作る CI のジョブなど）で動く
- 図のノードと構造グラフのノード ID の対応を、Markdown の記述の解析に頼らず、生成時の事実として受け渡す
- 近傍の描き直しを、Mermaid の構文を JavaScript 側で組み立て直さずに実現する（エスケープの規則を二重に持たない）

**Non-Goals:**

- HTML の見た目を GitHub の Markdown の表示と揃えることは目指さない。読みやすい既定の CSS を一つ持つだけにする
- JavaScript のテストの仕組み（Node.js のテストランナー）は入れない。JavaScript の挙動はブラウザでの確認の手順で確かめる

## Decisions

### 1. 閲覧用の HTML を repowiki 自身が書き出す

**選択肢:**

- (a) 既存の静的サイト生成器（MkDocs と Mermaid のプラグインなど）に Markdown を渡す —
  Pros: 実装がほぼ要らない、検索やテーマが手に入る /
  Cons: 図のノードとノード ID の対応、根拠の種類を知らないので、ノードからの移動も判断の印も作れない。Python や Node.js の環境が要る
- (b) `generate` が Markdown と一緒に HTML も書き出す —
  Pros: コマンドが一つで済む /
  Cons: wiki の出力先に HTML が混ざり、コミットする生成物と差分が膨らむ。`check` の対象と対象外の区別が曖昧になる
- (c) 生成済みの wiki を入力にする `html` サブコマンド ← 採用 —
  Pros: Markdown を正本としたまま、閲覧用の出力を別の場所に作れる。コミットしなくてよい /
  Cons: コマンドが一つ増える。`generate` のあとに `html` を走らせる手順が要る

**採用: (c)**。理由: 図を操作できることの価値の大半は、ノード ID と根拠の一覧を使えることにあり、(a) ではそれが得られない。
(b) は、コミットする生成物と閲覧用の生成物を分けるという方針に反する。

### 2. 図のノードと ID の対応は `.diagrams.json` で受け渡す

**選択肢:**

- (a) `html` が Markdown の Mermaid の記述を解析し、`.evidence.json` の図のブロックの根拠の ID と順番で突き合わせる —
  Pros: `generate` を変えなくてよい /
  Cons: 根拠の ID には辺のないノードが含まれない図もあり、名前の振り順と一致する保証がない。図の種類ごとに Mermaid の構文の解析器が要る
- (b) `html` がリポジトリを解析し直して構造グラフを作る —
  Pros: ノードの属性をすべて使える /
  Cons: Go のツールチェーンと依存のダウンロードが要り、Goals の「wiki の出力先だけを入力にする」を満たせない。生成時とグラフが食い違いうる
- (c) `.evidence.json` の図のブロックに対応表のフィールドを足す —
  Pros: ファイルが増えない /
  Cons: `check` が読む一覧の形が変わり、版の繰り上げと `check` の改修が要る。根拠の一覧に描画のためのデータが混ざる
- (d) `generate` が別のファイル `.diagrams.json` に書き出す ← 採用 —
  Pros: 生成時の事実として正確な対応を渡せる。`.md` と `.evidence.json` を一切変えない /
  Cons: 出力先のファイルが一つ増え、golden も増える

**採用: (d)**。理由: 対応表は図を描いた関数だけが正確に知っている事実であり、そこで書き出すのがいちばん確かである。
`check` の契約に触れずに済む。

### 3. `.diagrams.json` は「持ち主の付いた行の列」で図を表す

図の記述を一行ずつに分け、各行に持ち主（見出し、ノード、辺、枠の開き、枠の閉じ）を付けて記録する。

```json
{
  "version": 1,
  "diagrams": [
    {
      "page": "design/build-deploy.md",
      "hash": "<図のブロックの本文のハッシュ>",
      "kind": "flowchart",
      "nodes": [
        {"alias": "n0", "id": "ci:job:.github/workflows/ci.yaml#build", "label": "build"},
        {"alias": "n1", "id": "ci:job:.github/workflows/ci.yaml#test", "label": "test", "page": "design/build-deploy.md"}
      ],
      "lines": [
        {"text": "flowchart LR"},
        {"text": "  n0[\"build\"]", "node": "n0"},
        {"text": "  n1[\"test\"]", "node": "n1"},
        {"text": "  n1 --> n0", "from": "n1", "to": "n0"}
      ]
    }
  ]
}
```

- 枠の行は `group` に枠の名前と `open` か `close` を持ち、ノードは `group` に属する枠の名前を持つ。枠の親子は `groups` に記録する
- ER 図とクラス図の、複数行にわたるエンティティとクラスの定義は、すべての行を同じノードの持ち主にする
- すべての行の `text` を改行でつなぐと、ページの図の記述とバイト単位で一致する（wiki-output の「補助データから図の記述を組み立て直せる」）
- 近傍の描き直しは、残すノードの行、両端を残す辺の行、残すノードを含む枠（とその祖先）の開きと閉じの行、持ち主のない行だけを、順番を保って選ぶ

**選択肢:**

- (a) ノードと辺の構造だけを記録し、JavaScript が Mermaid の記述を組み立て直す —
  Pros: 記録が小さい /
  Cons: ラベルのエスケープ（`#quot;` など）と図の種類ごとの構文を Go と JavaScript の両方に持つことになり、ずれると図が壊れる
- (b) 持ち主の付いた行の列 ← 採用 —
  Pros: JavaScript は行を選ぶだけで、構文を知らなくてよい。全行の連結がページの記述と一致することを Go のテストで確かめられる /
  Cons: 記述の行がノード数に比例して記録に重複する（図は最大でも 30 ノード程度なので問題にならない）

**採用: (b)**。理由: 構文の知識を Go 側の一か所に閉じ込められ、一致の検査が機械的にできる。

`mermaid` の各関数は、これまでの記述の文字列に代えて、行の列と対応表を持つ値を返す。
記述の文字列はその値から作るので、Markdown に書く記述は変わらない。
`designdoc` の `diagram` はこの値を受け取り、ページに図の補助データとして持たせる。`render.Site.Build` はページの補助データを集めて `.diagrams.json` にする。
ノードの `page` は、`designdoc` がノードの説明のページのパスを知っている場合（パッケージ、テーブル、機能など）だけ埋める。

### 4. 図の描画は Mermaid の JavaScript を同梱して使う

**選択肢:**

- (a) Go で配置を計算して SVG を書き出す —
  Pros: JavaScript への依存がない。描画結果を golden で固定できる /
  Cons: 層状の配置（Sugiyama 法）、ER 図、シーケンス図の描画を自前で持つことになり、実装量が大きすぎる
- (b) CDN から Mermaid を読み込む —
  Pros: 出力が小さい /
  Cons: 閲覧時にネットワークが要り、社内の環境や `file://` で動かない。読み込む版が固定されない
- (c) Mermaid 11.4.1 の `mermaid.min.js` をリポジトリに置いて `go:embed` で埋め込み、HTML の出力先の `assets/` に書き出す ← 採用 —
  Pros: 閲覧時にネットワークが要らない。GitHub と同じ描画系なので、図の見た目が Markdown の表示から大きく変わらない /
  Cons: repowiki のバイナリが約 3 MB 増える。Mermaid の更新は手で行う

**採用: (c)**。理由: 外部の資源を読まないことと、実装の量の両方を満たすのはこれだけである。
Mermaid は MIT ライセンスなので、`LICENSE.mermaid` を同梱して `assets/` にも書き出す。
同梱するファイルは `npm pack mermaid@11.4.1` で取得した `dist/mermaid.min.js` とし、取得元と SHA-256 を `internal/htmlview/assets/README.md` に記録する。
ネットワークに出るのはこの取得の一回だけで、repowiki の実行時と閲覧時には出ない。

### 5. ノードのクリックは図の種類ごとに SVG の要素から引く

Mermaid の `click` の指示は、フローチャートとクラス図にはあるが、ER 図とシーケンス図にはない。
そこで、`viewer.js` は描画後の SVG から、図の中の名前（`n0`、`p0` など）に対応する要素を図の種類ごとの規則で探し、クリックの処理を付ける。
この規則は `viewer.js` の一つの関数にまとめ、Mermaid の版に結び付いた部分として扱う。

`click` の指示を記述に足す案も検討したが、`securityLevel: "loose"` が要り、ER 図とシーケンス図には使えないので採らない。
描画は `securityLevel: "strict"` のままにする。

### 6. Markdown から HTML への変換は、ブロックの分割と小さなインラインの変換で行う

**選択肢:**

- (a) goldmark などの Markdown のライブラリで変換する —
  Pros: 手で書いた任意の構文も変換できる /
  Cons: 依存が増える。変換後の要素と `.evidence.json` のブロックの対応を取るには、結局ブロックの分割と同じ規則で突き合わせる必要がある
- (b) `internal/render/block` で分割し、ブロックごとに HTML の要素を作る。インラインは render が書く範囲（リンク、コードスパン、強調、バックスラッシュのエスケープ）だけを変換する ← 採用 —
  Pros: 依存が増えない。ブロックのハッシュから根拠の種類を引く処理と、変換が同じ分割の上に乗る /
  Cons: 手で書いた範囲外の構文（画像、脚注など）は文字のまま出る

**採用: (b)**。理由: 根拠の種類の印と「一覧にない記述」の印は、ブロック単位の突き合わせが前提であり、分割を二重に持たない方が確かである。
範囲外の構文は文字としてエスケープして出すので、表示が崩れても内容は欠けない。

### 7. リンクの書き換え

ページの中の相対リンクは、wiki の出力先でのページの位置から解決して、ファイルシステム上のパスにする。

1. 解決したパスが wiki の出力先の中にあり `.md` で終われば、対応する HTML のページへの、HTML の出力先での相対リンクにする
2. リポジトリのルートの中にあれば、ソースへのリンクとして扱う。`--source-url` があれば `<URL>` にリポジトリのルートからのパスをつなぎ、なければ HTML の出力先のページの位置からの相対リンクにする
3. どちらでもない相対リンクと、スキームを持つリンクはそのまま残す

`#` 以降（行番号と見出し）は、どの場合もそのまま付け直す。
リポジトリのパスを位置引数に取るのは、2 の判定とリポジトリのルートからのパスを求めるためだけで、解析はしない。

### 8. 図のデータはページに埋め込み、パンとズームは自前で書く

`fetch` は `file://` で動かないので、ページの図の記録は `<script type="application/json">` としてページに埋め込む。
パンとズームは、SVG の `viewBox` を書き換える 100 行程度の処理を `viewer.js` に書く。
svg-pan-zoom などのライブラリを同梱する案もあるが、必要な操作（ホイール、ドラッグ、元に戻す）が少ないので、同梱物を増やさない。

### 9. HTML の出力先は目印のファイルで管理する

`--dest` に既存の別の内容のディレクトリを渡して消してしまう事故を避けるため、`.repowiki-html` を書き、そこに前回書き出したファイルの一覧を記録する。
目印のない空でないディレクトリには書かない。目印があれば、一覧にあって今回作らなかったファイルを消し、空になったディレクトリを消す。
`render.Write` の、前回の一覧にある不要なファイルを消すという振る舞いに揃える。

### 10. サブコマンドの名前は `html` にする

`export --format html` は将来ほかの形式を足す余地を残せるが、いまほかの形式の予定はない。
`serve` は変更の監視とサーバを含意するので Non-goals と食い違う。
したがって、出力の形式を名前にした `html` にする。

### LLM への影響

LLM の呼び出し、回数、費用、キャッシュキーは変わらない。
`.diagrams.json` は `render` が構造グラフから書き出すもので、LLM の入力にも出力にも入らない。

## Risks / Trade-offs

- [Risk] Mermaid の版を上げると、SVG の要素の構造が変わってノードのクリックが効かなくなる → 版を 11.4.1 に固定し、要素を探す規則を `viewer.js` の一か所にまとめる。版を上げるときの確認の手順を `internal/htmlview/assets/README.md` に書く
- [Risk] GitHub の Mermaid の版と描画が少し違い、同じ記述でも配置が変わる → 図の中身（ノードと辺）は同じであり、配置の違いは許容する。spec でも配置の一致は求めない
- [Risk] `viewer.js` の挙動は `go test` で確かめられない → `html` の golden で HTML と埋め込みデータを固定し、JavaScript の挙動はブラウザでの確認の手順を tasks に入れる
- [Risk] 手で書いた Markdown の、render が書かない構文が文字のまま出る → 範囲外の構文はエスケープして出し、内容は欠けない。`check` も手で書き換えたブロックとして報告するので、利用者は気付ける
- [Risk] バイナリが約 3 MB 増える → `html` を使わない利用者にも負担がかかるが、ビルドタグで外すほどの大きさではないので、そのまま埋め込む
- [Risk] 古い版の `generate` で作った wiki には `.diagrams.json` がない → すべての図を拡大縮小だけの図として描き、`generate` をし直すよう一度だけ警告する
- [Risk] `.diagrams.json` の行の分け方と、記述の文字列の作り方がずれて一致しなくなる → 記述の文字列を行の列から作るように実装を一本化し、一致を全図の種類について単体テストで確かめる

## Migration Plan

- 既存の wiki は、次に `generate` を実行したときに `.diagrams.json` が増えるだけで、`.md` と `.evidence.json` は変わらない
- `check` の振る舞いは変わらないので、CI の設定の変更は要らない
- `docs/design/documents.md` の「出力形式」の「HTML が必要になったら…」の一文を、`html` サブコマンドの説明に改める
- 戻す場合は `html` サブコマンドと `.diagrams.json` の書き出しを外せばよく、wiki の正本には影響しない

## 実装メモ

- `mermaid` の各図の関数は、従来の記述の文字列を返す関数を残し、図の値を返す関数（`FlowchartDiagram`、`NestedFlowchartDiagram`、`ERDiagramOf`、`ClassDiagramOf`、`SequenceDiagramOf`）を足した。文字列の関数は図の値の `Source()` を返すだけにし、記述の作り方を一本にした
- 図の値はブロック（`block.Block.Diagram`）に持たせて `finalize` を通し、`Build` が書き出したブロックのハッシュと組にして `.diagrams.json` にする。`Markdown()` と `Hash()` は `Diagram` を見ないので、ページと `.evidence.json` は変わらない
- 近傍の行の選び方は `mermaid.Diagram.Select` に置き、`render.DiagramRecord.Neighborhood` と `viewer.js` の `selectLines` が同じ規則に従う
- `add-product-overview` で wiki の直下に `index.md`（プロダクト概要）ができたため、`index.html` はプロダクト概要のページになる。spec の「すべてのページへのリンクを階層に沿って並べた `index.html`」は、その末尾に「ページの一覧」の節を足して満たす。`index.md` がない wiki では、一覧だけの `index.html` を作る
- プロダクト概要のモジュール間の依存の図も `.diagrams.json` に記録し、モジュールのノードにモジュールのページを付ける
- `generate` の「wrote N pages」は `.evidence.json` と `.diagrams.json` を数えない
- 6.4 のブラウザでの確認は、Claude Code のデスクトップアプリ内ブラウザが `file://` を開けないため、HTML の出力先を `python -m http.server`（127.0.0.1）で配って行った。ページは図のデータを埋め込み `fetch` を使わないので、`file://` と振る舞いは変わらない。ネットワークの記録で、出力先の外への読み込みがないことを確かめた（ネットワークの切断はしていない）
- 確認で見つけて直したこと：
  - `pointerdown` でポインタを捕捉すると、ノードの `click` がキャンバスに向かうので、捕捉はドラッグが始まってからにした
  - Mermaid の既定の上限（記述 50000 文字、辺 500 本）を超えるシーケンス図が「上限を超えた」の図に置き換わるので、`maxTextSize` と `maxEdges` を広げた
  - HTML の出力先とリポジトリが別のドライブにあると相対パスを作れないので、ソースへのリンクを `file:///` の URL にする
- 同梱物は `.gitattributes` で改行の変換から外した（SHA-256 と書き出すバイト列を環境によらず保つため）
