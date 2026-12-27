# analyze-ci-ci（2 回目）

ソース：[internal/analyze/ci/ci.go](../../../../../internal/analyze/ci/ci.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 8 ブロック

## ブロック 2：重い矛盾

```text
Analyze is the package entry point. It reads the CI definitions and build settings (Makefile, Dockerfile, GoReleaser) and adds nodes and edges, including edges from steps to the build settings they invoke. Definition files that cannot be read are reported through warn while analysis of other files continues.
```

判定の理由：「読めない定義ファイルは warn で知らせて解析を続ける」という主張が誤り。権限不足などでワークフローファイルの読み込みに失敗すると(リポジトリ外を指すリンクを除く)、analyzeWorkflows は warn を呼ばずにエラーを返し、Analyze 全体が中断する。warn で続行するのは解析やグラフへの追加に失敗した場合だけである。

```go
		if err != nil {
			return err
		}
		if err := addWorkflow(g, rel, data, warn); err != nil {
```

## ブロック 1：正しい

```text
This file reads CI definition files and adds workflows, jobs, steps, job dependencies and triggers to the structure graph. The graph form is independent of the CI type, and CI-specific differences are confined to the code that reads definition files.
```

判定の理由：ワークフロー、ジョブ、ステップ、依存、トリガーをグラフに入れる処理と、GitHub Actions 固有の読み取りが parseGitHubActions 側にあることは、コードと一致する。

## ブロック 3：正しい

```text
Analyze substitutes a no-op for a nil warn. It runs the build-file analysis first, then the workflow analysis, and finally links steps to the build files.
```

判定の理由：nil の warn を空関数に置き換え、analyzeBuild、analyzeWorkflows、linkSteps の順に実行しており、コードと一致する。

## ブロック 4：正しい

```text
analyzeWorkflows processes the .yml and .yaml files in .github/workflows in sorted order, and a missing directory is not an error. Links pointing outside the repository are skipped silently. Other read errors abort the analysis, while a failure to parse or add a workflow only produces a warning and skips that file.
```

判定の理由：拡張子の選別、ソート、ディレクトリがない場合の nil 返却、ErrOutside の無警告スキップ、その他の読み込みエラーでの中断、addWorkflow 失敗時の警告は、すべてコードどおりである。

## ブロック 5：正しい

```text
A workflow holds the nodes and edges built from one definition file. addWorkflow adds them to the graph only after the whole file has been parsed successfully, although an error from adding a node can still leave earlier nodes in the graph.
```

判定の理由：addWorkflow は parseGitHubActions の成功後にだけノードを順に追加し、AddNode が途中で失敗しても追加済みのノードを取り消さないため、記述どおりである。

## ブロック 6：正しい

```text
parseGitHubActions works on the YAML node tree, which lets it record line ranges for jobs and steps. It rejects invalid YAML and a non-mapping top level. It creates contains edges from workflow to job and job to step, and needs edges between jobs. A needs entry naming an unknown job is warned about and gets no edge.
```

判定の理由：yaml.Node の行番号から範囲を記録し、不正な YAML とマッピングでない最上位をエラーにする。contains と needs の辺の作成、未知のジョブへの needs を警告して辺を張らない点もコードと一致する。

## ブロック 7：正しい

```text
A step's display name is its name, or otherwise its uses value or the first line of its run script. splitUses separates an action reference from its version at the last "@"; docker:// and local ./ actions have no version.
```

判定の理由：stepName は name、uses、run の一行めの順に選び、splitUses は最後の「@」で分割して docker:// と ./ には版を付けないため、記述どおりである。

## ブロック 8：正しい

```text
triggers accepts the on value as a string, a list of strings or a mapping. For mappings it collects cron expressions for schedule events, and branch, tag, path and type filters for other events.
```

判定の理由：triggers はスカラー、列、マッピングを扱い、マッピングでは schedule の cron と、他のイベントの branches、tags、paths、types 系のフィルタを集めており、コードと一致する。

