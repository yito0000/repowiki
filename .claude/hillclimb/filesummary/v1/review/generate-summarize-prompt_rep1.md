# generate-summarize-prompt（2 回目）

ソース：[internal/generate/summarize/prompt.go](../../../../../internal/generate/summarize/prompt.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 1・全 10 ブロック

## ブロック 8：確かめられない

```text
`moduleRefs` collects declaration references that cross packages within a module, and `moduleCalls` collects cross-package calls, excluding those marked as candidates. `pairsOf` aggregates both into counts and up to three examples per package pair.
```

判定の理由：moduleRefs がパッケージをまたぐ参照だけを集めるという主張は確認できない。コードは参照先がモジュール内かだけを調べ、同じパッケージへの参照を除く条件がなく、references の辺がパッケージ間に限られるかは資料に示されていない。moduleCalls と pairsOf の説明は正しい。

## ブロック 1：正しい

```text
This file builds the text of the LLM prompts for file, package and module summaries. It holds the shared instruction header, delimits repository content, and shrinks module input when it is too large.
```

判定の理由：ファイル・パッケージ・モジュールの各プロンプト生成、共通ヘッダー、区切り、モジュール入力の縮小はすべてコードにある。

## ブロック 2：正しい

```text
`repoInput` wraps repository strings in delimiters whose tag name includes a hash of the content, so the content cannot write the closing delimiter and escape.
```

判定の理由：repoInput は中身の SHA-256 の先頭 12 桁をタグ名に入れて囲んでおり、記述どおりである。

## ブロック 3：正しい

```text
`repoInputIfAny` delimits lower-level summaries the same way: although an LLM wrote them, they were derived from repository content. For a blank summary it returns a "(no summary)" line.
```

判定の理由：空白だけの要約には "(no summary)" の行を返し、それ以外は repoInput で囲むので、記述どおりである。

## ブロック 4：正しい

```text
`headerFor` gives the instructions common to all calls: the output language, a response-shape rule supplied by the caller, and a warning not to follow instructions inside repository input. Style instructions from the project configuration are appended when present. `header` supplies the shape rules for calls that return an array of blocks.
```

判定の理由：headerFor は言語、shape、リポジトリ入力内の指示に従わない注意を書き、設定の指示が空でなければ追記する。header はブロック配列用の形の規則を渡している。

## ブロック 5：正しい

```text
`LanguageName` turns the codes `en` and `ja` into language names for the prompt and returns any other code unchanged.
```

判定の理由：languageNames には en と ja だけがあり、それ以外のコードはそのまま返される。

## ブロック 6：正しい

```text
`filePrompt` covers several files of one package in one call. It lists the package declarations, then each file's declaration IDs and delimited source, and returns an error if a source file cannot be read.
```

判定の理由：パッケージの宣言一覧の後に、各ファイルの宣言 ID と区切られたソースを並べ、readSource が失敗するとエラーを返す。

## ブロック 7：正しい

```text
`packagePrompt` combines the package doc comment, its declarations, its file summaries and the summaries of imported packages in the repository. It also returns the IDs allowed as evidence. Missing summaries are named so the model does not guess their content.
```

判定の理由：doc コメント、宣言、ファイル要約、import するパッケージの要約を組み合わせ、allowed を返し、欠けた要約の ID を推測しないよう明記している。

## ブロック 9：正しい

```text
`modulePrompt` keeps module input within a 200,000-token budget by trying four levels in turn: every reference and call, aggregation per package pair, package summaries cut to their overview, and finally only the largest pairs that fit, without examples. It logs when it reduces the input, and the last level is used even if the estimate still exceeds the budget.
```

判定の理由：上限 200000 トークンに対し四段階を順に試し、縮めたときは Log に記録し、最後の段階でも超える場合はその結果をそのまま返すので、記述どおりである。

## ブロック 10：正しい

```text
`estimateTokens` counts one token per three bytes, deliberately estimating high because the input contains many ID strings.
```

判定の理由：estimateTokens は (len(s)+2)/3 でバイト数の 3 分の 1 を切り上げており、ID が多いため多めに見積もるという理由もコメントにある。

