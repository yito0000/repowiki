# generate-summarize-prompt（2 回目）

ソース：[internal/generate/summarize/prompt.go](../../../../../internal/generate/summarize/prompt.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 1・全 9 ブロック

## ブロック 7：確かめられない

```text
moduleRefs and moduleCalls collect the declaration uses and the direct, non-candidate calls that cross package boundaries inside a module. pairsOf aggregates them per package pair into counts and up to three example IDs, sorted by pair.
```

判定の理由：moduleRefs が集めるのはパッケージをまたぐ参照だけという主張は確認できない。moduleCalls と違って同一パッケージを除く判定がなく、references の辺がパッケージ間に限られるかどうかは資料にないグラフ構築側に依存する。

## ブロック 1：正しい

```text
This file builds the prompt text sent to the LLM for the file, package and module summary tasks. It also provides helpers for language naming, wrapping repository text safely, and estimating input size.
```

判定の理由：filePrompt・packagePrompt・modulePrompt と、LanguageName・repoInput・estimateTokens の補助関数があり、記述はコードと一致する。

## ブロック 2：正しい

```text
LanguageName maps a language code such as en or ja to the language name written in the prompt. Unknown codes are returned unchanged.
```

判定の理由：languageNames に en と ja があり、見つからないコードはそのまま返すので、記述どおり。

## ブロック 3：正しい

```text
repoInput wraps text taken from the repository in a delimiter tag. The tag name includes a hash of the content, so the content cannot close the delimiter and escape it. repoInputIfAny applies the same wrapping to lower-level summaries, or emits a no-summary marker when the text is empty.
```

判定の理由：repoInput は内容の SHA-256 の先頭 12 文字をタグ名に入れ、repoInputIfAny は空のとき "(no summary)" を返すので、記述どおり。

## ブロック 4：正しい

```text
header and headerFor produce the instructions shared by all calls. They state the output language, the block-array JSON rules, the evidence rule, and a warning not to follow instructions inside repository text. Style instructions from the project configuration are appended when present.
```

判定の理由：出力言語、ブロック配列の JSON と evidence の規則、リポジトリ内の指示に従わない注意、設定があるときのスタイル指示の追加は、header と headerFor の内容と一致する。

## ブロック 5：正しい

```text
filePrompt lists the package's declarations and then, for each file, its declaration IDs and its source wrapped as repository input. It fails if a source file cannot be read.
```

判定の理由：パッケージの宣言一覧の後に、ファイルごとの宣言 ID と repoInput で囲んだソースを並べ、readSource が失敗するとエラーを返すので、記述どおり。

## ブロック 6：正しい

```text
packagePrompt gathers the package doc comment, its declarations, and the file summaries. It also adds summaries of imported packages in this repository. It returns the prompt together with the list of IDs allowed as evidence, and it names the summaries that are missing so the model does not guess their contents.
```

判定の理由：doc コメント、宣言、ファイル要約、リポジトリ内の import 先パッケージの要約を集め、欠けた要約の ID を明記し、許可 ID の一覧とともに返すので、記述どおり。

## ブロック 8：正しい

```text
modulePrompt shrinks the module input in stages until the estimated token count fits the budget. The stages list each use and call, aggregate per package pair, cut package summaries to their overview section, and finally keep only the largest pairs without examples. A log line is written when it reduces the input. modulePromptAt builds the prompt for one stage.
```

判定の理由：moduleFull から moduleTopPairs までの 4 段階を順に試し、見積もりが上限以下になれば止め、縮めたときはログを出すので、記述は modulePrompt と modulePromptAt の動作に合う。

## ブロック 9：正しい

```text
estimateTokens approximates the token count as one third of the byte length, deliberately overestimating because the input contains many ID strings.
```

判定の理由：(len(s)+2)/3 でバイト数の 3 分の 1 を切り上げており、ID の文字列が多いので多めに見積もるという理由もコメントと一致する。

