# analyze-infra-kubernetes（1 回目）

ソース：[internal/analyze/infra/kubernetes.go](../../../../../internal/analyze/infra/kubernetes.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 7 ブロック

## ブロック 3：細かい矛盾

```text
readManifests ignores documents that lack apiVersion, kind or metadata.name. For the others it builds a k8sResource with an infra resource node named Kind/Name and attributes such as replicas. Workloads also get an image, and their labels come from the Pod template. Services get a type, ports and a selector. Ingresses get hosts and backend Service names.
```

判定の理由：「ワークロードのラベルは Pod テンプレートから来る」という主張は、kind が Pod の単体マニフェストや、テンプレートにラベルがない場合には成り立たない。その場合 templateLabels は nil を返し、metadata.labels がそのまま使われる。Deployment など通常のワークロードでは正しい。

```go
			if tl := templateLabels(m.Spec); tl != nil {
				d.Labels = tl
			}
```

## ブロック 1：正しい

```text
This file reads Kubernetes manifests and Kustomize files and turns them into infrastructure resource nodes for the graph. It also extracts Service selectors and Ingress backends, so that relations between resources can be built later, and it computes per-environment values from Kustomize overlays.
```

判定の理由：マニフェストと kustomization を読んで graph.Node を作り、selector と backends を保持し、overlay から環境ごとの値を求めており、記述はコードと一致する。

## ブロック 2：正しい

```text
readDocs decodes a multi-document YAML stream into manifest values, recording the starting line of each document. A document that fails to decode into the manifest shape is skipped. A stream-level decode error stops reading and returns the documents read so far.
```

判定の理由：n.Decode の失敗は continue で飛ばし、dec.Decode の失敗ではそれまでの out を返す。行番号も m.line に記録しており、記述どおりである。

## ブロック 4：正しい

```text
ingressBackends collects the Service names an Ingress points to. It handles both the networking.k8s.io/v1 and v1beta1 shapes, and it covers the default backend, the legacy backend field and each rule path. The names are deduplicated and sorted.
```

判定の理由：service.name と serviceName の両方の形を扱い、defaultBackend、backend、各ルールの paths を調べ、seen で重複を除いて sort.Strings で並べており、記述どおりである。

## ブロック 5：正しい

```text
The small helpers list, stringMap, dig and asMap navigate untyped YAML data without panicking when a value has an unexpected type. templateLabels reads the Pod template labels, and for a CronJob it looks inside jobTemplate. firstImage finds the first container image, using a different path for each workload kind.
```

判定の理由：補助関数は型アサーションの ok 形式などで想定外の型でも panic せず、templateLabels は jobTemplate の中も見る。firstImage は kind に応じて（Pod、CronJob、その他）参照するパスを切り替えており、記述の趣旨と一致する。

## ブロック 6：正しい

```text
readKustomization parses a kustomization file and returns the patch file paths. If the kustomization has directory entries in resources or bases, it also returns an overlay. The overlay holds the base directories, the patch documents, replica counts and image rewrites. The environment name is the base name of the directory. isKustomization recognizes the file names kustomization.yaml, kustomization.yml and Kustomization.
```

判定の理由：パッチのファイルの位置を返し、resources か bases にディレクトリの項目があるときだけ overlay を返す。env は path.Base(dir) で、isKustomization の3つのファイル名も一致する。

## ブロック 7：正しい

```text
overlay.apply goes through the resources whose directory is one of the overlay's base directories, as checked by covers. It adds environment-specific values for replicas and image to each resource. The values come from the replicas setting, from patch documents that match on kind and name, and from the image rename rules.
```

判定の理由：covers で対象のディレクトリを確かめ、replicas の設定、kind と name が一致するパッチ、images の規則から replicas と image の EnvValue を追加しており、記述どおりである。

