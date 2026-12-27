# generate-designdoc-buildsteps（2 回目）

ソース：[internal/generate/designdoc/buildsteps.go](../../../../../internal/generate/designdoc/buildsteps.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 8 ブロック

## ブロック 8：細かい矛盾

```text
`jobCallers` returns the distinct keys of the jobs whose steps invoke a build node. `destinationLabel` turns a release destination into a display name with its target, falling back to the raw kind. `filesOf` returns the definition files of nodes without duplicates, in order of first appearance.
```

判定の理由：jobCallers が「重複のないキー」を返すという主張が不正確で、重複の除去はキーではなくジョブの ID で行われる。別々のワークフローにある同じキーのジョブが同じビルドのノードを呼ぶ場合、同じキーが複数回並ぶ。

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
This file renders the build-related parts of the build and deploy design page. It turns Makefile targets, Dockerfile stages and GoReleaser configurations into factual page content, and shows what each CI job builds and where the results go.
```

判定の理由：Makefile・Dockerfile・GoReleaser の事実を書く buildSteps と、ジョブごとの出力を書く jobOutputs の内容に一致する。

## ブロック 2：正しい

```text
`jobOutputs` writes a subsection for each job with any LLM description blocks, followed by the build definitions that each step invokes. It finds these through the invokes edges of the graph and labels them with `buildNodeLabel`.
```

判定の理由：ジョブごとに見出しを書き、LLM の説明ブロック、続いて各ステップの EdgeInvokes の先を buildNodeLabel で表示しており、記述どおりである。

## ブロック 3：正しい

```text
`jobOutputs` also parses each step's script and reports what it could not resolve: a `make` target built from variables, a `make` call with no identified Makefile target, or a `docker` call with no identified Dockerfile.
```

判定の理由：ci.ParseCommands(sd.Run) の結果に対する switch の 3 つの分岐が、記述された 3 種類の未解決の報告に対応する。

## ブロック 4：正しい

```text
`buildNodeLabel` produces a short description of a Makefile target, Docker stage or GoReleaser configuration with a link to its definition. Final Docker stages are marked as such, and any other node is shown by its ID.
```

判定の理由：3 種類のノードは定義へのリンク付きの説明になり、最終ステージは区別され、それ以外は code(n.ID) を返すため正しい。

## ブロック 5：正しい

```text
`buildSteps` writes nothing when there are no targets, stages or releases. For each Makefile it tabulates targets with their prerequisites, the recipe summarized by `firstLine` and the calling jobs, and adds a flowchart with arrows from prerequisite to dependent target when such dependencies exist.
```

判定の理由：3 種類の合計が 0 件なら何も書かずに戻る。表の列、firstLine の利用、前提から依存するターゲットへの矢印、辺があるときだけ図を描く点もコードと一致する。

## ブロック 6：正しい

```text
Stages are listed in the order they appear in the Dockerfile rather than by ID.
```

判定の理由：ステージは File、次に Index で並べ替えられ、Dockerfile の中の順に表示される。

## ブロック 7：正しい

```text
For final Docker stages, `buildSteps` also lists the artifacts, ENTRYPOINT, CMD and exposed ports when present. For GoReleaser it lists the calling jobs, target OS and architectures, what is built, artifact formats and distribution destinations.
```

判定の理由：最終ステージの成果物・ENTRYPOINT・CMD・EXPOSE と、GoReleaser の各項目は、いずれも値があるときに書かれており、記述と一致する。

