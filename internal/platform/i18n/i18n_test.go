package i18n

import "testing"

func TestOf(t *testing.T) {
	for language, want := range map[string]Lang{
		"ja": Ja, "JA": Ja, "ja-JP": Ja, "Ja-jp": Ja, "ja_JP": Ja, "ja_JP.UTF-8": Ja,
		"en": En, "en-US": En, "fr": En, "": En, "jav": En, "jav_ID": En, "japanese": En,
	} {
		if got := Of(language); got != want {
			t.Errorf("Of(%q) = %q, want %q", language, got, want)
		}
	}
}

func TestLang_Japanese(t *testing.T) {
	// 対訳の表にない文言でも、日本語ではそのまま返す
	if got := Ja.T("表にない文言"); got != "表にない文言" {
		t.Errorf("T = %q", got)
	}
	if got := Ja.Plural("表にない文言"); got != "表にない文言" {
		t.Errorf("Plural = %q", got)
	}
	if got := Ja.F("%s のほか %d 件", "a", 2); got != "a のほか 2 件" {
		t.Errorf("F = %q", got)
	}
	if got := Ja.Join([]string{"a", "b"}); got != "a、b" {
		t.Errorf("Join = %q", got)
	}
	if got := Ja.Sentences("一つめ。", "二つめ。"); got != "一つめ。二つめ。" {
		t.Errorf("Sentences = %q", got)
	}
}

func TestLang_English(t *testing.T) {
	for _, l := range []Lang{En, ""} { // ゼロ値も英語になる
		if got := l.Join([]string{"a", "b"}); got != "a, b" {
			t.Errorf("%q: Join = %q", l, got)
		}
		if got := l.Sentences("One.", "Two."); got != "One. Two." {
			t.Errorf("%q: Sentences = %q", l, got)
		}
	}
}

func TestLang_MissingTranslation(t *testing.T) {
	for name, call := range map[string]func(){
		"T":      func() { En.T("表にない文言") },
		"Plural": func() { En.Plural("表にない文言") },
		"F":      func() { En.F("表にない文言 %s", "a") },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s returned a text without a translation", name)
				}
			}()
			call()
		}()
	}
}
