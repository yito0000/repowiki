# analyze-infra-infra（2 回目）

ソース：[internal/analyze/infra/infra.go](../../../../../internal/analyze/infra/infra.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 2・確かめられない 0・全 8 ブロック

## ブロック 6：重い矛盾

```text
Files outside the repository (ErrOutside) and unreadable paths are skipped, and parse errors for Compose files produce warnings rather than failures. Duplicate node definitions produce a warning and keep the first. Edges are only added when their target node exists in the graph.
```

判定の理由：読めないパスは飛ばされるという主張が誤り。走査中の権限エラーは飛ばすが、YAML ファイルの読み取りが ErrOutside 以外（権限不足など）で失敗すると、Analyze はエラーを返して全体を中断する。

```go
		if errors.Is(err, repofs.ErrOutside) {
			continue // 外を指すリンクは読まない。警告は cmd/repowiki がまとめて出す
		}
		if err != nil {
			return err
		}
```

## ブロック 4：細かい矛盾

```text
Helm charts are handled by reading each chart's Chart.yaml, values.yaml, and templates, then creating a chart node. YAML files inside a chart are excluded from the Compose and Kubernetes passes.
```

判定の理由：各チャートの templates を読むという主張は、チャートがリポジトリのルートにある場合に成り立たない。dir が "." になり接頭辞 "./templates/" が "templates/..." という相対パスに一致しないため、テンプレートは読まれない（チャートのノード自体は作られる）。

```go
			if strings.HasPrefix(f, dir+"/templates/") {
```

## ブロック 8：細かい矛盾

```text
Small helpers in this file support the main flow: matches checks that a label map contains every key-value pair of a selector, sortedKeys returns map keys in sorted order for deterministic processing, and samePath compares two paths case-insensitively after making them absolute.
```

判定の理由：matches がすべてのキーと値の組を含むか調べるという主張は、selector の値が空文字列の場合に成り立たない。ラベルにそのキーが無くても labels[k] が空文字列になり、一致と判定される。sortedKeys と samePath の説明は正しい。

```go
	for k, v := range selector {
		if labels[k] != v {
			return false
		}
	}
	return true
```

## ブロック 1：正しい

```text
This file is the entry point of the infra package. It reads infrastructure-as-code definitions (Terraform, Kubernetes manifests, Compose files, and Helm charts) from the repository and adds their resources and cross-references to the structural graph. It relies only on definitions found in the repository and does not contact real environments or the network.
```

判定の理由：Analyze がリポジトリ内の Terraform、Kubernetes、Compose、Helm の定義を読んでノードと辺をグラフに足しており、パッケージコメントの記述とも一致する。

## ブロック 2：正しい

```text
Analyze walks the repository tree, skipping vendor, testdata, node_modules, .terraform, hidden directories, and the output directory. It classifies files by suffix into Terraform files, tfvars, Helm chart roots (Chart.yaml), and other YAML files.
```

判定の理由：skipDirs、先頭が「.」のディレクトリ、outDir を飛ばし、ファイルを .tf、.tfvars、Chart.yaml、その他の YAML に分類する処理と一致する。

## ブロック 3：正しい

```text
Terraform is processed per directory containing .tf files, and each tfvars file is assigned to its nearest ancestor module directory. Resource and module-call references within a module become infra-reference edges.
```

判定の理由：.tf を持つディレクトリごとに処理し、tfvars は最も近い祖先のモジュールに割り当てる。モジュール内のリソースとモジュール呼び出しへの参照は EdgeInfraRef の辺になる。

## ブロック 5：正しい

```text
Compose files are parsed into services whose depends_on entries become edges. Kustomization files contribute overlays and patch files, and the remaining YAML files are parsed as Kubernetes manifests with patch files excluded. Services select workloads by matching labels within the same namespace, and Ingress resources link to backend Services.
```

判定の理由：depends_on の辺、Kustomize の overlay とパッチファイルの除外、同じ名前空間でのラベル一致による Service の選択、Ingress から Service への辺は、いずれもコードと一致する。

## ブロック 7：正しい

```text
External Terraform modules are kept as call nodes without being expanded, and Helm templates are not rendered, as stated in the package documentation.
```

判定の理由：パッケージコメントに、外部の Terraform モジュールは展開せず呼び出しのノードとして残し、Helm のテンプレートは描画しないと明記されている。

