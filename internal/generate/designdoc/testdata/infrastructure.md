# インフラ構成

このページは、リポジトリにある IaC の定義（Terraform、Kubernetes のマニフェスト、Compose、Helm のチャート）から読み取った、意図している構成を示す。実環境の状態（`terraform state`、クラウドの API、`kubectl` で見える状態）ではなく、定義の外で変えたリソースは載らない。

## ネットワーク構成図

環境によってリソースの有無が変わるので、環境ごとに図を分ける。

### dev

```mermaid
flowchart TB
  subgraph g1["aws_vpc.main"]
    subgraph g0["aws_subnet.a"]
      n0["aws_instance.app（複数）"]
    end
  end
  n1["data.aws_ami.ubuntu"]
  n2["module.vpc（外部）"]
  n3["aws_security_group.web"]
  n0 --> n1
```

### prod

```mermaid
flowchart TB
  subgraph g1["aws_vpc.main"]
    subgraph g0["aws_subnet.a"]
      n0["aws_instance.app（複数）"]
    end
  end
  n1["aws_wafv2_web_acl.main"]
  n2["data.aws_ami.ubuntu"]
  n3["module.vpc（外部）"]
  n4["aws_security_group.web"]
  n0 --> n2
```

## 環境ごとの違い

| リソース | 属性 | 既定 | dev | prod |
| --- | --- | --- | --- | --- |
| `aws_instance.app` | `count` |  | `1` | `3` |
| `aws_instance.app` | `instance_type` |  | `t3.micro` | `m5.large` |
| `aws_wafv2_web_acl.main` | `count` |  | `0` | `1` |
| `aws_wafv2_web_acl.main` | 有無 |  | なし | あり |

## 図に含まれないもの

- 外部のモジュール [`module.vpc`](infra/main.tf)（`terraform-aws-modules/vpc/aws` `5.0.0`）は展開しておらず、中のリソースは図に含まれない

## リソースの一覧

### Terraform

| 種類 | 名前 | 定義 | 主な属性 |
| --- | --- | --- | --- |
| aws_instance | `aws_instance.app` | [infra/main.tf](infra/main.tf) |  |
| aws_security_group | `aws_security_group.web` | [infra/modules/net/main.tf](infra/modules/net/main.tf) | `name = web` |
| aws_subnet | `aws_subnet.a` | [infra/main.tf](infra/main.tf) | `cidr_block = 10.0.1.0/24` |
| aws_vpc | `aws_vpc.main` | [infra/network.tf](infra/network.tf) | `cidr_block = 10.0.0.0/16` |
| aws_wafv2_web_acl | `aws_wafv2_web_acl.main` | [infra/main.tf](infra/main.tf) | `name = waf` |
| data.aws_ami | `data.aws_ami.ubuntu` | [infra/main.tf](infra/main.tf) | `most_recent = true` |
| module | `module.vpc` | [infra/main.tf](infra/main.tf) | `terraform-aws-modules/vpc/aws` `5.0.0` |
