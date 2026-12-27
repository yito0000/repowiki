# analyze-infra-kubernetes（2 回目）

ソース：[internal/analyze/infra/kubernetes.go](../../../../../internal/analyze/infra/kubernetes.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
This file reads Kubernetes manifests and turns each resource into an infrastructure graph node. It also reads kustomization files, so that values an overlay changes can be recorded per environment on the base resources.
```

判定の理由：readManifests がリソースごとに graph.Node を作り、readKustomization と overlay.apply が環境ごとの値を元のリソースの EnvValues に加えるので、記述どおり。

## ブロック 2：正しい

```text
readDocs decodes a multi-document YAML stream and records a line number for each document. It stops at the first YAML decoding error and returns what it has read so far. A document that parses as YAML but does not fit the manifest shape is skipped, and reading continues.
```

判定の理由：dec.Decode のエラーではそれまでの結果を返して止まり、n.Decode のエラーでは continue して次の文書に進む。行番号も m.line に記録される。

## ブロック 3：正しい

```text
readManifests ignores documents that lack apiVersion, kind or metadata.name. For the others it builds a node identified by file, kind and name, and keeps the namespace, labels and replica count when present.
```

判定の理由：apiVersion、kind、metadata.name のいずれかが空なら無視し、ID は rel、Kind、Name から作る。namespace、labels、replicas も保持される。

## ブロック 4：正しい

```text
For workload kinds such as Deployment, StatefulSet, Job and CronJob, the Pod template labels replace the resource's own labels when they exist, and the first container image found is recorded. CronJob values are looked up inside jobTemplate.
```

判定の理由：workloadKinds の種類では templateLabels が nil でなければ Labels を置き換え、firstImage の結果を image に記録する。CronJob は jobTemplate の中を見る。

## ブロック 5：正しい

```text
For a Service, the label selector is kept on the resource, and the type and ports become attributes. For an Ingress, the hosts become an attribute and the names of the target Services are collected, deduplicated and sorted, from both the v1 and v1beta1 backend forms.
```

判定の理由：Service の selector、type、ports と Ingress の hosts の扱いはコードと一致する。ingressBackends は service.name と serviceName の両方の形を読み、重複を除いてソートする。

## ブロック 6：正しい

```text
Resource specs are handled as untyped maps. The small helpers list, asMap, stringMap and dig return an empty result instead of failing when a value is missing or has an unexpected type.
```

判定の理由：Spec は map[string]any で、list、asMap、stringMap、dig は値がないか途中の型が合わないとき nil を返し、失敗しない。

## ブロック 7：正しい

```text
readKustomization returns the paths of the patch files, plus an overlay when resources or bases refer to other directories. Entries ending in .yaml or .yml, or containing a URL scheme, are not treated as base directories. The overlay's environment name is the last element of its own directory path.
```

判定の理由：baseDirs が空なら overlay は nil、あれば overlay を返す。.yaml、.yml、"://" を含む項目は除外され、env は path.Base(dir) である。

## ブロック 8：正しい

```text
The overlay's apply method adds environment values for replicas and images to resources whose file sits directly in one of the base directories. The values come from the kustomization's replicas and images entries and from patches matching the same kind and name; namespace is not compared.
```

判定の理由：covers はファイルのディレクトリと baseDirs の完全一致を調べ、apply は replicas、images、Kind と Name が一致するパッチから値を加える。namespace は比較しない。

## ブロック 9：正しい

```text
To match an images entry, apply takes the image name to be everything before the first colon. An image from a registry with a port number, or one pinned by digest, would therefore likely not match its entry.
```

判定の理由：strings.Cut(img, ":") で最初のコロンより前を名前とするため、ポート付きレジストリやダイジェスト指定のイメージでは通常の images の名前と一致しない。

