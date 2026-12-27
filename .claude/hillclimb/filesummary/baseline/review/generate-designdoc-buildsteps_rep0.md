# generate-designdoc-buildsteps（1 回目）

ソース：[internal/generate/designdoc/buildsteps.go](../../../../../internal/generate/designdoc/buildsteps.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 5 ブロック

## ブロック 1：正しい

```text
This file writes the build-related parts of the build and deploy design page. It reports facts from Makefile targets, Dockerfile stages and GoReleaser settings. It also lists what each CI job builds and where it sends the result.
```

判定の理由：buildSteps が Makefile・Dockerfile・GoReleaser の事実を書き、jobOutputs が「ジョブが作るものと出す先」の節をジョブごとに書くため、記述はコードと一致する。

## ブロック 2：正しい

```text
jobOutputs writes a section for each job. It adds the LLM descriptions when an LLM block builder is set. For each step it lists the build nodes the step invokes, each with a linked label. It also parses the step's run commands. For make and docker commands it reports a note when the Makefile target or Dockerfile cannot be identified.
```

判定の理由：ジョブごとの見出し、LLMBlock が nil でないときの説明の追加、EdgeInvokes の先のリンク付きラベル、ParseCommands による make と docker の特定不能の注記は、いずれも jobOutputs のコードどおりである。

## ブロック 3：正しい

```text
buildSteps returns without output when there are no Makefile targets, Dockerfile stages or GoReleaser configs. Otherwise it writes a Makefile table for each file with target, prerequisites, recipe and calling jobs. It adds a flowchart of target dependencies when any exist. It sorts Dockerfile stages by file and in-file order, and shows their base image, copied stages and calling jobs. For final stages it also lists artifacts, ENTRYPOINT, CMD and EXPOSE. For each GoReleaser config it lists OS, architecture, binaries, formats and destinations.
```

判定の理由：空のときの早期 return、Makefile の表と依存の図、ステージのファイル順と Index 順の並べ替え、最終ステージの項目、GoReleaser の各項目は、いずれも buildSteps のコードと一致する。

## ブロック 4：正しい

```text
buildNodeLabel turns a Makefile target, Docker stage or GoReleaser node into a short label with a link to its definition. It falls back to the node ID for other kinds. jobCallers finds the jobs whose steps invoke a build node and returns their keys as a de-duplicated joined list.
```

判定の理由：buildNodeLabel は3種類のノードをリンク付きラベルにし、それ以外は code(n.ID) を返す。jobCallers は呼び出し元のジョブを seen で重複なく集め、キーを連結して返すため、記述は正しい。

## ブロック 5：正しい

```text
destinationLabel maps a release destination kind, such as brew, docker or scoop, to a display name. It uses the raw kind when the kind is unknown and appends the target when one exists. filesOf returns the distinct definition files of nodes in first-seen order.
```

判定の理由：destinationLabel は種類を表示名に変換し、未知なら d.Kind を使い、Target があれば付け足す。filesOf は定義ファイルを初出順に重複なく返すため、記述は正しい。

