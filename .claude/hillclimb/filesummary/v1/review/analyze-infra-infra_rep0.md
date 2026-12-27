# analyze-infra-infra（1 回目）

ソース：[internal/analyze/infra/infra.go](../../../../../internal/analyze/infra/infra.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 1・確かめられない 0・全 9 ブロック

## ブロック 4：重い矛盾

```text
Each directory containing .tf files is treated as one Terraform module, and each tfvars file is assigned to the nearest ancestor directory that is a module. References between resources and module calls of the same module become infra-reference edges, excluding self-references.
```

判定の理由：リソースとモジュール呼び出しの間の参照が辺になるとあるが、辺の起点は m.resources だけで、m.calls はノードとして追加されるのみである。モジュール呼び出しの引数がリソースや他のモジュールを参照する、よくある場合に辺は作られない。

```go
		for _, r := range m.resources {
			for _, ref := range r.refs {
				if to, ok := addrs[ref]; ok && to != r.node.ID {
					edges = append(edges, graph.Edge{From: r.node.ID, To: to, Kind: graph.EdgeInfraRef})
				}
			}
		}
```

## ブロック 5：細かい矛盾

```text
Each Helm chart becomes a node built from Chart.yaml, values.yaml, and the YAML files under its templates directory. YAML files inside a chart directory are excluded from Compose, Kustomize, and manifest processing.
```

判定の理由：templates 配下の YAML からもノードを作るとあるが、チャートがリポジトリのルートにある場合は dir が "." で接頭辞が "./templates/" になり、相対パス "templates/..." と一致しないためテンプレートが渡されない。サブディレクトリにある通常のチャートでは正しい。

```go
			if strings.HasPrefix(f, dir+"/templates/") {
```

## ブロック 1：正しい

```text
Package infra reads infrastructure-as-code definitions (Terraform, Kubernetes manifests, Compose, and Helm charts) and records resources and the references between them in the structure graph. It relies only on definitions in the repository and never contacts real environments or the network. External Terraform modules are not expanded but kept as call nodes, and Helm templates are not rendered.
```

判定の理由：パッケージコメントの内容と一致し、Analyze の処理とも矛盾しない。

## ブロック 2：正しい

```text
This file holds the package entry point, Analyze, which discovers IaC files, hands each format to its reader, links the results, and adds the nodes and edges to the graph.
```

判定の理由：Analyze がファイルを探し、形式ごとの読み取り関数に渡し、辺を作ってグラフに追加しており、記述どおりである。

## ブロック 3：正しい

```text
Analyze walks the repository and sorts files into Terraform sources, tfvars files, Helm chart directories, and other YAML. It skips vendor, testdata, node_modules, .terraform, dot-prefixed directories, and the wiki output directory. Permission errors are ignored, as is a repository root that does not exist, while other walk errors abort the analysis.
```

判定の理由：ファイルの分類、スキップするディレクトリ、権限エラーと存在しないルートの無視、その他のエラーでの中断は、いずれも WalkDir のコールバックと一致する。

## ブロック 6：正しい

```text
The remaining YAML files are classified as Compose files, Kustomization files, or candidate manifests. A Compose file that fails to parse is skipped with a warning, and service dependencies become edges. Files that Kustomize reports as patches are not read as standalone manifests, and overlays are applied to the parsed resources.
```

判定の理由：YAML の分類、Compose の解析失敗時の警告とスキップ、依存の辺、パッチファイルの除外、overlay の適用はすべてコードと一致する。

## ブロック 7：正しい

```text
Among Kubernetes resources, a Service with a selector gets a selects edge to every workload in the same namespace whose labels contain all selector entries. An Ingress gets a reference edge to each backend Service of that name in its namespace. An empty namespace is treated as default.
```

判定の理由：Service の selector とワークロードのラベルの照合、Ingress からバックエンドの Service への辺、空の namespace を default とみなす処理はコードどおりである。

## ブロック 8：正しい

```text
A node that the graph rejects is reported as defined more than once, and the first definition is kept. An edge is added only when its target node exists in the graph.
```

判定の理由：AddNode がエラーを返すと重複定義として警告し、最初の定義を使うと伝える。辺は g.Node(e.To) が存在するときだけ追加される。

## ブロック 9：正しい

```text
Files are read through repofs. In the YAML passes, a link pointing outside the repository is silently skipped, and the source comment notes that cmd/repowiki reports these warnings together. sortedKeys makes module and chart processing order deterministic.
```

判定の理由：read は repofs.ReadFile を使い、YAML の処理では ErrOutside を警告なしで飛ばし、コメントにも cmd/repowiki がまとめて警告するとある。sortedKeys によりモジュールとチャートの処理順も一定になる。

