# Design

## Context

判断は [設計書ごとの抽出](../../../docs/design/design-docs.md) の「インフラ構成」にある。
図の大きさの上限は `.repowiki/config.yaml` の `diagram_max_nodes`（既定 30）を使う。

## Goals / Non-Goals

**Goals:**

- IaC の定義だけから、リソースと参照関係を事実として描く
- ファイルを移しても根拠の ID が変わらないようにする

**Non-Goals:**

- proposal の Non-goals のとおり。実環境とネットワークには触れない

## Decisions

### Terraform は `hashicorp/hcl/v2` で読む

**選択肢:**

- (a) `terraform show -json` や `terraform graph` を使う — Pros: 正確 / Cons: `terraform init` でプロバイダとモジュールのダウンロードが要る
- (b) `github.com/hashicorp/hcl/v2` で HCL を読み、式の中の参照を辿る ← 採用 — Pros: ネットワークに出ず、参照の位置もわかる / Cons: `count`、`for_each`、動的なブロックは評価しきれない
- (c) 自前のパーサ — Pros: 依存が増えない / Cons: HCL の式の構文が広く、保守が重い

**採用: (b)**。理由: 解析対象の依存をダウンロードしない方針に合い、参照の抽出に必要な API（式の変数の走査）を持つため。
`count` と `for_each` は `*.tfvars` の値から決まる範囲だけを評価し、決まらなければ属性に「環境による」と残す。

### ID はモジュールのディレクトリとリソースのアドレスで作る

ファイル名を ID に含めると、定義を別のファイルに移しただけで根拠が消える。
Terraform はディレクトリが一つのモジュールなので、`<ディレクトリ>#<リソースのアドレス>` にする。
Kubernetes は `<名前空間>/<種類>/<名前>`、Compose は `<ファイル>#services.<名前>` にする。

### 図は Mermaid の `flowchart` の `subgraph` で入れ子の枠を描く

`architecture-beta` も検討したが、GitHub の描画の対応が安定していないので使わない。
VPC、サブネット、名前空間を `subgraph` にし、ノードは ID の順に並べて出力を安定させる。

### 呼び出し回数・費用・キャッシュキー

- リソースの説明の列だけを LLM に書かせる。呼び出しはページごとに一回（環境ごとに図を分けても一回）
- モデルは `page` の段階（既定 Opus）を使う
- キャッシュキーは、共通の部品に、インフラのリソースとモジュールの呼び出しのノードの内容ハッシュを加えて作る
- 利用上限で止まったときは、残りの呼び出しの数に説明の分を足して出す
- `--no-llm` では説明の列を空にし、図、環境ごとの違いの表、取りこぼしの一覧は事実だけで出す

## Risks / Trade-offs

- [`for_each` で作るリソースの数が環境の値で決まり、図に描けない] → 一つのノードにまとめ、「環境により複数」と注記する
- [Registry のモジュールの中身が描けず、図が実際より小さく見える] → 取りこぼしの一覧に呼び出しを載せ、冒頭の注記で意図した構成であることを示す
- [Kubernetes のマニフェストが多く、図のノード数の上限を超える] → 名前空間の単位に畳み、畳んだことを図の下に書く
- [`hcl/v2` の追加で依存が増える] → 使うのは `hclsyntax` と `hclparse` だけで、プロバイダのスキーマは読まない

## 実装の記録（2026-11-19）

- 1〜3 と 5 を実装した。4（Terraform と Kubernetes を持つ公開リポジトリでの生成と、GitHub の表示での図の読みやすさ）は、
  公開リポジトリの取得と GitHub での目視が要るため未実施である。図が読めなくなる境目は 4.2 で記録する
- `hashicorp/hcl/v2` は v2.25.0 を入れた。依存として `zclconf/go-cty` などが増え、`golang.org/x/text` が v0.31.0 に上がった
- Kubernetes のリソースの ID は、spec と [構造グラフと根拠](../../../docs/design/graph.md) の表に合わせて `<ファイルのパス>#<Kind>/<名前>` にした。
  design.md の Decisions の「`<名前空間>/<種類>/<名前>`」は採らず、名前空間は属性と図の枠に持たせる
- Helm のチャートの ID は `<チャートのディレクトリ>#Chart` にした
- 環境の名前は、tfvars のファイル名（`terraform.tfvars` ならその親のディレクトリ名）と、Kustomize の overlay のディレクトリ名にする。
  モジュールのディレクトリの `terraform.tfvars` と `*.auto.tfvars` は、どの環境にも効く値として扱う
- 枠に入れたことで表した参照（インスタンスからサブネット、サブネットから VPC）は、矢印として重ねて描かない
- 説明の列のある行は、根拠にリソースと説明の根拠を持つ LLM の判断のブロックにした。`--no-llm` では列ごと載せない
- 図のノードが上限を超えたときは、design.md の Risks の「名前空間の単位に畳む」ではなく、参照の多い順に上限まで載せて残りを図の下に並べた（DB 設計の ER 図と同じ扱い）。
  畳み方は 4.2 の結果を見て見直す
- テストは、tasks.md の読み取りごとの `_test.go` に分けず、`internal/analyze/infra/infra_test.go` にまとめた

## 公開リポジトリでの確認（4.1、4.2、2026-11-25）

`GoogleCloudPlatform/microservices-demo`（コミット c7cb6d5）で `generate --no-llm` を実行した。
Terraform（`terraform/`）、Kubernetes のマニフェスト（`kubernetes-manifests/`、`release/`、`istio-manifests/`）、
Kustomize（`kustomize/`）、Helm のチャート（`helm-chart/`）がそろっている。
終了コードは 0 で、`design/infrastructure.md` が書き出された（リソースの一覧に 149 行）。

図の確認は GitHub ではなく、`repowiki html` の出力をブラウザで開いて行った。
どちらも Mermaid で描画し、図を幅に合わせて縮めるので、文字の大きさは同じ傾向になる。
`diagram_max_nodes` を 30（既定）、60、100 に変えて見比べた。

| ノード数 | 見え方 |
| --- | --- |
| 30 | 縮めずに読める。Service から Deployment への矢印も追える |
| 60 | 図が縦に伸び、幅に合わせて縮むので、ノードの文字が読めない。拡大すれば読める |
| 93（上限 100） | 縦一列の図になり、拡大しないと形もつかめない |

読めなくなる境目は 30 と 60 の間にあり、既定の 30 は変えない。
このリポジトリでは参照の辺が Service から Deployment へのラベルセレクタだけなので、図は縦に長くなりやすい。辺の多い構成では境目がさらに下がるおそれがある。

確認の中で、図の中身の問題が二つ見つかった。どちらも今回は直さず、後続に引き継ぐ。

- 同じマニフェストの写しが別のディレクトリにある（`kubernetes-manifests/`、`kustomize/base/`、`release/kubernetes-manifests.yaml`）と、
  同じ名前空間と名前のリソースが別のノードになり、図に同じラベルが並ぶ。ラベルセレクタの辺は写しどうしにも張られ、Service が三つの Deployment を指す。
  リソースの一覧と図の下の一覧にも、同じ名前が繰り返し出る。ラベルに定義のディレクトリを足すか、ディレクトリを環境として分けるかを決める必要がある
- `skaffold.yaml` の `apiVersion: skaffold/...` と `kind: Config` を Kubernetes のリソースとして読んでいる（`Config/app`、`Config/loadgenerator`）。
  `apiVersion` で Kubernetes の API グループかを見分けて外す
