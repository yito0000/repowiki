# platform-i18n-i18n（2 回目）

ソース：[internal/platform/i18n/i18n.go](../../../../../internal/platform/i18n/i18n.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
The i18n package renders the fixed wording that repowiki writes itself, such as headings, table column names, fixed sentences, evidence marks, HTML labels and the leading comment of the .repowiki/ listing, in either Japanese or English. It does not cover the body text written by the LLM or the CLI logs and errors.
```

判定の理由：パッケージコメントの記述と一致し、コードとも矛盾しない。

## ブロック 2：正しい

```text
Messages are keyed by the Japanese string itself. Japanese returns the key unchanged without consulting any table, while English looks up a translation table defined in a separate file (en.go).
```

判定の理由：T、Plural、F は Ja のときキーをそのまま使い、それ以外では lookup で対訳を引く。対訳が en.go にあることもパッケージコメントに書かれている。

## ブロック 3：正しい

```text
Of maps the language value from the config file to a Lang. A value equal to ja, or starting with ja- or ja_ (case-insensitive), becomes Japanese. Anything else, including an empty string, becomes English. The zero value of Lang also behaves as English.
```

判定の理由：Of の条件(小文字化して ja、ja-、ja_ を判定)と一致する。ゼロ値は Ja と等しくないため英語として働く。

## ブロック 4：正しい

```text
T returns a fixed phrase, and Plural returns the plural English form for nouns used as section headings that list things. The same Japanese noun can therefore be singular as a column name via T and plural as a heading via Plural.
```

判定の理由：T は en、Plural は enPlural を引き、コメントの「ジョブ」の例(Job と Jobs)とも一致する。

## ブロック 5：正しい

```text
F applies a format string and arguments, using the translated format in English. Where word order differs in translation, the translation can use indexed arguments such as %[2]s. In Japanese it passes the format straight to Sprintf so go vet's printf check also covers F calls.
```

判定の理由：F の実装とコメント(引数の番号の指定、go vet の printf の検査)に一致する。

## ブロック 6：正しい

```text
Join and Sentences adapt punctuation to the language. Join separates items with the translated form of the Japanese comma, which is a comma plus space in English. Sentences concatenates with no separator in Japanese and with a single space in English.
```

判定の理由：Join は l.T("、") を区切りに使い、英語ではカンマと空白になるとコメントにある。Sentences は日本語で空文字、英語で空白 1 つでつなぐ。

## ブロック 7：正しい

```text
lookup panics when a key has no English translation. A missing entry is treated as a programming error, so the tool stops instead of writing a page with mixed Japanese. A test file, coverage_test.go, checks for missing translations.
```

判定の理由：lookup は対訳がないと panic し、その理由もコメントと一致する。coverage_test.go が対訳の漏れを調べることは T のコメントに書かれている。

