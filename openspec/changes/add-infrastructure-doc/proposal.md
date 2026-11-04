# Proposal

## Why

インフラ構成図は、初めて触れる開発者が「どんな構成で動くか」をつかむ入口になる。
IaC に書かれたリソースと参照関係から描けば、手で描いた構成図のように実態から離れていくことを避けられる（[設計書ごとの抽出](../../../docs/design/design-docs.md)）。
roadmap の五番めの項目である。

## What Changes

- `internal/analyze/infra` を新設し、Terraform のリソースと、属性の中で別のリソースを参照する関係を構造グラフに入れる。ID はモジュールのディレクトリとリソースのアドレスで作る
- Kubernetes のマニフェスト（Service、Deployment、Ingress など）と、ラベルセレクタによる対応を入れる
- `docker-compose.yml` のサービスと依存（`depends_on`）を入れる
- 外部のモジュールは展開せず、呼び出しのノードとして残す。Helm は `values.yaml` とテンプレートの静的な読み取りにとどめる
- `design/infrastructure.md` を作る。ネットワーク構成図を一枚にし、環境ごとの値の違いは表で注記する。環境によってリソースの有無が変わる場合に限り、環境ごとに図を分ける
- ページの冒頭に、IaC が意図している構成であり実環境の状態ではないことを書く

## Capabilities

### New Capabilities

- `infra-analysis`: Terraform、Kubernetes、Compose の定義を読み、リソースと参照関係を構造グラフに入れる
- `infrastructure-doc`: 設計書「インフラ構成」のページの中身を扱う

### Modified Capabilities

なし

## Impact

- 新規パッケージ：`internal/analyze/infra`
- 依存：HCL の読み取りに `github.com/hashicorp/hcl/v2` を追加する
- `internal/graph`：インフラのリソースのノードの種類と属性、参照の辺を足す
- 前提：縦切りの五つの change
