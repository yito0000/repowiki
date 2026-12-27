# analyze-ci-ci（1 回目）

ソース：[internal/analyze/ci/ci.go](../../../../../internal/analyze/ci/ci.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 2・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 2：重い矛盾

```text
Analyze is the entry point. It reads the CI definitions and the build settings (Makefile, Dockerfile, GoReleaser) under the repository root, adds nodes and edges to the graph, and links each step to the build settings it calls. Unreadable definition files are reported through warn and the rest are still analyzed.
```

判定の理由：「読めない定義ファイルは warn で知らせ、残りの解析を続ける」が誤り。警告して続けるのは YAML の解析などに失敗した場合だけで、権限不足などでワークフローファイルの読み込み自体が失敗すると(リポジトリ外を指す場合を除く)、エラーを返して解析全体が中断する。

```go
		if err != nil {
			return err
		}
		if err := addWorkflow(g, rel, data, warn); err != nil {
```

## ブロック 9：重い矛盾

```text
Node source ranges come from the YAML positions. The end line is found by walking the node's children and counting the extra lines of literal and folded block scalars.
```

判定の理由：「ノードの範囲は YAML の位置から得て、終了行は子ノードをたどって求める」はジョブとステップにだけ当てはまる。ワークフローノードでは入力によらず常に誤りで、開始行は 1 に固定され、終了行はファイルの改行数から数えた行数になる。

```go
	w.nodes = append(w.nodes, graph.Node{ID: wfID, Kind: graph.KindWorkflow, Name: name, Location: graph.Location{File: rel, StartLine: 1, EndLine: lines}, Data: wd})
```

## ブロック 1：正しい

```text
Package ci reads CI definition files and records workflows, jobs, steps, job dependencies and triggers in the structure graph. The graph form does not depend on the CI system, and system-specific differences are confined to the code that reads the definition files.
```

判定の理由：パッケージコメントと、parseGitHubActions が汎用の graph ノードと辺を作る実装に一致する。

## ブロック 3：正しい

```text
Analyze runs in a fixed order: build settings are analyzed first, then workflows, and finally the steps are linked to the build settings. A nil warn function is replaced with a no-op.
```

判定の理由：Analyze は analyzeBuild、analyzeWorkflows、linkSteps の順に呼び、warn が nil なら何もしない関数に置き換えるので、記述どおり。

## ブロック 4：正しい

```text
Workflow discovery covers only the .yml and .yaml files directly inside .github/workflows, processed in sorted name order. A missing directory is not an error. Files that resolve outside the repository are skipped here without a warning, while other read errors abort the analysis.
```

判定の理由：拡張子による選別、名前順の処理、ディレクトリがない場合の nil 返却、ErrOutside の無警告スキップ、その他の読み込みエラーでの中断は、すべて analyzeWorkflows の実装と一致する。

## ブロック 5：正しい

```text
Each file is parsed completely into a temporary set of nodes and edges before anything is added to the graph, so a file that fails to parse contributes nothing and only produces a warning. Invalid YAML or a top level that is not a mapping counts as such a failure.
```

判定の理由：parseGitHubActions が workflow 構造体を作り終えてから addWorkflow がグラフに足す。不正な YAML やマッピングでないトップレベルはエラーになり、呼び出し元が警告してそのファイルを飛ばす。

## ブロック 6：正しい

```text
The GitHub Actions parser produces a workflow node, job nodes and step nodes, joined by containment edges, plus a needs edge for each dependency between jobs. A dependency on an unknown job is warned about and gets no edge. Jobs record attributes such as runner, environment, reusable workflow and needs, and steps record the action, version, script and scalar inputs.
```

判定の理由：ノード、包含の辺、needs の辺、未知のジョブへの警告と辺の省略、ジョブとステップが記録する属性は、いずれも parseGitHubActions の実装と一致する。

## ブロック 7：正しい

```text
The on value may be a single event, a list or a mapping. In the mapping form, schedule entries collect their cron expressions, and other events collect branch, tag, path and type filters.
```

判定の理由：triggers はスカラー、列、マッピングを扱い、schedule では cron を、ほかのイベントでは branches、tags、paths、types の各フィルタを集めるので、記述どおり。

## ブロック 8：正しい

```text
A step's display name is its name, falling back to its uses value or the first line of its run script. A uses value is split into action and version, while docker:// and local actions carry no version.
```

判定の理由：stepName は Name、Uses フィールド、run の一行めの順に選び、splitUses は docker:// と ./ で始まるものに版を付けないので、記述と一致する。

