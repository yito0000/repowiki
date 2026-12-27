# generate-summarize-prompt（1 回目）

ソース：[internal/generate/summarize/prompt.go](../../../../../internal/generate/summarize/prompt.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 12 ブロック

## ブロック 1：正しい

```text
This file builds the LLM prompts for file, package and module summaries. It also holds the instructions shared between calls and the delimiting of repository text, and it shrinks module input that exceeds a size budget.
```

判定の理由：filePrompt・packagePrompt・modulePrompt、共通の指示、repoInput、予算による縮小がすべてこのファイルにあり、記述どおりです。

## ブロック 2：正しい

```text
`repoInput` wraps repository text in a tag whose name includes a hash of the content. According to its comment, this stops the content from writing its own closing delimiter and escaping the block.
```

判定の理由：タグ名に内容の SHA-256 の先頭 12 桁が入り、コメントの説明も記述と一致します。

## ブロック 3：正しい

```text
`repoInputIfAny` returns a "(no summary)" marker for blank text and otherwise delimits it like repository input. Its comment explains that lower-level summaries are LLM-written but derived from repository content, so they are treated the same way.
```

判定の理由：空白だけの文字列には "(no summary)" を返し、それ以外は repoInput で囲みます。コメントの内容も一致します。

## ブロック 4：正しい

```text
`headerFor` writes the rules common to all calls: the output language, a caller-supplied rule about the response shape, and the warning not to follow instructions inside repository input. Configured style instructions are appended, to be followed unless they conflict with those rules. `header` builds on it with the rules for calls that return an array of blocks.
```

判定の理由：headerFor は言語、shape、リポジトリ入力内の指示に従わない旨を書き、設定があればスタイル指示を追加します。header はブロック配列用の規則を渡して headerFor を呼びます。

## ブロック 5：正しい

```text
`LanguageName` turns a language code into the name written in prompts. It knows English and Japanese and returns any other code unchanged.
```

判定の理由：languageNames には en と ja だけがあり、それ以外のコードはそのまま返します。

## ブロック 6：正しい

```text
`filePrompt` lists the package's declarations and then, for each file in the task, the IDs it contains and its delimited source. It returns an error if a source file cannot be read.
```

判定の理由：パッケージの宣言一覧の後に、各ファイルの含む ID と区切られたソースを書き、readSource が失敗するとエラーを返します。

## ブロック 7：正しい

```text
`packagePrompt` combines the package doc comment, its declarations, the file summaries and the summaries of imported packages in the repository. It returns the prompt with the allowed evidence IDs, and names any unavailable summaries so the model does not guess their contents.
```

判定の理由：doc コメント、宣言、ファイル要約、import 先パッケージの要約をまとめ、許可された ID も返します。欠けた要約は推測しないよう名前を挙げています。

## ブロック 8：正しい

```text
For module summaries, `moduleRefs` collects uses of declarations across packages of the module. `moduleCalls` collects cross-package call edges, excluding those marked as candidates.
```

判定の理由：moduleRefs はモジュール内パッケージの宣言への参照を集め、moduleCalls は Candidate の辺と同一パッケージ内の呼び出しを除いています。記述を偽とするコードはありません。

## ブロック 9：正しい

```text
`modulePrompt` rebuilds the input at increasingly reduced levels until the estimate fits the budget of 200000 tokens, and logs when it had to reduce it. If even the last level is estimated to exceed the budget, that prompt is still returned.
```

判定の理由：見積もりが moduleBudget（既定 200000）以下になるまで段階を上げ、縮小時は Log が設定されていれば記録します。最終段階でも超える場合はそのプロンプトを返します。

## ブロック 10：正しい

```text
`modulePromptAt` renders one level. The levels are: every use and call listed individually; aggregation per package pair with examples; package summaries also cut to their overview; and finally only the pairs with the most uses and calls, without examples, as many as fit, with a count of those omitted.
```

判定の理由：4 つの段階の内容と、最終段階で収まるだけの組を件数順に並べて省いた数を注記する動作が、コードと一致します。

## ブロック 11：正しい

```text
`pairsOf` counts uses and calls per package pair and returns the pairs ordered by ID. Each pair keeps up to three distinct example targets, taken in ID order.
```

判定の理由：組ごとに参照と呼び出しを数え、from と to の ID 順に返します。例は重複を除いて ID 順に最大 3 件です。

## ブロック 12：正しい

```text
`estimateTokens` takes a third of the byte length. Its comment says this deliberately errs high because the input contains many ID strings.
```

判定の理由：(len(s)+2)/3 でバイト数の 3 分の 1（切り上げ）を返し、コメントにも ID が多いため多めに見積もるとあります。

