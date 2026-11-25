# infra-analysis Specification

## Purpose
IaC の定義（Terraform、Kubernetes のマニフェスト、Compose）を読み、リソースとリソース間の参照を構造グラフに入れる。
リポジトリにある定義だけを根拠にし、実環境には接続しない。

## Requirements

### Requirement: Terraform のリソース

Terraform のリソースとデータソースをノードにし、ID は `<モジュールのディレクトリ>#<リソースのアドレス>` としなければならない（SHALL）。
属性の式の中で別のリソースを参照していれば、参照する側から参照される側への辺を入れなければならない（SHALL）。

#### Scenario: サブネットが VPC を参照する

- **WHEN** `infra/main.tf` に `aws_vpc.main` と、`vpc_id = aws_vpc.main.id` を持つ `aws_subnet.a` がある
- **THEN** `infra#aws_vpc.main` と `infra#aws_subnet.a` のノードがあり、`aws_subnet.a` から `aws_vpc.main` への参照の辺がある

#### Scenario: 定義を別のファイルに移す

- **WHEN** 同じモジュールの中で `aws_vpc.main` の定義を `main.tf` から `network.tf` に移す
- **THEN** ノードの ID は `infra#aws_vpc.main` のまま変わらない

### Requirement: 外部のモジュール

Terraform Registry などリポジトリの外から読み込むモジュールは展開せず、呼び出しのノードとして、ソースとバージョンを属性に持たせなければならない（SHALL）。
リポジトリ内のローカルのモジュールは展開しなければならない（SHALL）。

#### Scenario: Registry の VPC モジュール

- **WHEN** `module "vpc" { source = "terraform-aws-modules/vpc/aws" }` がある
- **THEN** モジュールの呼び出しのノードがソースを属性に持って入り、その中のリソースのノードは作られない

### Requirement: 環境ごとの値

`*.tfvars` のファイルごとに、変数の値を環境ごとの属性として持たなければならない（SHALL）。
`count` や `for_each` が変数によって 0 になりうるリソースには、環境ごとの有無を属性に持たせなければならない（SHALL）。

#### Scenario: 環境で台数が違う

- **WHEN** `dev.tfvars` に `instance_count = 1`、`prod.tfvars` に `instance_count = 3` がある
- **THEN** その変数を使うリソースは、`dev` と `prod` それぞれの値を属性に持つ

### Requirement: Kubernetes のリソース

Kubernetes のマニフェストのリソースを `<ファイルのパス>#<Kind>/<名前>` のノードにし、Service のラベルセレクタに一致する Deployment などへの辺と、Ingress から Service への辺を入れなければならない（SHALL）。
Kustomize の overlay は、overlay ごとの差分を属性として持たなければならない（SHALL）。

#### Scenario: Service が Deployment を選ぶ

- **WHEN** `deploy/app.yaml` に `selector: {app: api}` の Service と、`labels: {app: api}` の Deployment `api` がある
- **THEN** Service から `deploy/app.yaml#Deployment/api` への辺がある

### Requirement: Compose のサービス

`docker-compose.yml`（`compose.yaml` を含む）のサービスをノードにし、`depends_on` を辺として入れなければならない（SHALL）。

#### Scenario: api が db に依存する

- **WHEN** `api` のサービスに `depends_on: [db]` がある
- **THEN** `api` のサービスから `db` のサービスへの辺がある

### Requirement: Helm の静的な読み取り

Helm のチャートは、テンプレートを描画せず、`values.yaml` の値と、テンプレートに書かれたリソースの種類を静的に読むだけにしなければならない（SHALL）。
描画しなかったことを、チャートのノードの属性に持たせなければならない（SHALL）。

#### Scenario: Helm のチャート

- **WHEN** `charts/app/` に `Chart.yaml`、`values.yaml`、`templates/deployment.yaml` がある
- **THEN** チャートのノードが、`values.yaml` の値と、テンプレートを描画していないことを属性に持って入る
