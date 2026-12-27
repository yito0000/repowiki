# analyze-infra-infra（1 回目）

ソース：[internal/analyze/infra/infra.go](../../../../../internal/analyze/infra/infra.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 7 ブロック

## ブロック 5：細かい矛盾

```text
Helm and Compose: each chart directory yields one chart node built from Chart.yaml, values.yaml and its templates. YAML files inside a chart are not read as manifests. Compose files yield service nodes with depends_on edges. A Compose file that fails to parse is skipped with a warning.
```

判定の理由：「各チャートのノードがテンプレートからも作られる」という主張は、Chart.yaml がリポジトリ直下にある場合に成り立たない。dir が "." になり接頭辞が "./templates/" となるため、"templates/..." という相対パスに一致せず、テンプレートが readChart に渡らない。通常のサブディレクトリのチャートでは正しい。

```go
			if strings.HasPrefix(f, dir+"/templates/") {
```

## ブロック 1：正しい

```text
This file is the entry point of the infra package. It reads the repository's IaC definitions (Terraform, Kubernetes manifests, Compose, Helm charts) and adds their resources and the references between them to the structural graph. It relies only on definitions in the repository, and it does not touch a real environment or the network.
```

判定の理由：パッケージコメントと Analyze の処理（4 種の定義を読み、ノードと辺を g に足す）に一致する。

## ブロック 2：正しい

```text
External Terraform modules are not expanded and stay as call nodes. Helm templates are not rendered.
```

判定の理由：パッケージコメントに、外部モジュールは展開せず呼び出しのノードとして残し、Helm のテンプレートは描画しないと明記されており、m.calls をノードに加える処理とも合う。

## ブロック 3：正しい

```text
Analyze walks the repository once and sorts files into Terraform files, tfvars files, Helm chart directories and other YAML files. It skips vendor, testdata, node_modules, .terraform, hidden directories and the repowiki output directory. Permission errors are ignored.
```

判定の理由：WalkDir は一度だけで、分類、skipDirs、隠しディレクトリ、outDir の除外はいずれもコードどおり。走査中の fs.ErrPermission も nil を返して無視される。

## ブロック 4：正しい

```text
Terraform: each directory with .tf files becomes one module. Each tfvars file is assigned to its nearest ancestor module. Resource and module-call nodes are collected, and references between resources become infra-reference edges.
```

判定の理由：byDir によるディレクトリ単位のモジュール化、tfvars の最も近い祖先への割り当て、リソースと呼び出しのノード収集、EdgeInfraRef の追加はコードどおり。

## ブロック 6：正しい

```text
Kubernetes: Kustomization files are read first, and the patch files they name are excluded from the plain manifests. Their overlays are then applied to the resources. A Service gets select edges to workloads in the same namespace whose labels contain its whole selector. An Ingress gets reference edges to the Services it names as backends.
```

判定の理由：Kustomization を先のループで読んで patchFiles を除外し、その後 overlay を適用する。Service の selects 辺は同じ名前空間とラベルの一致が条件で、Ingress から backend の Service への辺もコードどおり。

## ブロック 7：正しい

```text
Nodes and edges are collected first and added to the graph at the end. A duplicate node produces a warning and the first definition is kept. An edge whose target node is missing from the graph is dropped. Links pointing outside the repository are skipped without a warning, and cmd/repowiki reports those.
```

判定の理由：ノードと辺は最後にまとめて追加され、重複は警告して最初の定義を使い、宛先のない辺は捨てられる。外を指すリンクは ErrOutside で黙って飛ばし、警告は cmd/repowiki が出すとコメントにある。

