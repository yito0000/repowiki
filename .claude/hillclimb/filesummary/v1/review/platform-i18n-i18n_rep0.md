# platform-i18n-i18n（1 回目）

ソース：[internal/platform/i18n/i18n.go](../../../../../internal/platform/i18n/i18n.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
This package renders the fixed wording that repowiki writes itself, in Japanese or English. That covers headings, table column names, set sentences, evidence marks, HTML labels, and the leading comments of the list files under .repowiki/. It does not handle LLM-written body text or CLI logs and errors.
```

判定の理由：パッケージコメントの記述(対象となる固定の文言と、LLM の本文・CLI のログとエラーを扱わないこと)と一致する。

## ブロック 2：正しい

```text
The Japanese string itself is the lookup key. Japanese output returns the key without consulting a table, and English output returns the matching translation.
```

判定の理由：T と Plural は日本語ならキーをそのまま返し、英語なら lookup で対訳を返すので、記述どおりである。

## ブロック 3：正しい

```text
Lang is a string type for the language of fixed wording, with constants for Japanese and English. Its zero value behaves as English, because the methods only treat the Japanese value specially.
```

判定の理由：Lang は string 型で定数 Ja と En を持ち、各メソッドは l == Ja だけを特別扱いするため、ゼロ値は英語として働く。

## ブロック 4：正しい

```text
Of picks the language from the configuration's language value. The value ja, or one starting with ja- or ja_, compared case-insensitively, gives Japanese; anything else, including an empty string, gives English.
```

判定の理由：Of は小文字化した値が ja か、ja- または ja_ で始まるときに Ja を返し、空文字列を含むそれ以外は En を返す。

## ブロック 5：正しい

```text
T returns a fixed phrase, translated when the language is English. Callers are expected to pass a string literal, so that a test in coverage_test.go can check for missing translations.
```

判定の理由：T の実装とコメント(リテラルで書くこと、coverage_test.go が対訳の漏れを調べること)と一致する。

## ブロック 6：正しい

```text
Plural is for nouns used as headings of sections that list things, or as names of count columns. In English it uses a separate plural table, so the same Japanese noun can be singular through T and plural through Plural.
```

判定の理由：Plural は英語で enPlural という別の表を引き、コメントの「ジョブ」の例のとおり T では単数形、Plural では複数形になる。

## ブロック 7：正しい

```text
F formats a phrase with arguments, using the translated format in English. Translations that change word order use indexed verbs such as %[2]s. The Japanese branch passes the format and arguments straight to Sprintf so that go vet's printf check also applies to calls of F.
```

判定の理由：F は英語で対訳の書式を使い、日本語では書式と引数をそのまま Sprintf に渡す。%[2]s と go vet の説明もコメントと一致する。

## ブロック 8：正しい

```text
Join lists words or links with the Japanese comma or, in English, a comma and a space. Sentences concatenates sentences directly in Japanese and puts a space between them in English.
```

判定の理由：Join は読点または英語のカンマと空白で並べ、Sentences は日本語では直接つなぎ、英語では空白を挟むので、コードとコメントに一致する。

## ブロック 9：正しい

```text
lookup returns a translation from the given table and panics if it is missing. A missing entry means the table was not filled in, so it stops rather than write a page with Japanese mixed in.
```

判定の理由：lookup は渡された表に対訳がなければ panic し、その理由もコメントの記述と一致する。

