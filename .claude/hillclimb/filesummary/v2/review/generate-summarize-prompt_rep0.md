# generate-summarize-prompt（1 回目）

ソース：[internal/generate/summarize/prompt.go](../../../../../internal/generate/summarize/prompt.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 1・全 9 ブロック

## ブロック 6：確かめられない

```text
moduleRefs and moduleCalls collect the cross-package evidence for a module. moduleRefs finds declarations that are used from another package in the same module, and moduleCalls finds direct calls between packages, skipping candidate calls.
```

判定の理由：moduleCalls についての記述は正しいが、moduleRefs が「別のパッケージから」使われる宣言だけを集めるという主張は確認できない。コードは参照先が同じモジュール内かだけを調べ、同一パッケージを除外しておらず、references の辺がパッケージ間に限られるかは資料に示されていない。

## ブロック 1：正しい

```text
This file builds the prompts that the summarizer sends to the LLM for file, package, and Go module summaries. Each prompt states the task, lists the declarations and the lower-level summaries it may use, and says which evidence IDs are allowed.
```

判定の理由：filePrompt、packagePrompt、modulePrompt がそれぞれのプロンプトを組み立て、課題、材料となる宣言や下位の要約、使ってよい証拠 ID の規則を書いており、記述と合う。

## ブロック 2：正しい

```text
Every prompt starts with a shared header. It asks for JSON output with blocks, limits the sections and evidence IDs, requires the output language, and carries the project's style instructions when they exist.
```

判定の理由：三種のプロンプトはいずれも header から始まり、JSON の blocks、節、証拠 ID、出力言語の指示と、空でない場合のスタイル指示を含む。

## ブロック 3：正しい

```text
Repository text is wrapped in delimiters whose names include a hash of the content. The content cannot close its own delimiter, and the header tells the model to treat that text only as material to describe.
```

判定の理由：repoInput は内容の SHA-256 の先頭 12 桁をタグ名に入れ、headerFor は囲まれた文字列を記述の材料としてのみ扱うよう指示している。

## ブロック 4：正しい

```text
Module prompts are reduced in stages when the estimated input is above the budget. The stages are the full list of uses and calls, per-package-pair aggregates with examples, package summaries cut to their overview sections, and finally only the largest pairs. The reduction is logged when it happens.
```

判定の理由：modulePrompt は見積もりが上限を超える間、全件、組ごとの集計と例、概要の節のみ、件数の多い組のみの順に縮め、縮めたときは設定されたロガーに記録する。

## ブロック 5：正しい

```text
Input size is estimated from the byte length of the prompt, divided by three. The divisor is small on purpose, because identifier-heavy text tokenizes into more tokens than plain prose, so the estimate errs on the high side.
```

判定の理由：estimateTokens は (len(s)+2)/3 で、ID の文字列が多いため多めに見積もるというコメントとも一致する。

## ブロック 7：正しい

```text
pairsOf groups uses and calls by source and target package, sorts the pairs, and keeps at most three example IDs per pair. This gives a compact view of how packages depend on each other when the full list is too large.
```

判定の理由：pairsOf は参照と呼び出しを from と to のパッケージの組でまとめ、組を ID 順に並べ、例を pairExamples の 3 件までに絞る。

## ブロック 8：正しい

```text
The package prompt includes the package doc comment, its declarations, the summaries of its files, and the summaries of the packages it imports. Summaries that are missing are named in the prompt with an instruction not to guess their contents. Every ID that appears is added to the allowed list.
```

判定の理由：packagePrompt はドキュメントコメント、宣言、ファイル要約、import するリポジトリ内パッケージの要約を含み、欠けた要約は推測しないよう指示して列挙し、それらの ID を allowed に加えている。

## ブロック 9：正しい

```text
The file prompt reads each source file from the repository root and lists the declarations it contains. The source is wrapped as repository input, so the model sees the code only as material to describe.
```

判定の理由：filePrompt は readSource に RepoRoot とファイル ID を渡してソースを読み、ファイル内の宣言を列挙し、ソースを repoInput で囲んでいる。

