# generate-summarize-prompt（2 回目）

ソース：[internal/generate/summarize/prompt.go](../../../../../internal/generate/summarize/prompt.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 2・全 8 ブロック

## ブロック 4：確かめられない

```text
The file prompt lists the declarations of the package and of each file, then includes each file's source read from the repository root. Its allowed evidence IDs are the package, file, and declaration IDs it lists.
```

判定の理由：宣言の一覧とソースを含める点は正しいが、許可される証拠 ID の集合についての主張は確認できない。filePrompt は文字列とエラーだけを返し、許可 ID を決めるとみられる Runner.fileAllowed は summarize.go にあって本体が示されていない。

## ブロック 6：確かめられない

```text
moduleRefs collects declarations used across packages inside a module, and moduleCalls collects direct cross-package calls while skipping candidate calls. Both serve as the raw material for the module prompt.
```

判定の理由：moduleCalls が候補を除きパッケージをまたぐ呼び出しだけを集める点は正しい。一方、moduleRefs は参照先がモジュール内かだけを調べ、同じパッケージへの参照を除いていないため、パッケージをまたぐ参照だけになるかは references の辺の作り方次第で、この資料からは確認できない。

## ブロック 1：正しい

```text
This file builds the prompts that the summarizer sends to the language model for source files, packages, and Go modules. It also holds the shared helpers that wrap repository text and the common instructions.
```

判定の理由：filePrompt、packagePrompt、modulePrompt がそれぞれのプロンプトを作り、repoInput と header/headerFor が共通の補助関数としてこのファイルにある。

## ブロック 2：正しい

```text
Text taken from the repository is wrapped in delimiters whose names include a hash of the content. Because of this, the content cannot write its own closing delimiter to escape the data region.
```

判定の理由：repoInput は中身の SHA-256 の先頭 12 桁を区切りの名前に入れており、記述と一致する。

## ブロック 3：正しい

```text
The header functions build the instructions shared by every call. They set the role, the output language from the options, the rules for the response shape, and the rule that repository text is material only. Project style instructions from the configuration are appended when present.
```

判定の理由：headerFor は役割、出力言語、応答の形の規則、リポジトリの文字列を素材としてのみ扱う規則を書き、Instructions が空でなければ追記する。

## ブロック 5：正しい

```text
The package prompt includes the package doc comment, its declarations, the summaries of its files, and the summaries of the repository packages it imports. Summaries that are unavailable are named so the model does not guess their contents.
```

判定の理由：packagePrompt はドキュメントコメント、宣言、ファイルの要約、import するリポジトリ内パッケージの要約を含め、欠けた要約の ID を推測しないよう指示して列挙する。

## ブロック 7：正しい

```text
The module prompt checks an estimated token count against a fixed input budget of 200000 tokens. If the input is too large, it tries progressively reduced levels until one fits. The estimate counts one token per three bytes, which is deliberately high.
```

判定の理由：ModuleInputBudget は 200000 で、modulePrompt は見積もりが上限以下になるまで段階を進める。estimateTokens はバイト数の 3 分の 1 で多めに見積もる。

## ブロック 8：正しい

```text
pairsOf groups uses and calls by source and target package pair, counting each kind and keeping up to three example IDs per pair. The module prompt renders these pairs at the reduced levels. At the full level it lists each reference and call individually.
```

判定の理由：pairsOf は組ごとに参照と呼び出しを別々に数え、例を最大 3 件残す。modulePromptAt は縮めた段階で組を並べ、moduleFull では参照と呼び出しを一件ずつ並べる。

