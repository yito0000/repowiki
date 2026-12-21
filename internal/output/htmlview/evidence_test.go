package htmlview

import (
	"regexp"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
)

// TestBuild_EvidenceToggle は、印と根拠の表示を切り替えるための部品が、すべてのページにそろうことを確かめる。
// 切り替えそのもの（クリックと localStorage）はブラウザで確かめる。
func TestBuild_EvidenceToggle(t *testing.T) {
	repo, wiki := fixtureWiki(t)
	page := "modules/example.com/mod/pkg/core/index.md"
	addToPage(t, wiki, page, block.Block{Kind: block.Paragraph, Basis: block.Judgment, Text: "core does the work. 根拠：[`Run`](core.go#L1)"})
	res := buildFrom(t, repo, wiki)

	t.Run("本文より前に、保存した選択を読むスクリプトがある", func(t *testing.T) {
		for p, b := range res.Files {
			s := string(b)
			head, _, ok := strings.Cut(s, "</head>")
			if !ok {
				t.Errorf("%s has no head", p)
				continue
			}
			if !strings.Contains(head, evidenceScript) {
				t.Errorf("%s: the head lacks the script that restores the choice:\n%s", p, head)
			}
		}
	})
	t.Run("選択がなければ隠し、保存した shown だけで見せる", func(t *testing.T) {
		for _, want := range []string{
			`var v="hidden"`,
			`localStorage.getItem("` + EvidenceStorageKey + `")==="shown"`,
			`setAttribute("data-evidence",v)`,
		} {
			if !strings.Contains(evidenceScript, want) {
				t.Errorf("evidenceScript lacks %q: %s", want, evidenceScript)
			}
		}
		// localStorage が例外を投げても属性は付く（try の外で付ける）
		if i, j := strings.Index(evidenceScript, "catch(e){}"), strings.Index(evidenceScript, "setAttribute"); i < 0 || j < i {
			t.Errorf("the attribute must be set after the try block: %s", evidenceScript)
		}
	})
	t.Run("上の帯に、押していない状態のボタンがある", func(t *testing.T) {
		for p, b := range res.Files {
			header := regexp.MustCompile(`(?s)<header class="top">.*?</header>`).FindString(string(b))
			if !strings.Contains(header, `<button type="button" class="evidence-toggle" aria-pressed="false">印と根拠を表示</button>`) {
				t.Errorf("%s: the header lacks the toggle:\n%s", p, header)
			}
		}
	})
	t.Run("viewer.js は head のスクリプトと同じキーに保存する", func(t *testing.T) {
		js, err := assets.ReadFile("assets/viewer.js")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(js), `var EVIDENCE_KEY = "`+EvidenceStorageKey+`";`) {
			t.Errorf("viewer.js does not use the key %q", EvidenceStorageKey)
		}
		for _, want := range []string{"localStorage.setItem(EVIDENCE_KEY", "setupEvidenceToggle();"} {
			if !strings.Contains(string(js), want) {
				t.Errorf("viewer.js lacks %q", want)
			}
		}
	})
	t.Run("隠した表示では判断と記載の印と根拠の列が消え、一覧にない記述の印は残る", func(t *testing.T) {
		css, err := assets.ReadFile("assets/viewer.css")
		if err != nil {
			t.Fatal(err)
		}
		hidden := map[string]bool{}
		for _, rule := range regexp.MustCompile(`(?s)([^{}]+)\{([^{}]*)\}`).FindAllStringSubmatch(string(css), -1) {
			if !strings.Contains(rule[2], "display: none") {
				continue
			}
			for _, sel := range strings.Split(rule[1], ",") {
				sel = strings.TrimSpace(regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(sel, ""))
				if rest, ok := strings.CutPrefix(sel, `html[data-evidence="hidden"] `); ok {
					hidden[rest] = true
				}
			}
		}
		for _, want := range []string{".mark-judgment", ".mark-doc", ".basis-links"} {
			if !hidden[want] {
				t.Errorf("viewer.css does not hide %s when the evidence is hidden (hidden: %v)", want, hidden)
			}
		}
		for sel := range hidden {
			if strings.Contains(sel, "unlisted") {
				t.Errorf("viewer.css hides %s, but unlisted blocks must stay marked", sel)
			}
		}
	})
}
