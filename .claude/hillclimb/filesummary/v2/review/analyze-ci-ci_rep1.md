# analyze-ci-ci（2 回目）

ソース：[internal/analyze/ci/ci.go](../../../../../internal/analyze/ci/ci.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 1・確かめられない 0・全 7 ブロック

## ブロック 7：重い矛盾

```text
Helper functions read the YAML node tree: lookup finds a mapping value by key, stringList and scalarOrList accept either a scalar or a sequence, and endLine computes the last source line of a node, including multi-line literal and folded blocks.
```

判定の理由：endLine が複数行の folded ブロックの最終行も求めるという主張が誤り。折り畳み後の x.Value の改行数を数えるため、`run: >` のように複数行を書いた通常の folded ブロックでは改行が空白に変わっており、実際より手前の行を返す。

```go
		if x.Kind == yaml.ScalarNode && (x.Style&(yaml.LiteralStyle|yaml.FoldedStyle)) != 0 {
			end += strings.Count(strings.TrimRight(x.Value, "\n"), "\n") + 1
		}
```

## ブロック 4：細かい矛盾

```text
A workflow file is added to the graph all-or-nothing: its nodes and edges are built first, and only if the parse succeeds are they inserted. A file that fails to parse is reported through the warning callback and skipped, and the other files continue to be analyzed.
```

判定の理由：「all-or-nothing」が誤り。解析に成功した後、AddNode が途中のノードでエラーを返すと(ノードの追加が拒否される通常は起きない状態)、それまでに足したノードは取り消されずグラフに残る。解析失敗時の警告とスキップの説明は正しい。

```go
	for _, n := range w.nodes {
		if err := g.AddNode(n); err != nil {
			return err
		}
	}
```

## ブロック 1：正しい

```text
ci.go is the entry point of the CI analysis package. Analyze reads the build configuration files first, then the GitHub Actions workflow files, and finally links workflow steps to the build configurations they invoke, adding the results to the repository graph.
```

判定の理由：Analyze は analyzeBuild、analyzeWorkflows、bf.linkSteps の順に呼んでおり、記述と一致する。

## ブロック 2：正しい

```text
The package stores CI results in a CI-system-independent graph shape, so the GitHub Actions specific parsing stays confined to the workflow file reading code.
```

判定の理由：グラフには汎用の WorkflowData、JobData、StepData を入れ、GitHub Actions 固有の解釈は ci.go の読み取り部分にあり、パッケージコメントとも一致する。

## ブロック 3：正しい

```text
Workflow files are read from the workflows directory, sorted by name, and only .yml and .yaml files are considered. Files that resolve outside the repository are skipped silently, while other read errors stop the analysis.
```

判定の理由：拡張子の絞り込み、名前順のソート、ErrOutside のときの警告なしの continue、その他の読み取りエラーの return がすべてコードどおりである。

## ブロック 5：正しい

```text
parseGitHubActions maps each workflow to a workflow node, each job to a job node contained by it, and each step to a step node contained by its job. It also records needs relations between jobs and warns about references to unknown jobs. Trigger events are taken from the on key, which may be a string, a list, or a mapping.
```

判定の理由：ワークフロー、ジョブ、ステップのノードと contains の辺、needs の辺と未知ジョブの警告、on の三つの形の扱いがコードと一致する。

## ブロック 6：正しい

```text
Step uses values are split into an action name and a version at the last @, while docker:// references and local ./ actions are kept whole without a version. Step display names fall back from name to uses to the first line of run.
```

判定の理由：splitUses は最後の @ で分け、docker:// と ./ はそのまま返す。stepName は name、uses、run の一行めの順に選ぶ。

