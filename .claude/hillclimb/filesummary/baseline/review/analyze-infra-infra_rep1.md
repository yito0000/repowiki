# analyze-infra-infra（2 回目）

ソース：[internal/analyze/infra/infra.go](../../../../../internal/analyze/infra/infra.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 2・確かめられない 0・全 9 ブロック

## ブロック 5：細かい矛盾

```text
Helm charts yield one node each, built from Chart.yaml, values.yaml and the YAML files under templates. YAML files inside a chart are excluded from the later Compose and Kubernetes handling.
```

判定の理由：templates 配下の YAML も使うという記述は、Chart.yaml がリポジトリのルートにある場合に成り立たない。dir が "." になり接頭辞 "./templates/" が "templates/x.yaml" に一致しないため、テンプレートは渡されない（ノード自体は作られる）。

```go
			if strings.HasPrefix(f, dir+"/templates/") {
```

## ブロック 9：細かい矛盾

```text
The helpers are small. matches tests whether a label set contains every selector entry. sortedKeys gives deterministic map iteration. samePath compares absolute paths case-insensitively.
```

判定の理由：matches がラベルに selector の全項目が含まれるかを調べるという記述は、selector の値が空文字列の場合に成り立たない。キーがラベルになくても labels[k] が "" を返すため、一致とみなされる。

```go
		if labels[k] != v {
			return false
		}
```

## ブロック 1：正しい

```text
This file is the entry point of the infra package. It reads IaC definitions in a repository (Terraform, Kubernetes manifests, Compose, Helm charts) and adds their resources and cross-references to the structural graph. It relies only on definitions in the repository and does not contact real environments or the network.
```

判定の理由：パッケージコメントと Analyze の処理（Terraform、Helm、Compose、Kubernetes を読みノードと辺を g に足す）に一致する。

## ブロック 2：正しい

```text
External Terraform modules are not expanded and stay as call nodes. Helm templates are not rendered.
```

判定の理由：パッケージコメントに同じ内容が明記され、Analyze も m.calls を呼び出しのノードとして追加しており矛盾はない。

## ブロック 3：正しい

```text
Analyze walks the repository once and sorts files into Terraform sources, tfvars, Helm charts (by Chart.yaml) and other YAML. It skips vendor, testdata, node_modules, .terraform, hidden directories and the output directory. Permission errors are ignored, and so is a missing root.
```

判定の理由：WalkDir の分類、skipDirs と隠しディレクトリと outDir のスキップ、走査時の権限エラーとルート不在の無視はいずれもコードどおり。

## ブロック 4：正しい

```text
Each directory that holds .tf files becomes one Terraform module. Each tfvars file is attached to the nearest ancestor module and supplies that module's environment. Edges between resources are added only when the reference resolves to a resource or module call in the same module.
```

判定の理由：.tf を持つディレクトリごとに readTerraform を呼び、tfvars は最も近い祖先のモジュールに付け、辺は同じモジュールの addrs で解決できた参照だけに張る。

## ブロック 6：正しい

```text
Remaining YAML files are classified as Compose files, Kustomization files or plain manifests. A Compose file that fails to parse produces a warning and is skipped. Compose depends_on entries become reference edges. Files that point outside the repository are skipped silently.
```

判定の理由：分類の switch、Compose の解析失敗時の警告とスキップ、dependsOn からの EdgeInfraRef、ErrOutside での警告なしの continue はコードどおり。

## ブロック 7：正しい

```text
Kubernetes manifests that are Kustomize patch files are not read as resources. Kustomize overlays are applied to the parsed resources. A Service gets a selects edge to each workload in the same namespace whose labels match its selector, with an empty namespace treated as default. An Ingress gets a reference edge to each backend Service in the same namespace.
```

判定の理由：patchFiles の除外、overlay の適用、同じ名前空間での Service からワークロードへの selects 辺と Ingress から Service への参照辺、空の名前空間を default とみなす扱いはコードどおり。

## ブロック 8：正しい

```text
Nodes and edges are collected first and added to the graph at the end. A duplicate node definition produces a warning and the first one is kept. Edges whose target is not in the graph are dropped.
```

判定の理由：ノードと辺をスライスに集めて最後に追加し、AddNode の失敗時は警告して最初の定義を残し、行き先がグラフにない辺は追加しない。

