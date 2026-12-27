# analyze-golang-entry-cli（1 回目）

ソース：[internal/analyze/golang/entry/cli.go](../../../../../internal/analyze/golang/entry/cli.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 8 ブロック

## ブロック 4：重い矛盾

```text
walker.flag handles calls into the standard flag package. A flag defined on a named FlagSet belongs to the subcommand of that name. Other flags belong to the binary itself. A FlagSet's Parse call creates the subcommand, so FlagSets that are only passed to a library do not become commands. A FlagSet with an empty name or the binary's name is treated as the binary itself.
```

判定の理由：「名前が空の FlagSet はバイナリ自身として扱われる」という記述が誤り。空名を除外するのは Parse の分岐だけで、空名の FlagSet にフラグを定義した場合は name != root しか確認しないため、cmd が root ではなく root+" " という別のコマンドになる。

```go
			if name, ok := w.flagSets[w.info.Uses[id]]; ok && name != root {
				cmd = root + " " + name
			}
```

## ブロック 1：正しい

```text
This file detects command-line entry points in analyzed Go code. It covers the standard flag package and its FlagSet subcommands, cobra command trees with pflag flags, and gRPC service registrations. Results are added to the structure graph as command, flag and service nodes.
```

判定の理由：flag、cobra/pflag、gRPC 登録の検出と、command・flag・service ノードの追加はいずれもコードどおりである。

## ブロック 2：正しい

```text
parseFlagFunc maps a flag or pflag definition function name, such as String, IntVar or BoolP, to a flagArgs value. That value holds the flag type and the argument positions of name, shorthand, default and usage, with -1 for absent ones. The P variants are accepted only for pflag, and Count has no default.
```

判定の理由：型と引数位置の対応、無い項目の -1、allowP のときだけ P 付きを受け付けること、Count に既定値が無いことはコードと一致する。

## ブロック 3：正しい

```text
walker.flagData reads the constant text of the call arguments at the positions given by flagArgs and builds a FlagData. It fails when the flag name is not a constant.
```

判定の理由：flagData は flagArgs の位置の引数を constText で読み、名前が定数として読めなければ false を返す。

## ブロック 5：正しい

```text
extractor.ensureCommand creates a command node for a space-separated path if it does not exist yet. It also creates every ancestor and links each parent to its child with a contains edge. extractor.addFlag adds a flag node under its command, also with a contains edge.
```

判定の理由：ensureCommand は未登録のノードを作り、最後の空白で区切って再帰的に祖先を作って contains 辺で結ぶ。addFlag も contains 辺でフラグを追加する。

## ブロック 6：正しい

```text
cobraState collects the cobra command tree across functions. It records commands bound to variables, parent-child edges from AddCommand, and flags. A flag may be defined through Flags(), PersistentFlags() or LocalFlags(), or through a variable assigned from one of them. bindCommand reads the Use and Short fields from a cobra.Command composite literal, and the command is kept only when Use is set.
```

判定の理由：cobraState の各フィールド、Flags/PersistentFlags/LocalFlags と flagVars 経由の解決、Use が空なら登録しない bindCommand の動作と一致する。

## ブロック 7：正しい

```text
walker.cobraCall records AddCommand relations and pflag flag definitions. It resolves the owning command from the receiver, using the helpers cobraRecv and identObj. cobraState.flush then computes each command's name path from the root, sorts the paths, and emits the commands and flags into the graph.
```

判定の理由：cobraCall は AddCommand の親子関係と pflag の定義を記録し、flush はルートからのパスを求めて並べ替え、コマンドとフラグをグラフに入れる。

## ブロック 8：正しい

```text
walker.grpc detects calls to generated Register<Service>Server functions and adds a service node. It also accepts the grpc-gateway Register<Service>HandlerServer form, where the third argument is read as the implementation. When the argument has a concrete type, it adds a serves edge from the service to that type. Interface-typed arguments are skipped.
```

判定の理由：正規表現による検出、HandlerServer 形式で第 3 引数を実装とする処理、具象型への serves 辺、インターフェース型で辺を張らないことはコードどおりである。

