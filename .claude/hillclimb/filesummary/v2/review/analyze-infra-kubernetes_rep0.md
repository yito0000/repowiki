# analyze-infra-kubernetes（1 回目）

ソース：[internal/analyze/infra/kubernetes.go](../../../../../internal/analyze/infra/kubernetes.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 6 ブロック

## ブロック 3：細かい矛盾

```text
readManifests builds a resource for each document with apiVersion, kind and metadata.name. Workload kinds take their labels from the pod template (CronJob from its job template), and the image and replicas are recorded as attributes. Services record their selector, type and ports, and Ingresses record their backend services and hosts.
```

判定の理由：「ワークロードの種類は Pod テンプレートからラベルを取る」という主張は、workloadKinds に含まれる単体の Pod や、テンプレートにラベルのないワークロードでは成り立たない。その場合 templateLabels は nil を返し、metadata.labels がそのまま使われる。

```go
			if tl := templateLabels(m.Spec); tl != nil {
				d.Labels = tl
			}
```

## ブロック 1：正しい

```text
This file reads Kubernetes manifests and kustomization files for the infra analyzer. It turns each YAML document that has apiVersion, kind and metadata.name into an infra resource node, and it models kustomize overlays as per-environment value differences.
```

判定の理由：readManifests は apiVersion・kind・metadata.name のある文書だけをノードにし、overlay は環境ごとの EnvValues として差分を表すため、記述はコードと一致する。

## ブロック 2：正しい

```text
readDocs splits a multi-document YAML stream into manifests and stops at the first decoding error, keeping the documents read before it. Documents that fail to decode into the manifest shape are skipped.
```

判定の理由：dec.Decode のエラーでそれまでの out を返し、n.Decode(&m) の失敗は continue で飛ばすため、記述どおりである。

## ブロック 4：正しい

```text
ingressBackends collects the Service names an Ingress points to, from both the networking v1 and the older v1beta1 backend shapes, including the default backend and every rule path. The names are de-duplicated and sorted.
```

判定の理由：service.name と serviceName の両方の形、defaultBackend と backend、各ルールの paths を読み、seen で重複を除いて sort.Strings で並べるため、記述どおりである。

## ブロック 5：正しい

```text
readKustomization reads the resources, bases and patch file paths of a kustomization. A directory that has no local bases is treated as a plain kustomization and returns no overlay. An overlay collects patch documents, replica counts and image rewrites, keyed by the directory name as the environment.
```

判定の理由：baseDirs が空なら overlay は nil になり、そうでなければパッチの文書・replicas・images を集め、env に path.Base(dir) を使うため、記述はコードと一致する。

## ブロック 6：正しい

```text
overlay.apply adds environment-specific replicas and image values to each base resource whose file directory the overlay covers. Values come from direct replica and image rewrites, from matching patch documents, and from the base image name. The results are stored in the resource's EnvValues.
```

判定の理由：covers で対象のディレクトリを判定し、replicas の指定、Kind と名前が一致するパッチ、元のイメージ名で引いた images の書き換えから EnvValues に追加するため、記述はコードと一致する。

