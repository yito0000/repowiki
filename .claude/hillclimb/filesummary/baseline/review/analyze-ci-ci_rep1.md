# analyze-ci-ci（2 回目）

ソース：[internal/analyze/ci/ci.go](../../../../../internal/analyze/ci/ci.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 1・確かめられない 0・全 9 ブロック

## ブロック 2：重い矛盾

```text
Analyze first reads the build settings (Makefile, Dockerfile, GoReleaser), then the GitHub Actions workflows, and finally links each step to the build settings it invokes. An unreadable definition file is reported through the warn callback, and analysis of the other files continues. A nil warn is replaced with a no-op.
```

判定の理由：読めない定義ファイルは warn で知らせて続行するとあるが、ワークフローの読み込みが ErrOutside 以外のエラー（権限不足など）で失敗すると、analyzeWorkflows はエラーを返し、Analyze 全体が中断する。warn で続行するのは解析や追加に失敗した場合だけである。

```go
		if err != nil {
			return err
		}
		if err := addWorkflow(g, rel, data, warn); err != nil {
```

## ブロック 9：細かい矛盾

```text
Small YAML helpers are shared across the file. lookup finds a key in a mapping node. stringList and scalarOrList normalize a scalar or a sequence into a list or a comma-joined string. endLine computes the last line a node occupies, including the body of literal and folded block scalars.
```

判定の理由：endLine が折りたたみ（folded）ブロックの本文も含めて最後の行を求めるという点が不正確である。行数は折りたたみ後の値の改行数から数えるため、`>` で複数行を書いてノードの末尾に置いた場合、改行が空白に変わり、実際より手前の行を返す。リテラル（`|`）では通常正しい。

```go
		if x.Kind == yaml.ScalarNode && (x.Style&(yaml.LiteralStyle|yaml.FoldedStyle)) != 0 {
			end += strings.Count(strings.TrimRight(x.Value, "\n"), "\n") + 1
		}
```

## ブロック 1：正しい

```text
ci.go is the entry point of the ci package. It reads CI definition files and puts workflows, jobs, steps, job dependencies and triggers into the structure graph in a form that does not depend on the CI system. Differences between CI systems are meant to stay in the part that reads the definition files.
```

判定の理由：パッケージコメントと Analyze、parseGitHubActions の構成に一致する。

## ブロック 3：正しい

```text
analyzeWorkflows lists the .yml and .yaml files in .github/workflows in sorted order and reads each one through repofs. A missing directory is not an error. Links that point outside the repository are skipped silently. A workflow that fails to parse produces a warning and is skipped.
```

判定の理由：拡張子の絞り込み、ソート、ディレクトリがない場合の nil、ErrOutside での continue、解析失敗時の警告とスキップは、いずれもコードどおりである。

## ブロック 4：正しい

```text
The workflow struct holds the nodes and edges built from one file. addWorkflow adds them to the graph only after parseGitHubActions has built all of them, so a file that fails to parse leaves no partial data in the graph.
```

判定の理由：addWorkflow は parseGitHubActions が成功した後にだけノードと辺を追加するため、解析に失敗したファイルのデータはグラフに残らない。

## ブロック 5：正しい

```text
parseGitHubActions decodes the YAML and requires a mapping at the top level. It creates a workflow node with its name, triggers and line range. For each job it creates a job node (name, runs-on, environment, uses, needs) with a contains edge from the workflow. Each step becomes a step node (name, uses with version, run, scalar with-values) with a contains edge from its job.
```

判定の理由：トップレベルのマッピングの検査、ワークフロー、ジョブ、ステップの各ノードの項目、contains の辺はコードと一致する。

## ブロック 6：正しい

```text
Each entry in a job's needs list gets a needs edge to the job it names. If the named job does not exist in the same file, a warning is emitted and no edge is added.
```

判定の理由：needs の各要素を同じファイルのジョブのキーと照合し、なければ警告して辺を張らずに continue する。

## ブロック 7：正しい

```text
triggers accepts the on value as a string, a list or a mapping. For mappings it records branch, tag, path and type filters. For schedule events it records the cron expressions.
```

判定の理由：スカラー、シーケンス、マッピングの各形式を扱い、マッピングではフィルタと schedule の cron を記録している。

## ブロック 8：正しい

```text
stepName falls back from name to uses to the first line of run. splitUses separates an action from its version at the last @, and leaves docker:// and local ./ references without a version.
```

判定の理由：stepName のフォールバック順と、splitUses の最後の @ での分割、docker:// と ./ の例外はコードどおりである。

