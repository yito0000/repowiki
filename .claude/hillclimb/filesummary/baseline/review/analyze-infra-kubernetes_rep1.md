# analyze-infra-kubernetes（2 回目）

ソース：[internal/analyze/infra/kubernetes.go](../../../../../internal/analyze/infra/kubernetes.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 7 ブロック

## ブロック 3：細かい矛盾

```text
readManifests ignores documents that lack apiVersion, kind or metadata.name. For each remaining document it builds a k8sResource carrying a graph node and infra data, with attributes such as replicas, image, Service type and ports, and Ingress hosts. Workloads take their labels from the Pod template. A Service keeps its label selector, and an Ingress keeps the names of its backend Services.
```

判定の理由：「ワークロードのラベルは Pod のテンプレートから取る」は常には正しくない。kind が Pod の場合や、テンプレートにラベルがない場合は templateLabels が nil を返し、metadata.labels がそのまま使われる。

```go
			if tl := templateLabels(m.Spec); tl != nil {
				d.Labels = tl
			}
```

## ブロック 1：正しい

```text
This file reads Kubernetes manifests and kustomization files and turns them into infrastructure resource nodes for the graph. It also extracts the relations needed to link Services to workloads and Ingresses to Services, and it computes per-environment values from kustomize overlays.
```

判定の理由：マニフェストからノードを作り、Service のセレクタと Ingress のバックエンドを保持し、overlay から環境ごとの値を求めており、コードと一致する。

## ブロック 2：正しい

```text
readDocs decodes a multi-document YAML stream into manifest values and records the starting line of each document. It skips documents that fail to decode. On a stream-level error it stops and returns the documents read so far.
```

判定の理由：n.Decode の失敗は continue で飛ばし、dec.Decode のエラーではそれまでの文書を返す。行番号も記録しており、記述どおりである。

## ブロック 4：正しい

```text
ingressBackends collects the Service names an Ingress points to. It handles both the networking.k8s.io/v1 and v1beta1 shapes, and it covers the default backend and the per-path backends. It returns the names deduplicated and sorted. templateLabels looks inside jobTemplate for CronJobs.
```

判定の理由：service.name と serviceName の両方の形、defaultBackend と backend、パスごとの backend を扱い、重複を除いてソートして返す。templateLabels は jobTemplate の中も見る。

## ブロック 5：正しい

```text
The small helpers list, stringMap, dig and asMap give safe, type-tolerant access to the untyped YAML maps. They return nil or empty values on a type mismatch instead of failing.
```

判定の理由：4 つの補助関数はいずれも型が合わないときに panic せず nil を返す。

## ブロック 6：正しい

```text
readKustomization parses a kustomization file and returns the patch file paths. It also returns an overlay when the kustomization references other directories as resources or bases. The overlay holds replica counts, image renames and tags, and the patch documents. It returns nil and nil if the YAML is invalid. isKustomization matches the recognized file names.
```

判定の理由：パッチのファイルの位置を返し、resources か bases にディレクトリがあるときだけ overlay を返す。YAML が不正なら nil, nil を返す点も一致する。

## ブロック 7：正しい

```text
overlay.apply adds environment-specific values for replicas and image to each resource in the overlay's base directories. The values come from the kustomization's replicas and images entries and from matching patch documents. overlay.covers decides whether a resource's directory is one of the base directories.
```

判定の理由：apply は covers で元のディレクトリにあるリソースに絞り、replicas、images、種類と名前が一致するパッチから環境ごとの値を加えており、記述どおりである。

