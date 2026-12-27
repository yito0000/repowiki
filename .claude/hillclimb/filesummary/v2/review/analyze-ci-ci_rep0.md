# analyze-ci-ci（1 回目）

ソース：[internal/analyze/ci/ci.go](../../../../../internal/analyze/ci/ci.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 10 ブロック

## ブロック 6：重い矛盾

```text
addWorkflow adds all nodes and edges of a parsed workflow to the graph only after the whole file has been parsed successfully, so a failed file leaves no partial nodes behind.
```

判定の理由：「失敗したファイルは部分的なノードを残さない」が誤り。解析の失敗では何も残らないが、ノードは一つずつ g に追加され、途中で AddNode がエラーを返すとそのまま return し、追加済みのノードを取り消さないので、追加に失敗した場合は部分的なノードが残る。

```go
	for _, n := range w.nodes {
		if err := g.AddNode(n); err != nil {
			return err
		}
	}
```

## ブロック 1：正しい

```text
ci.go is the entry point of the CI analysis package. Analyze reads build configuration files first, then GitHub Actions workflow files, and finally links workflow steps to the build configurations they invoke.
```

判定の理由：Analyze は analyzeBuild、analyzeWorkflows、bf.linkSteps の順に呼んでおり、記述どおりである。

## ブロック 2：正しい

```text
The package keeps CI-system-specific parsing isolated to reading definition files, so the resulting graph uses a CI-independent shape of workflows, jobs, steps, job dependencies, and triggers.
```

判定の理由：パッケージコメントの方針どおり、GitHub Actions 固有の解釈は parseGitHubActions とその補助関数にあり、グラフには共通のワークフロー、ジョブ、ステップ、needs、トリガーの形で入る。

## ブロック 3：正しい

```text
analyzeWorkflows lists the .yml and .yaml files in the GitHub Actions workflows directory in sorted order. A missing directory is not an error, and links that point outside the repository are skipped.
```

判定の理由：.yml と .yaml のファイルを集めて sort.Strings で並べ、ErrNotExist なら nil を返し、repofs.ErrOutside なら continue するので正しい。

## ブロック 4：正しい

```text
A workflow file that cannot be parsed or added is reported through the warn callback and skipped, while the remaining files continue to be analyzed.
```

判定の理由：addWorkflow が解析や追加のエラーを返すと、warn で知らせて次のファイルへ進むので正しい。

## ブロック 5：正しい

```text
parseGitHubActions builds a workflow node, job nodes, and step nodes from the YAML document, with contains edges from workflow to job and job to step, and needs edges between jobs. A needs reference to an unknown job is warned about and no edge is added for it.
```

判定の理由：ノード、contains の辺、needs の辺の作り方は記述どおりで、未知のジョブへの needs は warn を出して continue し、辺を張らない。

## ブロック 7：正しい

```text
triggers converts the on key into a list of events. It accepts a single string, a sequence of strings, or a mapping, and in the mapping form it collects schedule cron entries and filter lists such as branches, tags, paths, and types.
```

判定の理由：triggers はスカラー、列、マッピングを扱い、マッピングでは schedule の cron と branches、tags、paths、types などのフィルターを集めるので正しい。

## ブロック 8：正しい

```text
splitUses separates an action reference such as actions/setup-go@v5 into its action name and version. docker:// references and local ./ paths have no version.
```

判定の理由：splitUses は最後の @ で名前と版に分け、docker:// と ./ で始まる参照には空の版を返すので正しい。

## ブロック 9：正しい

```text
stepName chooses a display name for a step: its name if set, otherwise its uses reference, otherwise the first line of its run script.
```

判定の理由：stepName は Name、Uses、Run の最初の行の順に選ぶので正しい。

## ブロック 10：正しい

```text
Small YAML helpers support the parser. lookup finds a mapping value by key, stringList and scalarOrList normalize scalars and sequences into strings, and endLine estimates the last source line of a node, including literal and folded block scalars.
```

判定の理由：lookup、stringList、scalarOrList、endLine の動作は記述どおりで、endLine はリテラルと折り畳みのブロックスカラーの行数も加える。

