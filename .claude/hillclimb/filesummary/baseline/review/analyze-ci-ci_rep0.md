# analyze-ci-ci（1 回目）

ソース：[internal/analyze/ci/ci.go](../../../../../internal/analyze/ci/ci.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 2・確かめられない 0・全 8 ブロック

## ブロック 2：重い矛盾

```text
Analyze first reads the build settings (Makefile, Dockerfile, GoReleaser), then the workflows. It finally links each step to the build settings it calls. Unreadable definition files are reported through the warn callback, and analysis continues with the other files. A nil warn is replaced by a no-op.
```

判定の理由：「読めない定義ファイルは warn で知らせて解析を続ける」が誤り。警告して続行するのは addWorkflow の失敗（不正な YAML など）だけで、権限不足などで repofs.ReadFile が ErrOutside 以外のエラーを返すと、warn を呼ばずにエラーを返し、Analyze 全体が中断する。

```go
		if err != nil {
			return err
		}
		if err := addWorkflow(g, rel, data, warn); err != nil {
```

## ブロック 4：細かい矛盾

```text
parseGitHubActions turns one workflow file into a workflow value holding nodes and edges. addWorkflow adds them to the graph only after parsing has fully succeeded, so a failed file leaves no partial result.
```

判定の理由：「失敗したファイルは部分的な結果を残さない」は解析の失敗では正しいが、解析後に g.AddNode が途中でエラーを返した場合は成り立たない。それまでに追加したノードは取り消されず、グラフに残る。これは通常は起きない状態である。

```go
	for _, n := range w.nodes {
		if err := g.AddNode(n); err != nil {
			return err
		}
	}
```

## ブロック 8：細かい矛盾

```text
The YAML helpers are lookup, which finds a key in a mapping node, stringList and scalarOrList, which normalize scalar or list values, and endLine. endLine returns the last line of a node, including the body of literal and folded block scalars.
```

判定の理由：endLine が折り畳みブロックスカラーの本文を含む最後の行を返すという点が誤り。行数を解析後の値の改行数から数えるため、複数行の > ブロックでは改行が空白に畳まれ、実際の最終行より小さい値になる。リテラル（|）の通常の形では正しい。

```go
		if x.Kind == yaml.ScalarNode && (x.Style&(yaml.LiteralStyle|yaml.FoldedStyle)) != 0 {
			end += strings.Count(strings.TrimRight(x.Value, "\n"), "\n") + 1
		}
```

## ブロック 1：正しい

```text
This file is the entry point of the ci package. It reads CI definition files and adds workflows, jobs, steps, job dependencies and triggers to the structure graph in a form that does not depend on the CI system. Only the part that reads definition files is specific to each CI system.
```

判定の理由：公開関数 Analyze がこのファイルにあり、ワークフロー、ジョブ、ステップ、needs、トリガーを汎用のグラフ型で追加している。GitHub Actions 固有の処理も定義ファイルを読む部分にあり、記述はコードと合う。

## ブロック 3：正しい

```text
analyzeWorkflows lists the .yml and .yaml files in the .github/workflows directory in sorted order. A missing directory is not an error. Files are read through repofs, and files whose links point outside the repository are skipped silently. A workflow that fails to parse produces a warning and is skipped.
```

判定の理由：拡張子による選別、ソート、ディレクトリがない場合の nil 返却、ErrOutside の無警告スキップ、解析失敗時の警告とスキップは、いずれも analyzeWorkflows のコードどおり。

## ブロック 5：正しい

```text
The parser creates a workflow node, a job node for each job and a step node for each step, with line ranges. Contains edges link a workflow to its jobs and a job to its steps. Needs edges link a job to the jobs it depends on. A needs entry that names an unknown job produces a warning and no edge.
```

判定の理由：ワークフロー、ジョブ、ステップの各ノードと行範囲、contains と needs の辺、未知のジョブへの needs を警告して辺を張らない処理は、いずれも parseGitHubActions のとおり。

## ブロック 6：正しい

```text
triggers accepts the on value as a scalar, a list or a mapping. For mappings it also reads schedule cron entries and the branch, tag, path and type filters.
```

判定の理由：triggers はスカラー、列、マッピングを処理する。マッピングでは schedule の cron と、branches、tags、paths（それぞれの -ignore を含む）、types を読む。

## ブロック 7：正しい

```text
splitUses separates an action reference into the action and its version at the last @. docker:// and local ./ references have no version. stepName uses the step name, then the uses value, then the first line of run.
```

判定の理由：splitUses は最後の @ で分割し、docker:// と ./ には空の版を返す。stepName は Name、Uses、Run の一行めの順に選ぶ。いずれも記述と合う。

