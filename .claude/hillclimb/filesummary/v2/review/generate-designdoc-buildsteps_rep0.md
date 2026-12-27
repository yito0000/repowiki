# generate-designdoc-buildsteps（1 回目）

ソース：[internal/generate/designdoc/buildsteps.go](../../../../../internal/generate/designdoc/buildsteps.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 9 ブロック

## ブロック 7：細かい矛盾

```text
jobCallers finds which CI jobs invoke a given build node by following incoming invoke edges from steps. It returns the job keys once each, joined as a list.
```

判定の理由：「ジョブのキーを1回ずつ返す」が誤り。重複の除去はキーではなくジョブのノード ID で行うため、別々のワークフローに同じキー(例: build)のジョブがあり、両方が同じノードを呼ぶ場合は、同じキーが複数回並ぶ。

```go
		if !ok || seen[j.ID] {
			continue
		}
		seen[j.ID] = true
		jd, _ := graph.Data[*graph.JobData](j)
		keys = append(keys, code(jd.Key))
```

## ブロック 1：正しい

```text
This file builds the build-and-release part of the design page. It writes the build steps for Makefile targets, Dockerfile stages and GoReleaser configuration, and lists which CI jobs call each of them.
```

判定の理由：buildSteps が Makefile・Dockerfile・GoReleaser の内容を書き、jobCallers で呼ぶジョブを示しており、記述どおりである。

## ブロック 2：正しい

```text
The file states that it writes the Makefile, Dockerfile and GoReleaser configuration as facts.
```

判定の理由：buildSteps のコメントに「Makefile、Dockerfile、GoReleaser の設定を事実として書く」とあり、記述と一致する。

## ブロック 3：正しい

```text
buildSteps returns early when there are no Make targets, stages or releases. Otherwise it adds a build section and renders one table per Makefile, one per Dockerfile, and one section per GoReleaser configuration.
```

判定の理由：3種の合計が0なら早期に戻り、それ以外は見出しを加えて Makefile と Dockerfile ごとに表、GoReleaser の設定ごとに節を書いている。

## ブロック 4：正しい

```text
Dockerfile stages are sorted by file and then by their position in the file, so the table follows the order written in the Dockerfile rather than node IDs.
```

判定の理由：stages は File、次に Index の順で安定ソートされ、コメントにも ID ではなく Dockerfile の中の順とある。

## ブロック 5：正しい

```text
For each Makefile target, the Makefile table lists the target, its prerequisites, the first recipe line and the calling jobs. A flowchart of the prerequisite edges is drawn when such edges exist.
```

判定の理由：表の列はターゲット、前提、firstLine によるレシピ、呼ぶジョブであり、EdgeNeeds の辺が1本以上あるときだけフローチャートを描く。

## ブロック 6：正しい

```text
jobOutputs writes, for each CI job, the outputs of its steps. It lists the build targets, Docker stages or GoReleaser configs each step invokes, and it reports make or docker commands whose target or Dockerfile could not be resolved.
```

判定の理由：jobOutputs はジョブの各ステップの invokes 辺の先を列挙し、特定できない make のターゲットや docker の Dockerfile を項目として書いている。

## ブロック 8：正しい

```text
destinationLabel maps GoReleaser destination kinds such as brew, docker, scoop and blob to display names, and falls back to the raw kind when no name is known.
```

判定の理由：names の対応表に brew、docker、scoop、blob があり、表示名が空なら d.Kind をそのまま使う。

## ブロック 9：正しい

```text
filesOf returns the distinct definition files of a list of nodes in order of first appearance, which is used to group the tables by file.
```

判定の理由：filesOf は Location.File を初出順に重複なく返し、buildSteps が Makefile と Dockerfile の表をファイルごとに分けるのに使っている。

