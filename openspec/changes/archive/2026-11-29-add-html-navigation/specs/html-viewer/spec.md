## ADDED Requirements

### Requirement: ページの一覧と目次

各ページの HTML には、wiki のすべてのページをディレクトリの階層に沿って並べた一覧を、本文と別の領域に置かなければならない（SHALL）。
一覧では、今のページの項目に印を付けなければならない（SHALL）。
一覧では、ディレクトリの `index.md` をディレクトリの名前のリンクにし、ページを持たず一つのディレクトリだけを持つ階層を一つの項目にまとめなければならない（SHALL）。
各ページの HTML には、そのページの h2 と h3 の見出しへのリンクを並べた目次を置かなければならない（SHALL）。
同じ文言で二回以上現れる h3 は目次に載せてはならない（MUST NOT）。載せる見出しが一つ以下なら目次を置いてはならない（MUST NOT）。

#### Scenario: パッケージのページから別のページへ移る

- **WHEN** `wiki/modules/example.com/mod/pkg/core/index.md` と `wiki/design/architecture.md` を持つ wiki から HTML を書き出し、`core/index.html` を開く
- **THEN** 一覧の `core` の項目に今のページの印が付き、一覧から `design/architecture.html` へのリンクが辿れる

#### Scenario: 一段ずつ続くディレクトリ

- **WHEN** ページを持たない `modules/` と `example.com/` の下に、`index.md` を持つ `mod/` がある
- **THEN** 一覧では `modules/example.com/mod` が一つの項目になり、`mod/index.html` へのリンクになる

#### Scenario: 繰り返される小見出し

- **WHEN** ビジネスロジックのページに、規則ごとの h2 と、それぞれの下に「この規則を通るユースケース」の h3 がある
- **THEN** 目次には規則の h2 が並び、「この規則を通るユースケース」は載らない

### Requirement: 狭い画面での表示

画面の幅が狭い場合は、本文の幅を保つために目次を隠し、ページの一覧はボタンで開け閉めできなければならない（SHALL）。

#### Scenario: スマートフォンの幅で開く

- **WHEN** 幅 375px の画面で HTML のページを開き、上の帯のボタンを押す
- **THEN** 本文が画面の幅で表示され、ボタンを押すとページの一覧が開き、一覧のリンクを押すと一覧が閉じる

### Requirement: 根拠のリンクの分離

判断と文書の記載の印を付けるブロックでは、本文の末尾の「根拠：」か「出典：」から後ろのリンクの列を、本文と別の要素に入れなければならない（SHALL）。
リンクの列の文言とリンク先は変えてはならない（MUST NOT）。

#### Scenario: 判断の段落

- **WHEN** 「core does the work. 根拠：[`Run`](core.go#L1)」という判断の段落を持つページを HTML にする
- **THEN** 「core does the work.」は段落の本文に、「根拠：」と `Run` へのリンクは本文と別の要素に入る

### Requirement: 同梱物の版の印

ページから同梱の CSS と JavaScript を読む URL には、それらの内容から決まる版の印を付けなければならない（SHALL）。
同じ版の repowiki と同じ wiki からは、同じ印を付けなければならない（SHALL）。

#### Scenario: repowiki を更新して書き出し直す

- **WHEN** 同梱の CSS が変わった版の repowiki で、前と同じ `--dest` に HTML を書き出し直す
- **THEN** ページが読む CSS の URL の印が前と変わり、ブラウザはキャッシュの古い CSS を使わない
