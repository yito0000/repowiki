# platform-i18n-i18n（2 回目）

ソース：[internal/platform/i18n/i18n.go](../../../../../internal/platform/i18n/i18n.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 8 ブロック

## ブロック 3：重い矛盾

```text
Of maps a configured language string to Ja or En. Values starting with ja, ja-, or ja_ in any letter case select Japanese, and everything else, including an empty value, selects English.
```

判定の理由：「ja で始まる値」が日本語になるという主張が誤り。コードは ja との完全一致か、ja- / ja_ で始まる場合だけ日本語にするため、language に japanese のような値を設定すると、説明に反して固定の文言がすべて英語になる。

```go
	if l == string(Ja) || strings.HasPrefix(l, string(Ja)+"-") || strings.HasPrefix(l, string(Ja)+"_") {
		return Ja
	}
	return En
```

## ブロック 1：正しい

```text
This file defines the Lang type and the helpers that choose fixed wiki text in Japanese or English. Japanese keeps the literal key, while English looks the key up in a translation table.
```

判定の理由：Lang 型と補助関数の定義、日本語ではキーをそのまま返し英語では対訳表を引くという説明は、T・Plural・F・lookup のコードと一致する。

## ブロック 2：正しい

```text
The package covers only the fixed text that repowiki writes itself, such as headings, table column names, badges, and HTML labels. LLM-written body text and CLI logs and errors are out of scope.
```

判定の理由：パッケージコメントにある対象(見出し、列名、根拠の印、HTML のラベルなど)と対象外(LLM の本文、CLI のログとエラー)の記述と一致する。

## ブロック 4：正しい

```text
T returns the Japanese key unchanged for Japanese and looks up the English translation otherwise. Plural does the same using a separate plural translation table, for nouns used as section headings or as counted column names.
```

判定の理由：T は Ja ならキーをそのまま返し、それ以外は en を引く。Plural は同じ形で enPlural を引き、用途の説明もコメントと一致する。

## ブロック 5：正しい

```text
F applies a format string with arguments. In Japanese it passes the format directly to Sprintf so go vet's printf checks still apply; in English it formats the translated string, and translations can use numbered argument indexes to reorder words.
```

判定の理由：F は日本語では書式と引数をそのまま Sprintf に渡し、英語では対訳の書式に当てはめる。go vet の検査と引数番号による語順変更もコメントのとおりである。

## ブロック 6：正しい

```text
Join and Sentences handle language-specific separators. Join uses a Japanese comma in Japanese and a comma with a space in English, while Sentences joins with no separator in Japanese and with a space in English.
```

判定の理由：Join は読点の対訳を区切りに使い、コメントによれば英語ではカンマと空白になる。Sentences は日本語では空文字列、英語では空白でつなぐので、説明と一致する。

## ブロック 7：正しい

```text
lookup panics when a Japanese key has no English translation. The comment says this is deliberate, so a page with mixed-language text is never written silently.
```

判定の理由：lookup は表にキーがなければ panic し、コメントも日本語の混ざったページを書かずに止めるためと述べている。

## ブロック 8：正しい

```text
The comments say the Japanese key must be a string literal so that a coverage test (coverage_test.go) can check for missing translations. The English tables themselves live in a separate en.go file, which this file does not contain.
```

判定の理由：T のコメントに、ja はリテラルで書き coverage_test.go が対訳の漏れを調べるとある。対訳が en.go にあることもパッケージコメントに書かれ、このファイルに表の定義はない。

