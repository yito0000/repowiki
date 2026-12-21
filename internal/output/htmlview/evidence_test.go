package htmlview

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
)

// TestBuild_EvidenceToggle は、印と根拠の表示を切り替える部品が、印のあるページにだけそろうことを確かめる。
// 切り替えそのもの（クリック、localStorage、戻る操作）はブラウザで確かめる。
func TestBuild_EvidenceToggle(t *testing.T) {
	repo, wiki := fixtureWiki(t)
	page := "modules/example.com/mod/pkg/core/index.md"
	addToPage(t, wiki, page, block.Block{Kind: block.Paragraph, Basis: block.Judgment, Text: "core does the work. 根拠：[`Run`](core.go#L1)"})
	res := buildFrom(t, repo, wiki)
	button := `<button type="button" class="evidence-toggle" id="evidence-toggle" aria-pressed="false">印と根拠を表示</button>`
	script := "<script>" + evidenceScript + "</script>"

	t.Run("印のあるページでは、上の帯にボタンがあり、本文より前にそれを働かせるスクリプトがある", func(t *testing.T) {
		s := string(res.Files[HTMLPath(page)])
		header := regexp.MustCompile(`(?s)<header class="top">.*?</header>`).FindString(s)
		if !strings.Contains(header, button) {
			t.Errorf("the header lacks the toggle:\n%s", header)
		}
		end, sc, main := strings.Index(s, "</header>"), strings.Index(s, script), strings.Index(s, "<main>")
		if sc < 0 || sc < end || sc > main {
			t.Errorf("the script must sit between the header and <main> (header end %d, script %d, main %d)", end, sc, main)
		}
	})
	t.Run("印のないページには、ボタンもスクリプトも置かない", func(t *testing.T) {
		for _, p := range []string{"index.html", "design/architecture.html"} {
			s := string(res.Files[p])
			if s == "" {
				t.Fatalf("%s was not built", p)
			}
			if strings.Contains(s, "evidence-toggle") || strings.Contains(s, EvidenceStorageKey) {
				t.Errorf("%s has the toggle though it has no judgment or doc marks", p)
			}
		}
	})
	t.Run("スクリプトは保存のキーを使い、ほかのタブと戻る操作にも選択を当て直す", func(t *testing.T) {
		for _, want := range []string{`"` + EvidenceStorageKey + `"`, `localStorage.setItem(`, `addEventListener("storage"`, `addEventListener("pageshow"`} {
			if !strings.Contains(evidenceScript, want) {
				t.Errorf("evidenceScript lacks %q", want)
			}
		}
	})
	t.Run("隠した表示では判断と記載の印、線、根拠の列だけが消え、一覧にない記述は残る", func(t *testing.T) {
		css, err := assets.ReadFile("assets/viewer.css")
		if err != nil {
			t.Fatal(err)
		}
		text := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(string(css), "")
		rules := map[string]string{} // 隠した表示の規則の、セレクタ（接頭辞を除く）から宣言へ
		noJS := false
		for _, rule := range regexp.MustCompile(`([^{}]+)\{([^{}]*)\}`).FindAllStringSubmatch(text, -1) {
			for _, sel := range strings.Split(rule[1], ",") {
				sel = strings.TrimSpace(sel)
				if rest, ok := strings.CutPrefix(sel, `html[data-evidence="hidden"] `); ok {
					rules[rest] = strings.TrimSpace(rule[2])
				}
				if sel == `html:not([data-evidence]) .evidence-toggle` && strings.Contains(rule[2], "display: none") {
					noJS = true
				}
			}
		}
		var hidden []string
		for sel, decl := range rules {
			if strings.Contains(decl, "display: none") {
				hidden = append(hidden, sel)
			}
		}
		slices.Sort(hidden)
		want := []string{".basis-doc .basis-links", ".basis-judgment .basis-links", ".mark-doc", ".mark-judgment"}
		if !slices.Equal(hidden, want) {
			t.Errorf("hidden selectors = %v, want %v", hidden, want)
		}
		for _, sel := range []string{"p.basis-judgment", "li.basis-judgment", "p.basis-doc", "li.basis-doc"} {
			if !strings.Contains(rules[sel], "border-left: none") {
				t.Errorf("the border of %s is not removed (rules: %v)", sel, slices.Sorted(maps.Keys(rules)))
			}
		}
		if !noJS {
			t.Error("viewer.css must hide the toggle when JavaScript does not run")
		}
	})
}
