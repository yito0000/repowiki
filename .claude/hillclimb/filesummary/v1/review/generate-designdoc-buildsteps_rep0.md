# generate-designdoc-buildsteps（1 回目）

ソース：[internal/generate/designdoc/buildsteps.go](../../../../../internal/generate/designdoc/buildsteps.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 10 ブロック

## ブロック 5：細かい矛盾

```text
jobCallers follows incoming invocation edges from steps to their jobs. It returns the keys of those jobs without duplicates.
```

判定の理由：「キーを重複なく返す」という主張が不正確である。重複の除去はキーではなくジョブのノード ID で行うため、別々のジョブ（例：異なるワークフローのジョブ）が同じキーを持ち、同じ対象を呼ぶ場合は、同じキーが複数回並ぶ。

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
This file renders the build-related parts of the build and deploy design page. It describes what each CI job builds and where the results go, and lists the build procedures defined in Makefiles, Dockerfiles and GoReleaser configurations.
```

判定の理由：jobOutputs がジョブの作るものと出す先を、buildSteps が Makefile・Dockerfile・GoReleaser の手順を書いており、記述と一致する。

## ブロック 2：正しい

```text
For each job, jobOutputs writes a heading, then adds any LLM description blocks for that job when a block converter is supplied. For each step, it lists the build definitions the step invokes, each with a link back to the step's source.
```

判定の理由：見出し、LLMBlock が nil でないときの説明ブロック、ステップごとの EdgeInvokes の先の列挙とステップのソースへのリンクは、いずれもコードのとおりである。

## ブロック 3：正しい

```text
jobOutputs also parses each step's script and records what it could not resolve. This covers make targets assembled from variables, make commands with no identified Makefile target, and docker commands with no identified Dockerfile.
```

判定の理由：ci.ParseCommands(sd.Run) の結果に対する switch の3つの分岐が、記述の3つの場合に対応している。

## ブロック 4：正しい

```text
buildNodeLabel turns a Makefile target, Docker stage or GoReleaser configuration node into a short description that links to its definition. A final Docker stage is labelled as such, and any other node kind is shown by its ID.
```

判定の理由：3種類のノードをリンク付きの説明にし、最終ステージは専用の表記にし、それ以外は code(n.ID) を返すため、記述と一致する。

## ブロック 6：正しい

```text
buildSteps writes nothing when there are no Makefile targets, Docker stages or release targets. For each Makefile it tables the targets with their prerequisites, recipe and calling jobs. When prerequisite edges exist, it also draws a flowchart with arrows from each prerequisite to the target that depends on it.
```

判定の理由：3種類の合計が 0 なら何も書かずに戻り、Makefile ごとの表の列も、前提から依存するターゲットへの矢印（From: e.To, To: e.From）も記述のとおりである。

## ブロック 7：正しい

```text
Docker stages are ordered by their position within each Dockerfile rather than by ID.
```

判定の理由：ステージは File、次に Index の順で安定ソートされており、記述と一致する。

## ブロック 8：正しい

```text
For each Dockerfile, buildSteps tables every stage with its base image, the stages it copies from and its calling jobs. For final stages it also lists the artifacts, entrypoint, command and exposed ports when present.
```

判定の理由：表の列（ステージ、ベースイメージ、CopyFrom、呼ぶジョブ）と、最終ステージの成果物・ENTRYPOINT・CMD・EXPOSE を値があるときだけ書く動作は、記述と一致する。

## ブロック 9：正しい

```text
For each GoReleaser configuration, buildSteps links to the definition and lists the calling jobs, target operating systems and architectures, binaries, artifact formats and distribution destinations when present. destinationLabel gives known destination kinds a display name, falls back to the raw kind, and appends the destination target if there is one.
```

判定の理由：定義へのリンクと、値があるときの各項目の列挙はコードのとおりである。destinationLabel の表示名、d.Kind への代替、Target の付加も一致する。

## ブロック 10：正しい

```text
filesOf returns the definition files of a set of nodes, without duplicates and in order of first appearance. buildSteps uses it to group Makefile targets and Docker stages by file.
```

判定の理由：filesOf は seen で重複を除き、出てくる順にファイルを返す。buildSteps は makeTargets と stages のファイルごとの処理にこれを使っている。

