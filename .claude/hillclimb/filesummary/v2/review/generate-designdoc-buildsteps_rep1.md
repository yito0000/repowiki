# generate-designdoc-buildsteps（2 回目）

ソース：[internal/generate/designdoc/buildsteps.go](../../../../../internal/generate/designdoc/buildsteps.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：重い矛盾

```text
This file builds the build-and-release part of the design page. It describes the Makefile targets, Dockerfile stages, and GoReleaser configuration that the repository's CI workflows use.
```

判定の理由：「CI のワークフローが使う」ターゲット・ステージ・GoReleaser 設定を記述するという限定が誤り。buildSteps は渡された全ノードを CI からの呼び出しの有無で絞らずに書き、呼ぶジョブがなければその欄や項目が空になるか省かれるだけなので、CI から呼ばれない Makefile ターゲットなどがある通常のリポジトリで成り立たない。

```go
		for _, n := range makeTargets {
			d, _ := graph.Data[*graph.MakeTargetData](n)
			if d.File != file {
				continue
			}
```

## ブロック 2：正しい

```text
The file's comments say it states the Makefile, Dockerfile, and GoReleaser settings as facts.
```

判定の理由：buildSteps のコメントに「Makefile、Dockerfile、GoReleaser の設定を事実として書く」とあり、記述と一致する。

## ブロック 3：正しい

```text
buildSteps writes a Build section only when there is at least one Makefile target, Docker stage, or release target. It groups Makefile targets and Dockerfile stages by file and lists GoReleaser settings per release file.
```

判定の理由：3 種のノードの合計が 0 なら何も書かずに戻り、Makefile と Dockerfile は filesOf でファイルごとにまとめ、GoReleaser はリリースのノードごとに d.File を見出しにして設定を並べる。

## ブロック 4：正しい

```text
Docker stages are sorted by file and then by their position in the Dockerfile. Final stages also list their artifacts, ENTRYPOINT, CMD, and EXPOSE.
```

判定の理由：ステージは File、次に Index の順に安定ソートされ、最終ステージについては成果物、ENTRYPOINT、CMD、EXPOSE が値のある場合に書かれる。

## ブロック 5：正しい

```text
jobOutputs lists, for each CI job, the build steps it runs and the Makefile targets, Docker stages, or GoReleaser config each step invokes. It also reports commands whose make target or Docker file cannot be resolved.
```

判定の理由：jobOutputs はジョブごとにステップの EdgeInvokes の先を項目として書き、make のターゲットや docker の Dockerfile を特定できないコマンドもその旨を書く。

## ブロック 6：正しい

```text
jobCallers finds the CI jobs that invoke a given build node, and destinationLabel maps release destination kinds such as brew, docker, and scoop to display names.
```

判定の理由：jobCallers は EdgeInvokes の入力辺からステップのジョブを求めてキーを返し、destinationLabel は brew、docker、scoop などの種類を表示名に対応付ける。

