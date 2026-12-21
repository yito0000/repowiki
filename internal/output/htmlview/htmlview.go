// Package htmlview は生成済みの wiki（Markdown のページ、.evidence.json、.diagrams.json）から、
// 図を操作できる閲覧用の静的な HTML を組み立てる。リポジトリの解析も LLM の呼び出しもしない。
package htmlview

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/generate/mermaid"
	"github.com/yito0000/repowiki/internal/output/render"
	"github.com/yito0000/repowiki/internal/platform/i18n"
)

// Options は HTML の組み立ての入力。パスはすべて絶対パス。
type Options struct {
	// RepoRoot はリポジトリのルート。ソースへのリンクの判定にだけ使う。
	RepoRoot string
	// WikiDir は wiki の出力先、DestDir は HTML の出力先。
	WikiDir, DestDir string
	// SourceURL は空でなければ、ソースへのリンクをこの URL の下へのリンクにする。
	SourceURL string
}

// Result は組み立てた HTML と、標準エラーに報告するもの。
type Result struct {
	// Files は HTML の出力先からのパスと内容の対応（assets/ と .repowiki-html は含まない）。
	Files map[string][]byte
	// Unlisted はページごとの、.evidence.json に記録のないブロックの数。
	Unlisted map[string]int
	// Static はページごとの、補助データがないか一致しないため拡大縮小だけにした図の数。
	Static map[string]int
	// NoDiagrams は wiki の出力先に .diagrams.json がないことを示す。
	NoDiagrams bool
	// Lang は wiki の固定の文言の言語。HTML のラベルもこの言語で書く。
	Lang i18n.Lang
}

// ErrNoEvidence は wiki の出力先に .evidence.json がないことを示す。
var ErrNoEvidence = errors.New("no " + render.EvidenceFileName)

// UnlistedLabel は、.evidence.json に記録のないブロックに付ける印。
func UnlistedLabel(lang i18n.Lang) string { return lang.T("一覧にない記述") }

// HTMLPath はページの、HTML の出力先からのパスを返す（.md を .html に替える）。
func HTMLPath(page string) string { return strings.TrimSuffix(page, ".md") + ".html" }

// Build は wiki の出力先を読み、HTML のページを組み立てる。
func Build(o Options) (*Result, error) {
	data, err := os.ReadFile(filepath.Join(o.WikiDir, render.EvidenceFileName))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoEvidence
	}
	if err != nil {
		return nil, err
	}
	var ev render.Evidence
	if err := json.Unmarshal(data, &ev); err != nil {
		return nil, fmt.Errorf("%s: %w", render.EvidenceFileName, err)
	}
	dg, err := render.ReadDiagrams(o.WikiDir)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", render.DiagramsFileName, err)
	}
	lang := ev.Lang()
	res := &Result{Files: map[string][]byte{}, Unlisted: map[string]int{}, Static: map[string]int{}, NoDiagrams: dg == nil, Lang: lang}
	byHash := map[string]map[string]render.EvidenceBlock{}
	for _, b := range ev.Blocks {
		if byHash[b.Page] == nil {
			byHash[b.Page] = map[string]render.EvidenceBlock{}
		}
		if _, dup := byHash[b.Page][b.Hash]; !dup {
			byHash[b.Page][b.Hash] = b
		}
	}
	pages := ev.Pages()
	sort.Strings(pages)
	titles := map[string]string{}
	parsed := map[string][]block.Block{}
	for _, p := range pages {
		md, err := os.ReadFile(filepath.Join(o.WikiDir, filepath.FromSlash(p)))
		if errors.Is(err, os.ErrNotExist) {
			continue // 一覧にあってページがない場合は、HTML も作らない
		}
		if err != nil {
			return nil, err
		}
		blocks := block.Parse(string(md))
		parsed[p] = blocks
		titles[p] = pageTitle(p, blocks)
	}
	var built []string
	for _, p := range pages {
		if _, ok := parsed[p]; ok {
			built = append(built, p)
		}
	}
	for _, p := range built {
		c := &converter{o: o, page: p, evidence: byHash[p], diagrams: dg, res: res}
		body := c.blocks(parsed[p])
		if p == "index.md" {
			// プロダクト概要は index.html になるので、すべてのページの一覧をその末尾に置く
			body += "<section class=\"page-list\">\n<h2 id=\"all-pages\">" + lang.T("ページの一覧") + "</h2>\n" + pageTree(".", built, titles, "") + "</section>\n"
			c.toc = append(c.toc, tocEntry{level: 2, id: "all-pages", text: lang.T("ページの一覧")})
		}
		res.Files[HTMLPath(p)] = []byte(document(lang, p, titles[p], body, pageTree(path.Dir(p), built, titles, p), c.toc, c.marked))
	}
	if _, ok := parsed["index.md"]; !ok {
		body := "<h1 id=\"all-pages\">" + lang.T("ページの一覧") + "</h1>\n<section class=\"page-list\">\n" + pageTree(".", built, titles, "") + "</section>\n"
		res.Files["index.html"] = []byte(document(lang, "index.md", lang.T("ページの一覧"), body, pageTree(".", built, titles, "index.md"), nil, false))
	}
	return res, nil
}

// pageTitle はページの題（最初の h1）を返す。なければパスを返す。
func pageTitle(p string, blocks []block.Block) string {
	for _, b := range blocks {
		if b.Kind == block.Heading && b.Level == 1 {
			return b.Text
		}
	}
	return p
}

// tocEntry はページの中の目次に載せる見出し。
type tocEntry struct {
	level    int
	id, text string
}

// EvidenceStorageKey は、印と根拠を見せるかの選択を保存する localStorage のキー。値は "shown" か "hidden"。
const EvidenceStorageKey = "repowiki.evidence"

// evidenceScript は、保存した選択を読んで html 要素の data-evidence とボタンの aria-pressed を決め、ボタンで切り替える。
// 選択がなければ隠す。localStorage を使えない（禁じられている、容量がない）ときも隠し、保存せずに切り替えだけを働かせる。
// ほかのタブでの選択（storage）と、戻る操作で bfcache から復元したページ（pageshow）にも、保存した選択を当て直す。
const evidenceScript = `(function(){var k="` + EvidenceStorageKey + `",r=document.documentElement,b=document.getElementById("evidence-toggle");` +
	`function saved(){try{return localStorage.getItem(k)==="shown"}catch(e){return false}}` +
	`function apply(s){r.setAttribute("data-evidence",s?"shown":"hidden");b.setAttribute("aria-pressed",s?"true":"false")}` +
	`apply(saved());` +
	`b.addEventListener("click",function(){var s=r.getAttribute("data-evidence")!=="shown";apply(s);try{localStorage.setItem(k,s?"shown":"hidden")}catch(e){}});` +
	`addEventListener("storage",function(e){if(e.key===k||e.key===null){apply(saved())}});` +
	`addEventListener("pageshow",function(e){if(e.persisted){apply(saved())}})})();`

// document はページの HTML の全体を組み立てる。page は wiki の出力先からのパスで、資源への相対パスの計算に使う。
// tree は左に置くページの一覧、toc は右に置くページの中の目次（h2 と h3）。
// toggle は、LLM の判断か文書の記載の印があるページで、印と根拠の表示を切り替えるボタンを置くかを示す。
// html 要素の lang は、viewer.js が図の操作のラベルの言語を決めるのにも使う。
func document(lang i18n.Lang, page, title, body, tree string, toc []tocEntry, toggle bool) string {
	up := strings.Repeat("../", strings.Count(page, "/"))
	var sb strings.Builder
	sb.WriteString("<!doctype html>\n<html lang=\"" + string(lang) + "\">\n<head>\n<meta charset=\"utf-8\">\n")
	sb.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	sb.WriteString("<title>" + html.EscapeString(plainText(title)) + "</title>\n")
	sb.WriteString("<link rel=\"stylesheet\" href=\"" + up + "assets/viewer.css?v=" + assetVersion + "\">\n</head>\n<body>\n")
	sb.WriteString("<header class=\"top\"><button type=\"button\" class=\"nav-toggle\" aria-label=\"" + lang.T("ページの一覧") + "\" aria-controls=\"site-nav\" aria-expanded=\"false\">☰</button>" +
		"<a class=\"home\" href=\"" + up + "index.html\">" + lang.T("トップ") + "</a> <span class=\"path\">" + html.EscapeString(page) + "</span>")
	if toggle {
		sb.WriteString("<button type=\"button\" class=\"evidence-toggle\" id=\"evidence-toggle\" aria-pressed=\"false\">" + lang.T("印と根拠を表示") + "</button>")
	}
	sb.WriteString("</header>\n")
	if toggle {
		// 本文より前で、印と根拠を見せるかを決め、ボタンを働かせる。viewer.js は本文と mermaid.min.js の後に読むので、
		// そこで決めると一瞬だけ違う表示が出て、読み終えるまでボタンが効かない。
		// JavaScript が動かなければ data-evidence が付かず、印と根拠はすべて見え、ボタンは隠れる（viewer.css）。
		sb.WriteString("<script>" + evidenceScript + "</script>\n")
	}
	sb.WriteString("<div class=\"layout\">\n<nav class=\"site-nav\" id=\"site-nav\" aria-label=\"" + lang.T("ページの一覧") + "\">\n" + tree + "</nav>\n")
	sb.WriteString("<main>\n" + body + "</main>\n")
	// 同じ文言の h3（「この規則を通るユースケース」など）は節ごとに繰り返されるので、目次には載せない
	h3 := map[string]int{}
	for _, e := range toc {
		if e.level == 3 {
			h3[e.text]++
		}
	}
	var entries []tocEntry
	for _, e := range toc {
		if e.level == 2 || h3[e.text] == 1 {
			entries = append(entries, e)
		}
	}
	if len(entries) > 1 {
		sb.WriteString("<nav class=\"toc\" aria-label=\"" + lang.T("このページの目次") + "\">\n<div class=\"toc-title\">" + lang.T("このページ") + "</div>\n<ul>\n")
		for _, e := range entries {
			fmt.Fprintf(&sb, "<li class=\"toc-h%d\"><a href=\"#%s\">%s</a></li>\n", e.level, html.EscapeString(e.id), html.EscapeString(plainText(e.text)))
		}
		sb.WriteString("</ul>\n</nav>\n")
	}
	sb.WriteString("</div>\n")
	sb.WriteString("<script src=\"" + up + "assets/mermaid.min.js\"></script>\n")
	sb.WriteString("<script src=\"" + up + "assets/viewer.js?v=" + assetVersion + "\"></script>\n</body>\n</html>\n")
	return sb.String()
}

// plainText はインラインの構文を落とした文字列を返す（題などに使う）。
func plainText(s string) string {
	out := Inline(s, nil)
	out = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(out, "")
	return html.UnescapeString(out)
}

// pageTree はページのパスをディレクトリの階層に沿って並べたリストを返す。from はリンクの基準のディレクトリ（HTML の出力先からのパス）。
// 並びはプロダクト概要の目次と同じ読む順にする。current が空でなければ左の一覧として組み立て、そのページの項目に印を付ける。左の一覧では、
// ディレクトリの index.md をディレクトリの名前のリンクにし、ページを持たず一つのディレクトリだけを持つ階層をまとめて、入れ子を浅くする。
func pageTree(from string, pages []string, titles map[string]string, current string) string {
	side := current != ""
	type dir struct {
		files []string
		index string
		dirs  map[string]*dir
	}
	root := &dir{dirs: map[string]*dir{}}
	for _, p := range pages {
		d := root
		parts := strings.Split(p, "/")
		for _, part := range parts[:len(parts)-1] {
			if d.dirs[part] == nil {
				d.dirs[part] = &dir{dirs: map[string]*dir{}}
			}
			d = d.dirs[part]
		}
		if side && d != root && parts[len(parts)-1] == "index.md" {
			d.index = p
			continue
		}
		d.files = append(d.files, p)
	}
	curAttr := func(p string) string {
		if p == current {
			return " class=\"current\" aria-current=\"page\""
		}
		return ""
	}
	link := func(p, text string) string {
		title := ""
		if side {
			// 左の一覧ではディレクトリの名前を出すので、ページの題を添える
			title = " title=\"" + html.EscapeString(plainText(titles[p])) + "\""
		}
		return "<a href=\"" + html.EscapeString(escapePath(relPath(from, HTMLPath(p)))) + "\"" + title + ">" + html.EscapeString(text) + "</a>"
	}
	var sb strings.Builder
	var write func(d *dir, prefix string)
	write = func(d *dir, prefix string) {
		sb.WriteString("<ul>\n")
		slices.SortFunc(d.files, render.ComparePages)
		for _, p := range d.files {
			sb.WriteString("<li" + curAttr(p) + ">" + link(p, plainText(titles[p])) + " <span class=\"path\">" + html.EscapeString(p) + "</span></li>\n")
		}
		var names []string
		for n := range d.dirs {
			names = append(names, n)
		}
		slices.SortFunc(names, func(a, b string) int { return render.ComparePages(prefix+a, prefix+b) })
		for _, n := range names {
			sub, label := d.dirs[n], n
			subPrefix := prefix + n + "/"
			for side && len(sub.files) == 0 && sub.index == "" && len(sub.dirs) == 1 {
				for k, v := range sub.dirs {
					sub, label, subPrefix = v, label+"/"+k, subPrefix+k+"/"
				}
			}
			if sub.index != "" {
				sb.WriteString("<li" + curAttr(sub.index) + ">" + link(sub.index, label))
			} else {
				sb.WriteString("<li class=\"dir\"><span class=\"dir-name\">" + html.EscapeString(label) + "/</span>")
			}
			sb.WriteString("\n")
			if len(sub.files) > 0 || len(sub.dirs) > 0 {
				write(sub, subPrefix)
			}
			sb.WriteString("</li>\n")
		}
		sb.WriteString("</ul>\n")
	}
	write(root, "")
	return sb.String()
}

// converter は一つのページのブロックを HTML にする。
type converter struct {
	o        Options
	page     string
	evidence map[string]render.EvidenceBlock
	diagrams *render.Diagrams
	res      *Result
	ids      map[string]int
	toc      []tocEntry
	// marked は、LLM の判断か文書の記載の印を付けたブロックがあったかを示す（印と根拠の切り替えのボタンを置くか）。
	marked bool
}

// mark はブロックの根拠の種類の印を返す。事実のブロックには付けない。記録のないブロックは数える。
func (c *converter) mark(b block.Block) (class, label string) {
	eb, ok := c.evidence[b.Hash()]
	if !ok {
		c.res.Unlisted[c.page]++
		return "unlisted", UnlistedLabel(c.res.Lang)
	}
	switch eb.Basis {
	case string(block.Judgment):
		c.marked = true
		return "judgment", c.res.Lang.T("LLM の判断")
	case string(block.Doc):
		c.marked = true
		return "doc", c.res.Lang.T("文書の記載")
	}
	return "", ""
}

func markSpan(class, label string) string {
	if class == "" {
		return ""
	}
	return "<span class=\"mark mark-" + class + "\">" + label + "</span>"
}

func classAttr(class string) string {
	if class == "" {
		return ""
	}
	return " class=\"basis-" + class + "\""
}

func (c *converter) inline(s string) string {
	return Inline(s, func(t string) string { return c.o.Link(c.page, t) })
}

// blocks はページのブロックの列を HTML にする。続く項目は一つの ul に、続く表の行は一つの table にまとめる。
func (c *converter) blocks(bs []block.Block) string {
	var sb strings.Builder
	for i := 0; i < len(bs); i++ {
		b := bs[i]
		switch b.Kind {
		case block.Heading:
			cl, lb := c.mark(b)
			id := c.headingID(b.Text)
			if b.Level == 2 || b.Level == 3 {
				c.toc = append(c.toc, tocEntry{level: b.Level, id: id, text: b.Text})
			}
			fmt.Fprintf(&sb, "<h%d id=\"%s\"%s>%s%s</h%d>\n", b.Level, html.EscapeString(id), classAttr(cl), c.inline(b.Text), markSpan(cl, lb), b.Level)
		case block.Paragraph:
			cl, lb := c.mark(b)
			sb.WriteString("<p" + classAttr(cl) + ">" + markSpan(cl, lb) + c.basisText(b.Text, cl) + "</p>\n")
		case block.Item:
			sb.WriteString("<ul>\n")
			for ; i < len(bs) && bs[i].Kind == block.Item; i++ {
				cl, lb := c.mark(bs[i])
				sb.WriteString("<li" + classAttr(cl) + ">" + markSpan(cl, lb) + c.basisText(bs[i].Text, cl) + "</li>\n")
			}
			i--
			sb.WriteString("</ul>\n")
		case block.Row:
			// 続く表の行を一つの表にする。見出しの行が来たら、そこから別の表にする
			j := i + 1
			for j < len(bs) && bs[j].Kind == block.Row && !bs[j].Header {
				j++
			}
			sb.WriteString("<div class=\"table\"><table>\n")
			for _, r := range bs[i:j] {
				cl, lb := c.mark(r)
				tag := "td"
				if r.Header {
					tag = "th"
				}
				sb.WriteString("<tr" + classAttr(cl) + ">")
				for k, cell := range r.Cells {
					m := ""
					if k == 0 {
						m = markSpan(cl, lb)
					}
					sb.WriteString("<" + tag + ">" + m + c.inline(cell) + "</" + tag + ">")
				}
				sb.WriteString("</tr>\n")
			}
			sb.WriteString("</table></div>\n")
			i = j - 1
		case block.Code:
			cl, lb := c.mark(b)
			if b.Lang == "mermaid" {
				sb.WriteString(c.diagram(b, cl, lb))
				continue
			}
			lang := ""
			if b.Lang != "" {
				lang = " class=\"language-" + html.EscapeString(b.Lang) + "\""
			}
			sb.WriteString("<pre" + classAttr(cl) + ">" + markSpan(cl, lb) + "<code" + lang + ">" + html.EscapeString(b.Text) + "</code></pre>\n")
		}
	}
	return sb.String()
}

// basisText は、根拠の印の付くブロックの本文を HTML にする。末尾の「根拠：」「出典：」（英語では Evidence: と Documented in:）からの
// リンクの列は、本文と見分けられるよう別の要素に入れる（internal/output/render の summaries が本文の後ろに空白を挟んで付ける）。
// 印と同じ語は LLM の本文にも現れうるので、どちらの印も探して、後ろにあるほうで分ける。
func (c *converter) basisText(text, class string) string {
	if class == "" {
		return c.inline(text)
	}
	i := max(strings.LastIndex(text, " "+c.res.Lang.T("根拠：")), strings.LastIndex(text, " "+c.res.Lang.T("出典：")))
	if i <= 0 {
		return c.inline(text)
	}
	return c.inline(text[:i]) + " <span class=\"basis-links\">" + c.inline(text[i+1:]) + "</span>"
}

var slugDrop = regexp.MustCompile(`[^\p{L}\p{N}\p{M} _-]`)

// headingID は GitHub と同じ規則（小文字、記号を落とし、空白を - に）で見出しの ID を作る。同じ ID には -1、-2 を付ける。
func (c *converter) headingID(text string) string {
	s := strings.ToLower(plainText(text))
	s = slugDrop.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, " ", "-")
	if c.ids == nil {
		c.ids = map[string]int{}
	}
	n := c.ids[s]
	c.ids[s]++
	if n > 0 {
		return fmt.Sprintf("%s-%d", s, n)
	}
	return s
}

// diagramNode は図のデータとしてページに埋め込むノード。
type diagramNode struct {
	Alias  string `json:"alias"`
	ID     string `json:"id"`
	Label  string `json:"label"`
	Group  string `json:"group,omitempty"`
	Source string `json:"source,omitempty"`
	Page   string `json:"page,omitempty"`
}

// diagramData はページに埋め込む図のデータ。Interactive が偽なら、拡大縮小と移動だけをする。
type diagramData struct {
	Kind        string                 `json:"kind"`
	Source      string                 `json:"source"`
	Interactive bool                   `json:"interactive"`
	Nodes       []diagramNode          `json:"nodes,omitempty"`
	Groups      []mermaid.DiagramGroup `json:"groups,omitempty"`
	Lines       []mermaid.Line         `json:"lines,omitempty"`
}

// diagram は Mermaid のコードブロックを図の要素にする。
// .diagrams.json の記録がないか、記録から組み立てた記述がブロックの中身と一致しなければ、拡大縮小だけの図にして数える。
func (c *converter) diagram(b block.Block, cl, lb string) string {
	d := diagramData{Kind: strings.Fields(b.Text + " x")[0], Source: b.Text}
	rec, ok := c.diagrams.Find(c.page, b.Hash())
	if ok && rec.Full() == b.Text {
		d.Kind, d.Interactive, d.Groups, d.Lines = rec.Kind, true, rec.Groups, rec.Lines
		refs := map[string]render.Ref{}
		if eb, ok := c.evidence[b.Hash()]; ok {
			for _, r := range eb.Evidence {
				refs[r.ID] = r
			}
		}
		for _, n := range rec.Nodes {
			dn := diagramNode{Alias: n.Alias, ID: n.ID, Label: n.Label, Group: n.Group}
			if r, ok := refs[n.ID]; ok && r.File != "" {
				dn.Source = c.o.SourceLink(c.page, r.File, r.Line)
			}
			if n.Page != "" {
				dn.Page = escapePath(relPath(path.Dir(c.page), HTMLPath(n.Page)))
			}
			d.Nodes = append(d.Nodes, dn)
		}
	} else {
		c.res.Static[c.page]++
	}
	data, _ := json.Marshal(d) // 既定の HTML のエスケープで </script> を閉じさせない
	var sb strings.Builder
	sb.WriteString("<figure class=\"diagram\" data-kind=\"" + html.EscapeString(d.Kind) + "\">" + markSpan(cl, lb) + "\n")
	sb.WriteString("<script type=\"application/json\" class=\"diagram-data\">" + string(data) + "</script>\n")
	sb.WriteString("<pre class=\"diagram-source\">" + html.EscapeString(b.Text) + "</pre>\n")
	sb.WriteString("</figure>\n")
	return sb.String()
}

var scheme = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)

// safeSchemes はリンクにしてよいスキーム。ほかのスキーム（javascript: や data: など）はリンクにしない。
var safeSchemes = map[string]bool{"http": true, "https": true, "mailto": true}

// unsafeScheme は target が、リンクにしてはいけないスキームを持つかを返す。
// ブラウザと同じく、前後の空白と制御文字を除き、途中のタブと改行を無視してからスキームを読む。
func unsafeScheme(target string) bool {
	t := strings.TrimFunc(target, func(r rune) bool { return r <= ' ' })
	t = strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, t)
	m := scheme.FindString(t)
	if m == "" {
		return false
	}
	return !safeSchemes[strings.ToLower(strings.TrimSuffix(m, ":"))]
}

// Link はページの中のリンクの宛先を書き換える。
//  1. wiki の出力先の中の .md を指せば、対応する HTML のページへの相対リンクにする
//  2. リポジトリのルートの中を指せば、ソースへのリンクにする（SourceLink と同じ規則）
//  3. どちらでもない相対リンクと、http、https、mailto のリンクと、ページの中の見出しへのリンクはそのまま残す
//  4. ほかのスキーム（javascript: など）を持つリンクは空の文字列を返す。呼び出し側はリンクにしない
//
// # 以降はどの場合もそのまま付け直す。
func (o Options) Link(page, target string) string {
	if unsafeScheme(target) {
		return ""
	}
	if target == "" || strings.HasPrefix(target, "#") || scheme.MatchString(target) {
		return target
	}
	p, frag, _ := strings.Cut(target, "#")
	if frag != "" {
		frag = "#" + frag
	}
	unesc, err := url.PathUnescape(p)
	if err != nil {
		return target
	}
	abs := filepath.Join(o.WikiDir, filepath.FromSlash(path.Dir(page)), filepath.FromSlash(unesc))
	if rel, ok := within(o.WikiDir, abs); ok && strings.HasSuffix(rel, ".md") {
		return escapePath(relPath(path.Dir(page), HTMLPath(rel))) + frag
	}
	if rel, ok := within(o.RepoRoot, abs); ok {
		return o.sourceHref(page, rel) + frag
	}
	return target
}

// SourceLink は、リポジトリのルートからのパス file への、HTML のページからのリンクを返す。line が 0 より大きければ #L<行> を付ける。
func (o Options) SourceLink(page, file string, line int) string {
	href := o.sourceHref(page, path.Clean(strings.ReplaceAll(file, `\`, "/")))
	if line > 0 {
		href += fmt.Sprintf("#L%d", line)
	}
	return href
}

func (o Options) sourceHref(page, repoRel string) string {
	if o.SourceURL != "" {
		base := o.SourceURL
		if !strings.HasSuffix(base, "/") {
			base += "/"
		}
		if repoRel == "." {
			return base
		}
		return base + escapePath(repoRel)
	}
	from := filepath.Join(o.DestDir, filepath.FromSlash(path.Dir(page)))
	target := filepath.Join(o.RepoRoot, filepath.FromSlash(repoRel))
	rel, err := filepath.Rel(from, target)
	if err != nil {
		// 出力先とリポジトリが別のドライブにあると相対パスを作れないので、file の URL にする
		return (&url.URL{Scheme: "file", Path: "/" + strings.TrimPrefix(filepath.ToSlash(target), "/")}).String()
	}
	return escapePath(filepath.ToSlash(rel))
}

// within は abs が dir の中にあれば、dir からのスラッシュ区切りのパスを返す。
func within(dir, abs string) (string, bool) {
	if dir == "" {
		return "", false
	}
	rel, err := filepath.Rel(dir, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// relPath はスラッシュ区切りのディレクトリ fromDir から to への相対パスを返す。
func relPath(fromDir, to string) string {
	rel, err := filepath.Rel(filepath.FromSlash(fromDir), filepath.FromSlash(to))
	if err != nil {
		return to
	}
	return filepath.ToSlash(rel)
}

func escapePath(p string) string { return (&url.URL{Path: p}).EscapedPath() }
