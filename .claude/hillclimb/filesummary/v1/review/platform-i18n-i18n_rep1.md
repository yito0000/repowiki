# platform-i18n-i18n（2 回目）

ソース：[internal/platform/i18n/i18n.go](../../../../../internal/platform/i18n/i18n.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
Package i18n renders, in Japanese or English, the fixed wording that repowiki writes itself: headings, table column names, set sentences, evidence marks, HTML labels, and the leading comment of the listings under .repowiki/. It does not handle LLM-written body text or CLI logs and errors.
```

判定の理由：パッケージコメントの記述と一致し、T などの実装とも矛盾しない。

## ブロック 2：正しい

```text
The Japanese string itself is the translation key. In Japanese the key is returned without a table lookup, and in English the corresponding translation is returned.
```

判定の理由：T、Plural、F は Ja のとき表を引かずにキーを使い、英語では lookup で対訳を引く。

## ブロック 3：正しい

```text
Of chooses the language from the configured language value. A value of ja, or one starting with ja- or ja_, ignoring case, selects Japanese. Anything else, including an empty value, selects English.
```

判定の理由：Of は小文字化した値が ja か、ja- または ja_ で始まるときに Ja を返し、空を含むそれ以外は En を返す。

## ブロック 4：正しい

```text
Lang is a string type with the constants Ja and En. Its methods treat only Ja specially, so the zero value behaves as English.
```

判定の理由：Lang は string 型で定数は Ja と En であり、メソッドは l == Ja だけを特別に扱うため、ゼロ値は英語として働く。

## ブロック 5：正しい

```text
T returns a fixed phrase. Callers are expected to pass it as a string literal, because coverage_test.go checks for missing translations.
```

判定の理由：T のコメントに、リテラルで書くことと coverage_test.go が対訳の漏れを調べることが書かれている。

## ブロック 6：正しい

```text
Plural is used for nouns in headings of sections that list things and in names of columns that hold counts, and returns the plural form in English. For example, the word for job becomes Job through T as a column name, but Jobs through Plural as a section heading.
```

判定の理由：Plural のコメントにある用途と「ジョブ」の Job と Jobs の例に一致し、英語では enPlural を引く。

## ブロック 7：正しい

```text
F applies arguments to a format string, using the translated format in English. Translations that need a different word order use indexed verbs such as %[2]s. The Japanese branch passes the format and arguments straight to Sprintf so that go vet's printf check also covers calls to F.
```

判定の理由：F は英語で対訳の書式を使い、日本語では書式と引数をそのまま Sprintf に渡す。引数の番号と go vet の説明もコメントと一致する。

## ブロック 8：正しい

```text
Join lists words or links with a Japanese comma in Japanese, and with the English translation of that mark, described as a comma and a space, in English. Sentences concatenates sentences directly in Japanese and puts a space between them in English.
```

判定の理由：Join は l.T("、") を区切りに使い、Sentences は日本語では空文字、英語では空白でつなぐ。カンマと空白という説明もコメントと一致する。

## ブロック 9：正しい

```text
lookup returns the translation from a table and panics when none exists. A missing entry means the table was not updated, so execution stops instead of writing a page with Japanese mixed into it.
```

判定の理由：lookup は表に対訳がなければ panic し、その理由もコメントの記述と一致する。

