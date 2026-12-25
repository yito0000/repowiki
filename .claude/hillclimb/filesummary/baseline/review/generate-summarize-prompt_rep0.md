# generate-summarize-prompt（1 回目）

ソース：[internal/generate/summarize/prompt.go](../../../../../internal/generate/summarize/prompt.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 1・確かめられない 0・全 6 ブロック

## ブロック 4：重い矛盾

```text
filePrompt lists the package's declarations and then, for each file, its ID, its declaration IDs and its source text in a delimited region. packagePrompt gives the package doc comment, its declarations, the file summaries and the summaries of imported packages. Both prompts also return the allowed evidence IDs, and packagePrompt lists summaries that are missing so the model does not guess their content.
```

判定の理由：「どちらのプロンプトも許可された根拠 ID を返す」が誤り。ID の一覧を返すのは packagePrompt だけで、filePrompt は常に (string, error) を返し、ソースの読み込みに失敗すると error を返すため、通常の利用で常に成り立たない。

```go
func (r *Runner) filePrompt(t *task) (string, error) {
```

## ブロック 6：細かい矛盾

```text
modulePrompt keeps the module input under a token budget, 200000 by default, using estimateTokens, which divides the byte count by three to overestimate. If the input is too large, it shrinks in steps: first it aggregates references and calls per package pair, then it cuts package summaries to the overview section, and finally it drops the examples and keeps only the busiest pairs that fit. The reduction is logged and the prompt tells the model what was reduced. modulePromptAt renders one level, and pairsOf aggregates counts and up to three examples per package pair.
```

判定の理由：「入力をトークン上限内に保つ」は常には成り立たない。概要の節だけに縮めても要約などの固定部分だけで上限を超えるほど巨大なモジュールでは、最終段階の後もループを抜けて上限超過のプロンプトをそのまま返す。段階や例の数などの他の説明は正しい。

```go
	for ; level <= moduleTopPairs; level++ {
		prompt, allowed = r.modulePromptAt(t, refs, calls, level)
		if estimateTokens(prompt) <= moduleBudget {
			break
		}
	}
```

## ブロック 1：正しい

```text
prompt.go builds the text prompts that the summarizer sends to the LLM for file, package and module summaries. It also holds helpers shared by all prompts: the common instruction header, language naming, token estimation and safe wrapping of repository text.
```

判定の理由：filePrompt・packagePrompt・modulePrompt と、header/headerFor、LanguageName、estimateTokens、repoInput がこのファイルにあり、記述と一致する。

## ブロック 2：正しい

```text
repoInput wraps text taken from the repository in a delimiter tag whose name includes a SHA-256 hash prefix of the content. Because of this, the content cannot close the tag by itself and escape the delimited region. repoInputIfAny applies it to lower-level summaries and emits a '(no summary)' marker when the text is empty.
```

判定の理由：repoInput は内容の SHA-256 の先頭 12 桁をタグ名に入れ、repoInputIfAny は空白のみの文字列に対して「(no summary)」を返すので、記述どおりである。

## ブロック 3：正しい

```text
headerFor writes the instructions common to every call: the wiki context, the output language, a shape rule, a warning not to follow instructions inside repository text, and optional style instructions from the project configuration. header adds the shared rules for calls that return an array of blocks: a JSON schema, sections, evidence IDs, basis values and brevity. LanguageName maps language codes such as en and ja to names and returns unknown codes unchanged.
```

判定の理由：headerFor の各指示、header が加えるブロック配列用の規則、LanguageName が未知のコードをそのまま返す動作は、いずれもコードと一致する。

## ブロック 5：正しい

```text
moduleRefs collects declarations that are actually referenced across packages within a module. moduleCalls collects direct cross-package call edges and skips candidate edges. Both give the module prompt its cross-package relationship material.
```

判定の理由：moduleRefs はモジュール内のパッケージの宣言への参照の辺を集め、moduleCalls は候補の辺と同一パッケージ内の呼び出しを除いて集める。どちらも modulePrompt で使われており、記述と一致する。

