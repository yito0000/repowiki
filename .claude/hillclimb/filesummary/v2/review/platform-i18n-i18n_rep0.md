# platform-i18n-i18n（1 回目）

ソース：[internal/platform/i18n/i18n.go](../../../../../internal/platform/i18n/i18n.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
This file defines the Lang type and the helpers that choose fixed UI wording in Japanese or English. Japanese keys are returned as-is, while English uses a translation table. It covers headings, table column names, fixed sentences, evidence marks, HTML labels, and the comment at the top of .repowiki/ listings. LLM-written text and CLI logs and errors are out of scope.
```

判定の理由：Lang型と補助関数、日本語はキーをそのまま返し英語は対訳表を引くこと、対象範囲と対象外のいずれも、パッケージコメントとコードに一致する。

## ブロック 2：正しい

```text
Wording is keyed by the Japanese string itself. Callers write Japanese literals, so the English table must contain every key used, and a missing key stops the program with a panic rather than producing mixed-language output.
```

判定の理由：日本語の文字列をキーにし、対訳がなければlookupがpanicするという説明はコードとコメントに一致する。

## ブロック 3：正しい

```text
Of maps a configured language string to Lang. Values equal to ja, or starting with ja- or ja_, are compared case-insensitively and become Japanese; anything else, including an empty string, becomes English.
```

判定の理由：Ofは小文字化してからjaとの一致、ja-とja_の接頭辞を調べてJaを返し、空文字列を含むそれ以外はEnを返すので、記述どおりである。

## ブロック 4：正しい

```text
T returns the Japanese string unchanged for Japanese and looks up the English translation otherwise. Plural works the same way but uses a separate plural table, so noun headings and counted column names can differ in English.
```

判定の理由：TとPluralは日本語ではそのまま返し、英語ではそれぞれenとenPluralの別の表を引くので、記述どおりである。

## ブロック 5：正しい

```text
F formats a Japanese format string with the given arguments via fmt.Sprintf, and for English it formats the translated format string. Translations may reorder arguments using indexed verbs, and the Japanese path keeps the format literal so go vet's printf checks still apply.
```

判定の理由：Fは日本語では書式をそのまま、英語では対訳の書式をfmt.Sprintfに渡す。引数番号による語順の変更とgo vetの検査もコメントに書かれている。

## ブロック 6：正しい

```text
Join and Sentences handle punctuation between items. Join separates parts with a Japanese comma or with the English comma-space form, and Sentences joins sentences with no separator in Japanese or with a space in English.
```

判定の理由：Joinは日本語では読点、英語ではカンマと空白で区切り、Sentencesは日本語では区切りなし、英語では空白でつなぐので、コードとコメントに一致する。

