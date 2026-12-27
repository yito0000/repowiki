# analyze-infra-infra（2 回目）

ソース：[internal/analyze/infra/infra.go](../../../../../internal/analyze/infra/infra.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 9 ブロック

## ブロック 5：細かい矛盾

```text
Each Helm chart becomes a node built from Chart.yaml, values.yaml and the YAML files under templates. YAML files inside a chart directory are excluded from the Compose, Kustomize and Kubernetes processing.
```

判定の理由：すべてのチャートで templates 下の YAML を使うという主張が誤り。Chart.yaml がリポジトリ直下にある場合は dir が "." になり、接頭辞 "./templates/" が相対パス "templates/..." に一致しないため、テンプレートは渡されない（ノード自体は作られる）。

```go
			if strings.HasPrefix(f, dir+"/templates/") {
```

## ブロック 1：正しい

```text
Package infra reads infrastructure-as-code definitions (Terraform, Kubernetes manifests, Compose, Helm charts) and adds the resources and the references between them to the structure graph. It relies only on definitions in the repository and never contacts a live environment or the network. External Terraform modules are kept as call nodes without being expanded, and Helm templates are not rendered.
```

判定の理由：パッケージコメントの内容と一致し、Analyze の処理にもこれに反する箇所はない。

## ブロック 2：正しい

```text
This file holds Analyze, the entry point that walks the repository, passes each kind of definition to its reader, and merges the results into the graph. It also holds small helpers for label matching, sorted map keys and path comparison.
```

判定の理由：Analyze が走査、各リーダーの呼び出し、グラフへの追加を行い、matches、sortedKeys、samePath が補助関数として置かれている。

## ブロック 3：正しい

```text
The walk sorts files into Terraform, tfvars, Helm chart and YAML groups. Below the root it skips vendor, testdata, node_modules, .terraform, other dot-prefixed directories and repowiki's output directory. Permission errors and a missing root are ignored, while other walk errors are returned.
```

判定の理由：WalkDir のコールバックの分類、スキップ条件、エラー処理と一致する。

## ブロック 4：正しい

```text
Each directory containing .tf files is treated as one Terraform module, and a tfvars file is assigned to the nearest ancestor directory that is a module. Reference edges are added between resources and module calls of the same module, excluding self-references.
```

判定の理由：byDir と varsByDir の組み立て、および同一モジュール内の addrs を引いて自己参照を除く辺の追加と一致する。

## ブロック 6：正しい

```text
The remaining YAML files are handled as Compose files, Kustomization files or manifests. Files listed as Kustomize patches are not read as standalone manifests, and overlays are applied to the parsed resources before their nodes are added. Compose dependencies become reference edges between services.
```

判定の理由：YAML の振り分け、patchFiles による除外、ノード追加前の ov.apply、dependsOn からの EdgeInfraRef の追加と一致する。

## ブロック 7：正しい

```text
Within the same namespace (an empty one counts as default), a Service with a selector gets a selects edge to each workload whose labels contain all selector entries. An Ingress gets a reference edge to each Service named as one of its backends.
```

判定の理由：ns 関数による default の扱い、matches による EdgeSelects、Ingress の backends から同じ名前空間の Service への EdgeInfraRef と一致する。

## ブロック 8：正しい

```text
A node the graph rejects on insertion is reported through warn as defined more than once, and the first definition is kept. An edge is added only if its target node exists in the graph.
```

判定の理由：AddNode のエラー時に重複定義として warn し、g.Node(e.To) が存在するときだけ AddEdge を呼ぶコードと一致する。

## ブロック 9：正しい

```text
A YAML file or manifest that resolves outside the repository is silently skipped, since a source comment notes that cmd/repowiki reports these warnings together. A Compose file that fails to parse produces a warning and is skipped.
```

判定の理由：ErrOutside のときは警告せず continue し、コメントに cmd/repowiki がまとめて警告を出すとある。readCompose の失敗時は warn してそのファイルを飛ばす。

