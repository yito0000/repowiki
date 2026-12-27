# analyze-infra-infra（1 回目）

ソース：[internal/analyze/infra/infra.go](../../../../../internal/analyze/infra/infra.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 1・全 7 ブロック

## ブロック 4：重い矛盾

```text
Terraform: each directory containing .tf files becomes one module, and .tfvars files are attached to the nearest ancestor module. Resource references between modules become infra-reference edges.
```

判定の理由：「モジュール間のリソース参照が辺になる」という主張が誤り。addrs はディレクトリ(モジュール)ごとに作り直されるため、辺になるのは同じモジュール内のリソースや module 呼び出しへの参照だけで、複数モジュールがある通常の構成でも別モジュールのリソースへの辺は張られない。

```go
		addrs := map[string]string{}
		for _, r := range m.resources {
			nodes = append(nodes, r.node)
			addrs[r.node.Name] = r.node.ID
		}
```

## ブロック 5：確かめられない

```text
Kubernetes: Service-to-workload edges are created when a Service selector matches workload labels in the same namespace, and Ingress-to-Service edges follow the Ingress backends. Kustomize patch files are excluded from plain manifests and applied as overlays instead.
```

判定の理由：Service と Ingress の辺、パッチファイルをマニフェストから除外する点はコードどおり。ただし、パッチの内容がオーバーレイとして適用されるという主張は、readKustomization と overlay.apply の本体が資料にないため確認できない。

## ブロック 1：正しい

```text
This file is the entry point of the infra package. Analyze walks a repository, collects Terraform, Helm chart, Compose, Kustomize, and Kubernetes definitions, and adds their resources and cross-references to the graph.
```

判定の理由：Analyze はリポジトリを走査し、Terraform、Helm、Compose、Kustomize、Kubernetes の定義を読んでノードと辺をグラフに足しており、記述どおりである。

## ブロック 2：正しい

```text
The package only uses definitions found inside the repository. It does not expand external Terraform modules, does not render Helm templates, and does not contact any real environment or network.
```

判定の理由：パッケージコメントに同じ内容が明記されており、このファイルのコードもリポジトリ内のファイルを読むだけで矛盾しない。

## ブロック 3：正しい

```text
Directory walk: Analyze skips vendor, testdata, node_modules, .terraform, dot-directories, and the output directory, then sorts IaC files by type (.tf, .tfvars, Chart.yaml, other YAML).
```

判定の理由：skipDirs、ドット始まりの名前、outDir の判定で SkipDir し、.tf、.tfvars、Chart.yaml、その他の YAML に振り分けており、記述どおりである。

## ブロック 6：正しい

```text
Graph insertion: nodes are added first, and duplicate definitions produce a warning that keeps the first one. Edges are added only when their target node exists in the graph.
```

判定の理由：ノードを先に AddNode し、失敗時は最初の定義を使うと警告し、その後 g.Node(e.To) が存在する辺だけを追加しており、記述どおりである。

## ブロック 7：正しい

```text
Helpers: matches checks that a label map contains every selector pair, sortedKeys returns map keys in sorted order for deterministic output, and samePath compares absolute paths case-insensitively to exclude the output directory.
```

判定の理由：matches は selector の全組の一致を確認し、sortedKeys はソート済みのキーを返し、samePath は絶対パスを EqualFold で比較して outDir の除外に使われており、記述どおりである。

