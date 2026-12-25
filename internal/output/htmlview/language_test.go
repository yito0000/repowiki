package htmlview

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/output/render"
	"github.com/yito0000/repowiki/internal/platform/i18n"
)

var japanese = regexp.MustCompile(`[\p{Hiragana}\p{Katakana}\p{Han}\x{3000}-\x{303F}\x{FF00}-\x{FFEF}]`)

// addToPage はページの末尾に、根拠の一覧に記録したブロックを足す。
func addToPage(t *testing.T, wiki, page string, b block.Block) {
	t.Helper()
	full := filepath.Join(wiki, filepath.FromSlash(page))
	md, err := os.ReadFile(full)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(string(md)+"\n"+b.Markdown()+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	editEvidence(t, wiki, `"blocks": [`, `"blocks": [
    {"page": "`+page+`", "hash": "`+b.Hash()+`", "basis": "`+string(b.Basis)+`"},`)
}

func editEvidence(t *testing.T, wiki, old, text string) {
	t.Helper()
	p := filepath.Join(wiki, render.EvidenceFileName)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), old) {
		t.Fatalf("%s has no %q", render.EvidenceFileName, old)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(data), old, text, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBuild_English(t *testing.T) {
	repo, wiki := fixtureWikiIn(t, "en")
	page := "modules/example.com/mod/pkg/core/index.md"
	addToPage(t, wiki, page, block.Block{Kind: block.Paragraph, Basis: block.Judgment, Text: "core does the work. Evidence: [`Run`](core.go#L1), [`Stop`](core.go#L9)"})
	addToPage(t, wiki, page, block.Block{Kind: block.Item, Basis: block.Doc, Text: "core is small. Evidence: none is needed. Documented in: [`README.md`](README.md)"})
	full := filepath.Join(wiki, filepath.FromSlash(page))
	md, _ := os.ReadFile(full)
	os.WriteFile(full, append(md, "\nA hand-written paragraph.\n"...), 0o644)

	res := buildFrom(t, repo, wiki)
	if res.Lang != i18n.En {
		t.Errorf("Lang = %q", res.Lang)
	}
	for p, b := range res.Files {
		if m := japanese.FindString(string(b)); m != "" {
			t.Errorf("%s contains Japanese %q", p, m)
		}
		if !strings.Contains(string(b), `<html lang="en">`) {
			t.Errorf("%s does not declare English", p)
		}
	}
	core := string(res.Files[HTMLPath(page)])
	for _, want := range []string{
		`<span class="mark mark-judgment">LLM judgment</span>core does the work. <span class="basis-links">Evidence: <a `,
		`<span class="mark mark-doc">From the documents</span>core is small. Evidence: none is needed. <span class="basis-links">Documented in: <a `,
		`<span class="mark mark-unlisted">Not in the evidence list</span>A hand-written paragraph.`,
		`<nav class="toc" aria-label="Contents of this page">`,
		`<button type="button" class="evidence-toggle" id="evidence-toggle" aria-pressed="false">Show labels and evidence</button>`,
	} {
		if !strings.Contains(core, want) {
			t.Errorf("the package page lacks %q:\n%s", want, core)
		}
	}
	if !strings.Contains(string(res.Files["index.html"]), `<h2 id="all-pages">All pages</h2>`) {
		t.Error("index.html lacks the list of pages")
	}
}

// TestBuild_WithoutLanguage は、言語を記録していなかった版が書いた wiki を、日本語のものとして扱うことを確かめる。
func TestBuild_WithoutLanguage(t *testing.T) {
	repo, wiki := fixtureWiki(t)
	want := buildFrom(t, repo, wiki)
	editEvidence(t, wiki, "  \"language\": \"ja\",\n", "")
	got := buildFrom(t, repo, wiki)
	if got.Lang != i18n.Ja {
		t.Errorf("Lang = %q", got.Lang)
	}
	for p, b := range want.Files {
		if string(got.Files[p]) != string(b) {
			t.Errorf("%s differs when the language is not recorded", p)
		}
	}
}

// TestWrite_MarkerLanguage は、目印の先頭のコメントが wiki の言語になり、ほかの言語で書かれた目印も読めることを確かめる。
func TestWrite_MarkerLanguage(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "site")
	marker := func() string {
		data, err := os.ReadFile(filepath.Join(dest, MarkerName))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if err := Write(dest, map[string][]byte{"index.html": []byte("a"), "old.html": []byte("b")}, i18n.Ja); err != nil {
		t.Fatal(err)
	}
	// 言語を変えられなかった版が書いていたものと同じ
	if !strings.HasPrefix(marker(), "# repowiki html が書き出したファイル。次の html の実行で、ここにあって作らなかったファイルを消す。\nassets/") {
		t.Errorf("marker = %q", marker())
	}
	if err := Write(dest, map[string][]byte{"index.html": []byte("a")}, i18n.En); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "old.html")); !os.IsNotExist(err) {
		t.Errorf("old.html must be removed: %v", err)
	}
	if japanese.MatchString(marker()) || !strings.Contains(marker(), "\nindex.html\n") {
		t.Errorf("marker = %q", marker())
	}
	if err := Write(dest, map[string][]byte{"new.html": []byte("c")}, i18n.Ja); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "index.html")); !os.IsNotExist(err) {
		t.Errorf("index.html must be removed: %v", err)
	}
}

// TestViewerLabels は、viewer.js のラベルの表が二つの言語で同じキーを持ち、日本語の文字列が日本語の表の外にないことを確かめる。
func TestViewerLabels(t *testing.T) {
	data, err := assets.ReadFile("assets/viewer.js")
	if err != nil {
		t.Fatal(err)
	}
	js := regexp.MustCompile(`(?m)//.*$`).ReplaceAllString(string(data), "")
	table := func(lang string) (body string, labels map[string]string) {
		m := regexp.MustCompile(`(?s)\n    ` + lang + `: \{(.*?)\n    \}`).FindStringSubmatch(js)
		if m == nil {
			t.Fatalf("viewer.js has no labels for %s", lang)
		}
		labels = map[string]string{}
		for _, kv := range regexp.MustCompile(`(\w+): "([^"]*)"`).FindAllStringSubmatch(m[1], -1) {
			labels[kv[1]] = kv[2]
		}
		return m[0], labels
	}
	jaTable, ja := table("ja")
	_, en := table("en")
	if a, b := slices.Sorted(maps.Keys(ja)), slices.Sorted(maps.Keys(en)); len(a) == 0 || !slices.Equal(a, b) {
		t.Errorf("the keys differ: ja %v, en %v", a, b)
	}
	if s := japanese.FindString(strings.Replace(js, jaTable, "", 1)); s != "" {
		t.Errorf("viewer.js has Japanese outside the Japanese labels: %q", s)
	}
	used := map[string]bool{}
	for _, m := range regexp.MustCompile(`\blabels\.(\w+)`).FindAllStringSubmatch(js, -1) {
		used[m[1]] = true
		if _, ok := ja[m[1]]; !ok {
			t.Errorf("labels.%s is not in the tables", m[1])
		}
	}
	for k := range ja {
		if !used[k] {
			t.Errorf("the label %s is not used", k)
		}
	}
}
