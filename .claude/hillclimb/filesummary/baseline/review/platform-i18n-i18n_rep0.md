# platform-i18n-i18n（1 回目）

ソース：[internal/platform/i18n/i18n.go](../../../../../internal/platform/i18n/i18n.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 8 ブロック

## ブロック 1：正しい

```text
The i18n package turns the fixed text that repowiki writes itself into Japanese or English. This covers headings, table column names, fixed sentences, evidence marks, HTML labels and the leading comment of the .repowiki/ listing. It does not handle the body text written by the LLM, or CLI logs and errors.
```

判定の理由：パッケージコメントの対象範囲(見出し、列名、決まった文、根拠の印、HTMLのラベル、一覧の先頭のコメント)と対象外(LLMの本文、CLIのログとエラー)の記述に一致する。

## ブロック 2：正しい

```text
Each message is keyed by its Japanese string itself. Japanese returns the key unchanged without a table lookup, and English returns the translation from a separate table (en.go).
```

判定の理由：T、Plural、F は Ja なら表を引かずにキーをそのまま使い、それ以外は lookup で対訳を引く。対訳が en.go にあることもパッケージコメントに書かれている。

## ブロック 3：正しい

```text
Lang is a string type with constants Ja and En. The zero value behaves as English, because every method checks only for Ja.
```

判定の理由：Lang は string 型で定数 Ja と En を持つ。各メソッドは直接、または Join のように T を通して Ja かどうかだけを調べるので、ゼロ値は英語として働く。

## ブロック 4：正しい

```text
Of picks the language from the config file's language value. It returns Japanese for ja, or for values starting with ja- or ja_, compared case-insensitively. Anything else, including an empty string, gives English.
```

判定の理由：Of は小文字にしてから ja との一致か ja-、ja_ の接頭辞を調べて Ja を返し、空文字列を含むそれ以外は En を返す。

## ブロック 5：正しい

```text
T returns a fixed message, and Plural returns a noun in its English plural form. The same Japanese noun can therefore be singular as a column name via T and plural as a section heading via Plural.
```

判定の理由：T は en、Plural は enPlural の表を引く。列名は T で Job、節の見出しは Plural で Jobs になるというコメントとも一致する。

## ブロック 6：正しい

```text
F applies format arguments to the message, using the translated format in English. Translations can reorder arguments with indexed verbs such as %[2]s. Japanese passes the format straight to Sprintf so that go vet's printf check also covers F calls.
```

判定の理由：F は英語では対訳の書式、日本語では元の書式をそのまま Sprintf に渡す。%[2]s による語順の変更と go vet の検査についてもコメントのとおりである。

## ブロック 7：正しい

```text
Join and Sentences handle language-specific separators. Join separates items with the translation of the Japanese comma, so English gets a comma and space. Sentences concatenates with no separator in Japanese and with a single space in English.
```

判定の理由：Join は l.T("、") を区切りに使い、英語ではカンマと空白になるとコメントにある。Sentences は日本語では空文字列、英語では空白1つでつなぐ。

## ブロック 8：正しい

```text
lookup panics when a key has no English translation. A missing entry is treated as a forgotten table entry, so the program stops instead of writing a page that mixes in Japanese. A coverage test is noted as checking for missing translations.
```

判定の理由：lookup は対訳がないと panic し、その理由もコメントと一致する。coverage_test.go が対訳の漏れを調べることは T のコメントに書かれている。

