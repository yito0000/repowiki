# analyze-infra-kubernetes（2 回目）

ソース：[internal/analyze/infra/kubernetes.go](../../../../../internal/analyze/infra/kubernetes.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 1・確かめられない 0・全 7 ブロック

## ブロック 2：重い矛盾

```text
readDocs decodes a multi-document YAML stream and stops at the first undecodable document, keeping the documents read before it. readManifests skips any document without apiVersion, kind, or metadata.name.
```

判定の理由：「最初のデコードできない文書で止まる」という主張が誤り。止まるのは YAML ストリームの構文エラーのときだけで、構文は正しいが manifest の形に合わない文書（例: spec がリスト）では n.Decode の失敗を continue で読み飛ばし、後続の文書も読み続ける。

```go
		if err := n.Decode(&m); err != nil {
			continue
		}
```

## ブロック 3：細かい矛盾

```text
For workloads (Deployment, StatefulSet, DaemonSet, ReplicaSet, Pod, Job, CronJob), the Pod template labels are used as the resource labels, and the first container image and replica count are recorded as attributes.
```

判定の理由：列挙された全種類で Pod テンプレートのラベルを使うという主張は、kind が Pod の場合に成り立たない。Pod には template がなく templateLabels が nil を返すため、metadata.labels がそのまま残る（テンプレートにラベルのないワークロードも同様）。

```go
			if tl := templateLabels(m.Spec); tl != nil {
				d.Labels = tl
			}
```

## ブロック 1：正しい

```text
This file reads Kubernetes manifests and kustomization files. It turns each resource document into an infra resource node and records overlay differences per environment.
```

判定の理由：readManifests がリソースの文書ごとに KindInfraResource のノードを作り、readKustomization と overlay.apply が環境ごとの差分を記録しており、記述どおりである。

## ブロック 4：正しい

```text
For Service resources, the label selector, type, and port numbers are captured. For Ingress resources, the backend service names, which accept both networking v1 and v1beta1 shapes, and the rule hosts are captured.
```

判定の理由：Service の selector、type、port と、Ingress の v1 と v1beta1 両形式のバックエンド名、rules の host を読み取っており、記述どおりである。

## ブロック 5：正しい

```text
readKustomization reads resources, bases, and patch paths. It only builds an overlay when the kustomization has base directories, and it collects replica counts, image renames, and patch documents from it.
```

判定の理由：resources、bases、パッチのパスを読み、baseDirs が空なら overlay として nil を返し、そうでなければ replicas、images、パッチの文書を集めており、記述どおりである。

## ブロック 6：正しい

```text
overlay.apply adds per-environment replica and image values to resources whose file directory matches a base directory of the overlay. The environment name comes from the overlay directory's base name.
```

判定の理由：covers がリソースのファイルのディレクトリと baseDirs の一致を調べ、replicas と image の EnvValue を追加する。env は path.Base(dir) であり、記述どおりである。

## ブロック 7：正しい

```text
Small helpers (list, asMap, dig, stringMap) safely navigate the untyped YAML maps. They return nil or empty values instead of failing on unexpected shapes.
```

判定の理由：list、asMap、dig、stringMap はいずれも型アサーションの失敗を確認し、想定外の形では nil を返すため、記述どおりである。

