# Tasks

## 1. Terraform の解析

- [x] 1.1 `internal/graph/graph.go` と `internal/graph/data.go` を更新し、ノードの種類 `infra-resource`、`infra-module-call` と属性、辺の種類 `infra-ref`、`selects` を足す。完了の判定：`go build ./...` が通る
- [x] 1.2 `internal/graph/id.go` を更新し、design.md の ID の形を作る関数を足す。完了の判定：`go build ./...` が通る
- [x] 1.3 `internal/graph/graph_test.go` に直列化のテストを足す。完了の判定：`go test ./internal/graph/...` が通る
  - 環境ごとの値の属性が、環境の名前の順に直列化される
- [x] 1.4 `go.mod` に `github.com/hashicorp/hcl/v2` を追加する。完了の判定：`go mod tidy` の後に `go build ./...` が通る
- [x] 1.5 `internal/analyze/infra/terraform.go` を新設し、リソース、データソース、参照の辺、ローカルのモジュールの展開、外部のモジュールの呼び出しのノードを読む。完了の判定：1.6 のテストが通る
- [x] 1.6 `internal/analyze/infra/terraform_test.go` を新設し、`internal/analyze/infra/testdata/terraform/` でテストする。完了の判定：`go test ./internal/analyze/infra/...` が通る
  - サブネットが VPC を参照する辺がある
  - 定義を別のファイルに移しても、リソースの ID が変わらない
  - Registry の VPC モジュールは展開されず、呼び出しのノードになる
  - `dev.tfvars` と `prod.tfvars` で台数が違うと、環境ごとの値が属性に入る
  - `count = var.enable_waf ? 1 : 0` のリソースは、環境ごとの有無が属性に入る

## 2. Kubernetes、Compose、Helm の解析

- [x] 2.1 `internal/analyze/infra/kubernetes.go` を新設し、マニフェストのリソース、ラベルセレクタの辺、Ingress から Service への辺、Kustomize の overlay の差分の属性を読む。完了の判定：2.2 のテストが通る
- [x] 2.2 `internal/analyze/infra/kubernetes_test.go` を新設する。完了の判定：`go test ./internal/analyze/infra/...` が通る
  - Service が Deployment をラベルセレクタで選ぶ辺がある
  - Ingress から Service への辺がある
  - overlay で変えた `replicas` が環境ごとの値として入る
- [x] 2.3 `internal/analyze/infra/compose.go` を新設し、サービスと `depends_on` を読む。完了の判定：2.4 のテストが通る
- [x] 2.4 `internal/analyze/infra/compose_test.go` を新設する。完了の判定：`go test ./internal/analyze/infra/...` が通る
  - `api` が `db` に依存する辺がある
- [x] 2.5 `internal/analyze/infra/helm.go` を新設し、`Chart.yaml`、`values.yaml`、テンプレートを静的に読む。完了の判定：2.6 のテストが通る
- [x] 2.6 `internal/analyze/infra/helm_test.go` を新設する。完了の判定：`go test ./internal/analyze/infra/...` が通る
  - テンプレートの `{{ }}` を含む属性は、描画していない値として入る
- [x] 2.7 `internal/analyze/infra/infra.go` を新設し、四つの読み取りを呼ぶ `Analyze` を作る。完了の判定：`go build ./...` が通る
- [x] 2.8 `cmd/repowiki/check.go` の `analyzeRepo` を更新し、infra の解析を呼ぶ。完了の判定：`go test ./cmd/repowiki/...` が通る

## 3. インフラ構成のページ

- [x] 3.1 `internal/render/mermaid/mermaid.go` を更新し、入れ子の `subgraph` を描く関数を足す。完了の判定：`go test ./internal/render/mermaid/...` に足したテストが通る
- [x] 3.2 `internal/designdoc/infrastructure.go` を新設し、冒頭の注記、ネットワーク構成図、環境ごとの違いの表、取りこぼしの一覧、リソースの一覧を書く。完了の判定：3.4 のテストが通る
- [x] 3.3 `internal/summarize/infrastructure.go` を新設し、リソースの説明の列を書かせる。キャッシュキーは design.md のとおりにする。完了の判定：3.5 のテストが通る
- [x] 3.4 `internal/designdoc/infrastructure_test.go` を新設し、golden を `internal/designdoc/testdata/infrastructure.md` に置く。完了の判定：`go test ./internal/designdoc/...` が通る
  - Terraform を持つリポジトリで、冒頭に実環境の状態ではない旨の注記が出る
  - サブネットの中のインスタンスが、サブネットの枠の中に描かれる
  - 図のノードが ID の順に並ぶ
  - 台数だけが違うと、図は一枚で、違いが表に載る
  - prod にだけ WAF があると、環境ごとに図が分かれる
  - Registry のモジュールを使うと、取りこぼしの一覧に載る
  - `--no-llm` では説明の列が空になる
- [x] 3.5 `internal/summarize/summarize_test.go` に、偽の LLM の実装で説明の根拠がリソースのノードになることを確かめるテストを足す。完了の判定：`go test ./internal/summarize/...` が通る
- [x] 3.6 `cmd/repowiki/llm.go` を更新し、3.3 の呼び出しを足し、利用上限で止まったときの残りの数に含める。完了の判定：`go test ./cmd/repowiki/...` が通る
- [x] 3.7 `internal/render/site.go` を更新し、インフラ構成のページを足す。完了の判定：`go build ./...` が通る
- [x] 3.8 `go test ./internal/designdoc/... ./internal/render/... -update` で golden を再生成する。完了の判定：`git diff internal/designdoc/testdata internal/render/testdata` の差分が `infrastructure.md` の追加だけである
- [x] 3.9 `README.md` の構成の一覧に `internal/analyze/infra` を、使い方に `design/infrastructure.md` を足す。完了の判定：目視

## 4. 結合の確認

- [x] 4.1 Terraform と Kubernetes の定義を持つ公開リポジトリで `generate` を実行する。完了の判定：終了コード 0 で `design/infrastructure.md` が書き出される
- [x] 4.2 4.1 の図を GitHub の表示で見る。完了の判定：目視で読めるかを確かめ、読めなくなる境目を design.md に記録する

## 5. テストの確認

- [x] 5.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 5.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 5.3 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0 で、IaC のない自分自身では `design/infrastructure.md` が作られない
