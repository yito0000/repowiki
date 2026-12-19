// Package i18n は、repowiki が自分で書く固定の文言（見出し、表の列名、決まった文、根拠の印、HTML のラベル、
// .repowiki/ の一覧の先頭のコメント）を、日本語か英語にする。
// LLM が書く本文と、CLI のログとエラーは扱わない。
//
// 文言は日本語の文字列そのものをキーにする。日本語では表を引かずにキーを返し、英語では en.go の対訳を返す。
package i18n

import (
	"fmt"
	"strings"
)

// Lang は固定の文言の言語。ゼロ値は英語として働く。
type Lang string

const (
	Ja Lang = "ja"
	En Lang = "en"
)

// Of は、設定ファイルの language の値から固定の文言の言語を決める。
// ja か、ja- か ja_ で始まる値（大文字と小文字は区別しない）なら日本語、空を含むそれ以外は英語にする。
func Of(language string) Lang {
	l := strings.ToLower(language)
	if l == string(Ja) || strings.HasPrefix(l, string(Ja)+"-") || strings.HasPrefix(l, string(Ja)+"_") {
		return Ja
	}
	return En
}

// T は文言 ja を返す。英語では対訳を返す。ja は文字列のリテラルで書く（coverage_test.go が対訳の漏れを調べる）。
func (l Lang) T(ja string) string {
	if l == Ja {
		return ja
	}
	return lookup(en, ja)
}

// Plural は、ものを並べる節の見出しや、数を書く列の名前にする名詞 ja を返す。英語では複数形の対訳を返す。
// 「ジョブ」は、列の名前なら T で Job、節の見出しなら Plural で Jobs になる。
func (l Lang) Plural(ja string) string {
	if l == Ja {
		return ja
	}
	return lookup(enPlural, ja)
}

// F は書式 ja に args を当てはめる。英語では対訳の書式に当てはめる。
// 対訳で語順が変わるところは、%[2]s のように引数の番号を書く。
func (l Lang) F(ja string, args ...any) string {
	if l == Ja {
		// 書式と引数をそのまま Sprintf に渡す。go vet の printf の検査が F の呼び出しにも働く
		return fmt.Sprintf(ja, args...)
	}
	return fmt.Sprintf(lookup(en, ja), args...)
}

// Join は語やリンクを、日本語では読点で、英語ではカンマと空白で並べる。
func (l Lang) Join(parts []string) string { return strings.Join(parts, l.T("、")) }

// Sentences は文をつなぐ。英語では文のあいだに空白を置く。
func (l Lang) Sentences(sentences ...string) string {
	if l == Ja {
		return strings.Join(sentences, "")
	}
	return strings.Join(sentences, " ")
}

// lookup は対訳を返す。対訳がないのは表の書き忘れなので、日本語の混ざったページを書かずに止める。
func lookup(table map[string]string, ja string) string {
	s, ok := table[ja]
	if !ok {
		panic(fmt.Sprintf("i18n: no English translation for %q", ja))
	}
	return s
}
