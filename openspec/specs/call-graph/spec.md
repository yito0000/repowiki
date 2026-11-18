# call-graph Specification

## Purpose
型解決済みの呼び出しグラフを構築し、`calls` の辺として構造グラフに入れる。
インターフェース越しの呼び出しは候補として区別し、どの実装が呼ばれるかを断定しない。

## Requirements

### Requirement: 呼び出しの辺

リポジトリ内の関数とメソッドから、呼び出し先の関数とメソッドへの `calls` の辺を構造グラフに入れなければならない（SHALL）。
呼び出し先がリポジトリの外の関数であっても、辺の始点がリポジトリ内であれば入れなければならない（SHALL）。

#### Scenario: 直接の呼び出し

- **WHEN** `cmd/app#main` が `internal/core#Run` を呼ぶ
- **THEN** `cmd/app#main` から `internal/core#Run` への `calls` の辺がある

### Requirement: インターフェース越しの呼び出しの候補

インターフェースのメソッドを通した呼び出しの辺には、「候補」の属性を付けなければならない（SHALL）。
直接の呼び出しの辺に「候補」の属性を付けてはならない（MUST NOT）。

#### Scenario: 実装が二つあるインターフェース

- **WHEN** `Run` が `Store` インターフェースの `Save` を呼び、`Store` の実装が `memStore` と `sqlStore` の二つある
- **THEN** `Run` から `memStore.Save` と `sqlStore.Save` への辺はどちらも候補の属性を持つ

### Requirement: 構築の段階の選択

既定では VTA で呼び出しグラフを作らなければならない（SHALL）。
`--callgraph=cha` が指定された場合、または SSA の関数の数が閾値を超えた場合は、CHA で止めなければならない（SHALL）。
CHA で止めたことは、生成のログに理由と一緒に出さなければならない（SHALL）。

#### Scenario: CHA を指定する

- **WHEN** `--callgraph=cha` を指定して生成する
- **THEN** 呼び出しグラフは CHA で作られ、ログにそのことが出る

#### Scenario: 大きなリポジトリ

- **WHEN** SSA の関数の数が閾値を超えるリポジトリを、`--callgraph` を指定せずに生成する
- **THEN** 呼び出しグラフは CHA で作られ、ログに関数の数が閾値を超えたことが出る

### Requirement: 構築の段階と出力の再現性

呼び出しグラフの構築の段階（VTA か CHA か）は、キャッシュキーの共通の項目に含めなければならない（SHALL）。

#### Scenario: 段階を変える

- **WHEN** 前回 VTA で生成したリポジトリを、`--callgraph=cha` で生成し直す
- **THEN** 呼び出しグラフを入力に使う要約とページは作り直される
