# infrastructure-doc Specification

## Purpose
設計書「インフラ構成」のページの中身を定める。
IaC が意図する構成をネットワーク構成図とリソースの一覧で示し、取りこぼしうる部分はそのことを明記する。

## Requirements

### Requirement: インフラ構成のページ

インフラのリソースのノードが一つ以上あれば `design/infrastructure.md` を作り、なければ作ってはならない（MUST NOT）。
ページの冒頭に、IaC が意図している構成であり実環境の状態ではないことを書かなければならない（SHALL）。

#### Scenario: Terraform を持つリポジトリ

- **WHEN** Terraform の定義を持つリポジトリで生成する
- **THEN** `design/infrastructure.md` の冒頭に、実環境の状態ではないことが書かれている

### Requirement: ネットワーク構成図

ネットワーク構成図をフローチャートで描き、VPC やサブネット、Kubernetes の名前空間を入れ子の枠にしなければならない（SHALL）。
図の矢印は、構造グラフのリソースの参照の辺に対応しなければならない（SHALL）。

#### Scenario: サブネットの中のインスタンス

- **WHEN** インスタンスがサブネットを参照し、サブネットが VPC を参照する
- **THEN** 図ではインスタンスがサブネットの枠の中に、サブネットが VPC の枠の中に描かれる

### Requirement: 環境ごとの違い

環境ごとに値だけが違う場合は、図を一枚にし、違う値を環境ごとの表で注記しなければならない（SHALL）。
環境によってリソースの有無が変わる場合に限り、環境ごとに図を分けなければならない（SHALL）。

#### Scenario: 台数だけが違う

- **WHEN** `dev` と `prod` でインスタンスの台数だけが違う
- **THEN** 図は一枚で、台数の違いが表で載る

#### Scenario: prod にだけある WAF

- **WHEN** WAF のリソースの `count` が `prod` でだけ 1 になる
- **THEN** `dev` と `prod` で図が分かれ、WAF は `prod` の図にだけ描かれる

### Requirement: 取りこぼしの明記

展開しなかった外部のモジュール、描画しなかった Helm のチャートがあれば、それぞれをページに一覧で書き、中のリソースが図に含まれないことを書かなければならない（SHALL）。

#### Scenario: Registry のモジュールを使う

- **WHEN** Terraform が Registry の VPC モジュールを使う
- **THEN** ページに、そのモジュールを展開しておらず、中のリソースが図に含まれないことが書かれる

### Requirement: リソースの一覧と説明

リソースの一覧を種類ごとに事実として書き、主要なリソースの役割の説明を LLM に書かせて表の説明の列に入れなければならない（SHALL）。

#### Scenario: --no-llm

- **WHEN** `generate --no-llm` を実行する
- **THEN** リソースの一覧と図は載り、説明の列は載らない
