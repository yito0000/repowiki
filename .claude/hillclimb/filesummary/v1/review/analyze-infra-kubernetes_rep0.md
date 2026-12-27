# analyze-infra-kubernetes（1 回目）

ソース：[internal/analyze/infra/kubernetes.go](../../../../../internal/analyze/infra/kubernetes.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 10 ブロック

## ブロック 1：正しい

```text
Reads Kubernetes manifests into infrastructure resource nodes, and reads kustomizations to record per-environment differences from overlays.
```

判定の理由：readManifests がマニフェストを graph.KindInfraResource のノードにし、readKustomization と overlay.apply が環境ごとの差分を記録しており、記述どおり。

## ブロック 2：正しい

```text
The file works in two stages. Manifest reading turns each YAML document into a resource that carries a graph node, plus the Service selector or Ingress backend names. Overlay handling then attaches environment-specific replica and image values to resources in the base directories.
```

判定の理由：k8sResource はノードと selector、backends を持ち、overlay.apply が baseDirs のリソースに replicas と image の環境ごとの値を付けるので、記述どおり。

## ブロック 3：正しい

```text
The YAML stream is read document by document. An unreadable document stops the reading, and the documents read before it are returned.
```

判定の理由：readDocs は dec.Decode がエラーを返すとそこで止め、それまでに読んだ out を返す。

## ブロック 4：正しい

```text
A document that parses as YAML but does not fit the manifest shape is skipped, and reading continues. Each kept document records the line where its content starts, which becomes the node's location.
```

判定の理由：n.Decode(&m) の失敗は continue で飛ばされ、残した文書の行は n.Content[0].Line から取られて StartLine になる。

## ブロック 5：正しい

```text
Documents without an apiVersion, kind, or metadata.name are ignored.
```

判定の理由：readManifests は APIVersion、Kind、Metadata.Name のいずれかが空なら continue する。

## ブロック 6：正しい

```text
For workload kinds (Deployment, StatefulSet, DaemonSet, ReplicaSet, Pod, Job, CronJob), Pod template labels replace the metadata labels when present, so that label selectors can match them. The image attribute is taken from the first container that declares one.
```

判定の理由：workloadKinds の7種類は記述と一致し、templateLabels が nil でなければ d.Labels を置き換え、firstImage は image を持つ最初のコンテナの値を返す。

## ブロック 7：正しい

```text
A Service contributes its selector, type, and ports. An Ingress contributes its hosts and the sorted, deduplicated names of its backend Services, in both the networking.k8s.io/v1 and v1beta1 shapes.
```

判定の理由：Service は selector、type、ports を、Ingress は hosts と、重複を除いて整列した backends を設定し、service.name と serviceName の両方の形を扱う。

## ブロック 8：正しい

```text
A kustomization always yields the locations of its patch files. It yields an overlay only when its resources or bases name at least one directory; entries ending in .yaml or .yml and URLs are not counted. The overlay's environment name is the last element of the kustomization's directory, and a kustomization that fails to parse yields nothing.
```

判定の理由：パースに失敗すると nil, nil を返し、それ以外は patchFiles を返す。.yaml、.yml、:// を含む項目を除いた baseDirs が空なら overlay は nil で、env は path.Base(dir) である。

## ブロック 9：正しい

```text
An overlay applies only to resources whose file sits directly in one of its base directories. It records replica counts from the replicas list, replicas and images from patches matched by kind and name, and image replacements from the images list. Namespace is not part of the match, and one attribute can receive more than one value for the same environment.
```

判定の理由：covers はディレクトリの完全一致で判定し、パッチは Kind と Name だけで照合する。EnvValues は追記されるため、同じ環境と属性に複数の値が入りうる。

## ブロック 10：正しい

```text
Image replacement looks up the base image by the text before its first colon. As a result, an image from a registry with a port, or one pinned by digest, is unlikely to match its entry in the images list.
```

判定の理由：strings.Cut(img, ":") で最初のコロンの前を名前とするため、ポート付きレジストリではホスト名だけ、ダイジェスト指定では「名前@sha256」になり、images の名前と通常は一致しない。

