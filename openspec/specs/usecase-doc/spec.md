# usecase-doc Specification

## Purpose
外から呼べる操作と、その処理の流れを設計書「ユースケース」として示す。
入口のノードから呼び出しグラフを辿り、静的に決まらない呼び出しは断定しない。

## Requirements

### Requirement: 入口ごとのユースケース

`main` 関数、HTTP のエンドポイント、CLI のサブコマンド、gRPC のメソッドを起点として、呼び出しグラフを辿った範囲をユースケースの入力にしなければならない（SHALL）。
入口が一つもなければ `design/usecases.md` を作ってはならない（MUST NOT）。
`--no-llm` の場合は、説明を書かずにシーケンス図だけを載せなければならない（SHALL）。

#### Scenario: POST /orders

- **WHEN** `POST /orders` のハンドラが `OrderService.Create` を呼び、それが `Store.Save` を呼ぶ
- **THEN** `design/usecases.md` に `POST /orders` のユースケースがあり、ハンドラ、`OrderService.Create`、`Store.Save` を根拠に処理の流れが書かれる

### Requirement: シーケンス図

ユースケースごとに、入口からの呼び出しをシーケンス図で描かなければならない（SHALL）。
候補の属性を持つ辺は点線で描き、どの実装が呼ばれるかを図の上で断定してはならない（MUST NOT）。
外部パッケージの関数は、呼び出した時点の矢印一つで止めなければならない（SHALL）。

#### Scenario: インターフェース越しの保存

- **WHEN** `OrderService.Create` が `Store` インターフェースの `Save` を呼び、実装が二つある
- **THEN** 図には二つの実装への呼び出しが点線で描かれる

#### Scenario: database/sql の呼び出し

- **WHEN** `sqlStore.Save` が `(*sql.DB).ExecContext` を呼ぶ
- **THEN** 図には `ExecContext` への矢印が一つ描かれ、その先は描かれない

### Requirement: 呼び出しの深さの上限

入口からの呼び出しの深さが上限を超える部分は描かず、上限の位置の関数に「以下省略」と添えて止めなければならない（SHALL）。
上限の初期値は 5 とし、`.repowiki/config.yaml` の `sequence_max_depth` で変えられなければならない（SHALL）。

#### Scenario: 深い呼び出し

- **WHEN** 入口から 8 段の呼び出しが続く
- **THEN** 図は 5 段めまでが描かれ、5 段めの関数に「以下省略」が添えられる

### Requirement: 流れの説明の断定の制限

ユースケースの説明では、候補の辺の先のどの実装が呼ばれるかを断定させてはならない（MUST NOT）。
候補の辺を入力に渡すときは、候補であることを示して渡さなければならない（SHALL）。

#### Scenario: 実装が二つある保存

- **WHEN** 保存の呼び出しが候補の辺で `memStore` と `sqlStore` に分かれる
- **THEN** プロンプトでは二つの辺が候補として示され、説明の指示にどちらかを断定しないことが含まれる
