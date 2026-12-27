# generate-designdoc-buildsteps（2 回目）

ソース：[internal/generate/designdoc/buildsteps.go](../../../../../internal/generate/designdoc/buildsteps.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 5：重い矛盾

```text
jobOutputs writes, for each job, a heading, any LLM descriptions, and one item per workflow step. Each item names the build config nodes the step invokes. It also parses the step's run script and reports cases where it cannot identify the make target, the make target built from variables, or the Dockerfile being built.
```

判定の理由：「ワークフローのステップごとに一項目」という主張が誤り。項目は EdgeInvokes の辺が指すノードごとに一つ書かれるため、checkout のようにビルドの設定を呼ばない普通のステップでは項目が出ず、複数のノードを呼ぶステップでは複数の項目が出る。

```go
			for _, e := range g.Outgoing(s.ID, graph.EdgeInvokes) {
				n, ok := g.Node(e.To)
				if !ok {
					continue
				}
				invoked[n.Kind] = true
				p.item(lang.F("%s：%s", step, buildNodeLabel(p, l, n)), s.ID, n.ID)
			}
```

## ブロック 1：正しい

```text
This file writes the build-steps part of the build and deploy design page. It describes Makefile targets, Dockerfile stages and GoReleaser settings as facts, and links them to the CI jobs that call them.
```

判定の理由：buildSteps と jobOutputs が Makefile、Dockerfile、GoReleaser の設定を事実として書き、jobCallers で呼ぶジョブと結び付けており、記述どおりである。

## ブロック 2：正しい

```text
buildSteps returns early when there are no Makefile targets, Docker stages or release configs. Otherwise it adds a section with one subsection per Makefile, per Dockerfile and per GoReleaser config. Docker stages are sorted by file and by their position in the Dockerfile, not by ID.
```

判定の理由：三種のノードの合計が 0 なら早期に戻り、それ以外はファイルや設定ごとに見出しを書く。ステージは File と Index の順に並べており、記述どおりである。

## ブロック 3：正しい

```text
For each Makefile, buildSteps writes a table of target, prerequisites, recipe and calling jobs. It also draws a flowchart of target dependencies when any exist, with arrows running from a prerequisite to the target that needs it.
```

判定の理由：表の四列と、依存の辺があるときだけ前提から依存するターゲットへ矢印を描く処理が、コードと一致する。

## ブロック 4：正しい

```text
For each Dockerfile, buildSteps writes a table of stage, base image, copied-from stages and calling jobs, and marks the final stage. For final stages it adds items for artifacts, ENTRYPOINT, CMD and EXPOSE. For each GoReleaser config it lists the calling jobs, OS, architectures, binaries, archive formats and destinations.
```

判定の理由：Dockerfile の表の列、最終ステージの印と追加項目、GoReleaser の各項目は、いずれもコードと一致する。

## ブロック 6：正しい

```text
jobCallers finds the distinct jobs whose steps invoke a build config node and returns their keys as a localized joined list. buildNodeLabel turns a Make target, Docker stage or GoReleaser config into a short description linked to its source. filesOf returns the distinct definition files in order of first appearance. destinationLabel maps a release destination kind to a display name and falls back to the raw kind.
```

判定の理由：jobCallers の重複除去と lang.Join、buildNodeLabel のリンク付きの説明、filesOf の出現順、destinationLabel の種別名への代替は、いずれもコードと一致する。

