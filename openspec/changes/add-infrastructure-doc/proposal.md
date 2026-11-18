# Proposal

## Why

インフラ構成図は、初めて触れる開発者が「どんな構成で動くか」をつかむ入口になる。
IaC に書かれたリソースと参照関係から描けば、手で描いた構成図のように実態から離れていくことを避けられる
（[設計書ごとの抽出](../../../docs/design/design-docs.md)）。
roadmap の五番めの項目である。

## What Changes

- `internal/analyze/infra` を新設し、Terraform のリソースと、属性の中で別のリソースを参照する関係を構造グラフに入れる。
  ID はモジュールのディレクトリとリソースのアドレスで作る
- Kubernetes のマニフェスト（Service、Deployment、Ingress など）と、ラベルセレクタによる対応を入れる
- `docker-compose.yml` のサービスと依存（`depends_on`）を入れる
- 外部のモジュールは展開せず、呼び出しのノードとして残す。Helm は `values.yaml` とテンプレートの静的な読み取りにとどめる
- `design/infrastructure.md` を作る。ネットワーク構成図を一枚にし、環境ごとの値の違いは表で注記する。
  環境によってリソースの有無が変わる場合に限り、環境ごとに図を分ける
- ページの冒頭に、IaC が意図している構成であり実環境の状態ではないことを書く

## Non-goals

- 実環境の状態の読み取り（`terraform state`、クラウドの API、`kubectl`）。ネットワークに出ない
- 外部のモジュール（Terraform Registry、Git の参照）のダウンロードと展開
- Helm のテンプレートの描画と、Kustomize の `helmCharts` の展開
- Pulumi、CloudFormation、CDK の読み取り
- 費用の見積もりやセキュリティの評価

## Capabilities

### New Capabilities

- `infra-analysis`: Terraform、Kubernetes、Compose の定義を読み、リソースと参照関係を構造グラフに入れる
- `infrastructure-doc`: 設計書「インフラ構成」のページの中身を扱う

### Modified Capabilities

なし

## Impact

- 新設ファイル:
  - `internal/analyze/infra/terraform.go`、`internal/analyze/infra/kubernetes.go`、`internal/analyze/infra/compose.go`、`internal/analyze/infra/helm.go`
  - `internal/analyze/infra/infra.go`（`Analyze` の入口）と、各 `_test.go`、`internal/analyze/infra/testdata/`
  - `internal/designdoc/infrastructure.go`（インフラ構成のページ）、`internal/summarize/infrastructure.go`（リソースの説明の呼び出し）
- 更新ファイル:
  - `internal/graph/graph.go`、`internal/graph/data.go`、`internal/graph/id.go`（ノードの種類 `infra-resource`、`infra-module-call`、辺の種類 `infra-ref`、`selects`）
  - `cmd/repowiki/check.go` の `analyzeRepo`（infra の解析を呼ぶ）、`cmd/repowiki/llm.go`（説明の呼び出し）
  - `internal/render/site.go`（`infrastructure.md` を足す）、`internal/render/mermaid/mermaid.go`（入れ子の枠の描画）
  - `README.md`（構成の一覧と出力されるページ）
  - `go.mod`、`go.sum`（`github.com/hashicorp/hcl/v2` を追加）
- golden の再生成: `internal/designdoc/testdata/infrastructure.md` を新設する。`internal/render/testdata/golden` は変わらない
- 出力・設定の形の変更: wiki に `design/infrastructure.md` が増える。`.repowiki/` の設定項目は増えない
- 後続 proposal への引き継ぎ:
  - Compose のサービスのノードは `add-product-overview` の入口の一覧の手がかりに使える
  - 外部のモジュールの展開は、ダウンロードの是非を design で決める別の change に残す
- 前提：実装済みの縦切りの五つの change
