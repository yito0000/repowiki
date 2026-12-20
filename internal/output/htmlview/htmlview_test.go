package htmlview

import (
	"bytes"
	"context"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/analyze/ci"
	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/output/render"
)

var update = flag.Bool("update", false, "update golden files")

// fixtureWiki は internal/output/render/testdata/repo を一時ディレクトリに写し、その中の wiki/ に --no-llm 相当のページを日本語で書き出す。
func fixtureWiki(t *testing.T) (repo, wiki string) {
	t.Helper()
	return fixtureWikiIn(t, "ja")
}

// fixtureWikiIn は、固定の文言の言語を決めて fixtureWiki と同じ wiki を書き出す。
func fixtureWikiIn(t *testing.T, language string) (repo, wiki string) {
	t.Helper()
	repo = t.TempDir()
	copyTree(t, filepath.Join("..", "render", "testdata", "repo"), repo)
	wiki = filepath.Join(repo, "wiki")
	res, err := golang.Analyze(context.Background(), golang.Options{RepoRoot: repo, OutDir: wiki})
	if err != nil {
		t.Fatal(err)
	}
	if err := ci.Analyze(repo, res.Graph, nil); err != nil {
		t.Fatal(err)
	}
	s := &render.Site{
		Facts:   render.Facts{Graph: res.Graph, RepoRoot: repo, GOOS: res.GOOS, GOARCH: res.GOARCH, GoVersion: "go1.27.0"},
		Options: render.Options{OutDir: wiki, Language: language, Repowiki: "v0.0.0-test"},
	}
	files, err := s.Build()
	if err != nil {
		t.Fatal(err)
	}
	if err := render.Write(wiki, files); err != nil {
		t.Fatal(err)
	}
	return repo, wiki
}

func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if info.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestLink(t *testing.T) {
	root := filepath.FromSlash("/r")
	if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}
	o := Options{RepoRoot: root, WikiDir: filepath.Join(root, "wiki"), DestDir: filepath.Join(root, "build", "site")}
	page := "modules/example.com/mod/pkg/server/index.md"
	cases := []struct{ target, want string }{
		// ページ間のリンクは .html にし、# 以降を保つ
		{"../../index.md", "../../index.html"},
		{"../../index.md#パッケージ", "../../index.html#パッケージ"},
		{"https://pkg.go.dev/x", "https://pkg.go.dev/x"},
		{"#概要", "#概要"},
	}
	for _, c := range cases {
		if got := o.Link(page, c.target); got != c.want {
			t.Errorf("Link(%q) = %q, want %q", c.target, got, c.want)
		}
	}
	// wiki/ から build/site/ に書き出すとき、ソースへのリンクは build/site/ のページからの相対パスになる
	src := "../../../../../../server.go#L12"
	got := o.Link(page, src)
	want := "../../../../../../../server.go#L12"
	if got != want {
		t.Errorf("source link = %q, want %q", got, want)
	}
	// --source-url ではリポジトリのルートからのパスを URL の後ろにつなぐ
	o.SourceURL = "https://github.com/o/r/blob/abc123/"
	if got := o.Link(page, "../../../../../../internal/server/server.go#L12"); got != "https://github.com/o/r/blob/abc123/internal/server/server.go#L12" {
		t.Errorf("source url link = %q", got)
	}
	if got := o.SourceLink(page, "internal/server/server.go", 12); got != "https://github.com/o/r/blob/abc123/internal/server/server.go#L12" {
		t.Errorf("SourceLink = %q", got)
	}
	// wiki の外でリポジトリの外を指す相対リンクはそのまま残す
	if got := o.Link("index.md", "../../elsewhere.txt"); got != "../../elsewhere.txt" {
		t.Errorf("outside link = %q", got)
	}
}

func TestLink_Schemes(t *testing.T) {
	o := Options{RepoRoot: "/r", WikiDir: "/r/wiki", DestDir: "/r/site"}
	// http、https、mailto 以外のスキームは空になる。大文字と小文字、前後の空白、途中のタブと改行で判定をすり抜けない
	for _, target := range []string{
		"javascript:alert(1)",
		" JavaScript:alert(1)",
		"java\tscript:alert(1)",
		"java\nscript:alert(1)",
		"\x01javascript:alert(1)",
		"data:text/html,x",
		"vbscript:x",
	} {
		if got := o.Link("index.md", target); got != "" {
			t.Errorf("Link(%q) = %q, want empty", target, got)
		}
	}
	for _, target := range []string{"https://example.com", "HTTP://example.com", "mailto:a@example.com"} {
		if got := o.Link("index.md", target); got != target {
			t.Errorf("Link(%q) = %q, want unchanged", target, got)
		}
	}
}

// buildFrom は wiki から HTML を組み立てる。dest はリポジトリ直下の site/。
func buildFrom(t *testing.T, repo, wiki string) *Result {
	t.Helper()
	res, err := Build(Options{RepoRoot: repo, WikiDir: wiki, DestDir: filepath.Join(repo, "site")})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestBuild_Marks(t *testing.T) {
	repo, wiki := fixtureWiki(t)
	// LLM の判断の段落と、文書の記載の項目を、根拠の一覧に記録して足す
	evPath := filepath.Join(wiki, render.EvidenceFileName)
	pagePath := "modules/example.com/mod/pkg/core/index.md"
	full := filepath.Join(wiki, filepath.FromSlash(pagePath))
	md, _ := os.ReadFile(full)
	judgment := block.Block{Kind: block.Paragraph, Text: "core does the work."}
	doc := block.Block{Kind: block.Item, Text: "Documented."}
	added := string(md) + "\n" + judgment.Markdown() + "\n\n" + doc.Markdown() + "\n\nA hand-written paragraph.\n"
	os.WriteFile(full, []byte(added), 0o644)
	evData, _ := os.ReadFile(evPath)
	evText := strings.Replace(string(evData), `"blocks": [`, `"blocks": [
    {"page": "`+pagePath+`", "hash": "`+judgment.Hash()+`", "basis": "judgment"},
    {"page": "`+pagePath+`", "hash": "`+doc.Hash()+`", "basis": "doc"},`, 1)
	os.WriteFile(evPath, []byte(evText), 0o644)

	res := buildFrom(t, repo, wiki)
	page := string(res.Files["modules/example.com/mod/pkg/core/index.html"])
	if !strings.Contains(page, `<p class="basis-judgment"><span class="mark mark-judgment">LLM の判断</span>core does the work.</p>`) {
		t.Errorf("the judgment paragraph must be marked:\n%s", page)
	}
	if !strings.Contains(page, `<li class="basis-doc"><span class="mark mark-doc">文書の記載</span>Documented.</li>`) {
		t.Errorf("the doc item must be marked:\n%s", page)
	}
	if !strings.Contains(page, `<p class="basis-unlisted"><span class="mark mark-unlisted">一覧にない記述</span>A hand-written paragraph.</p>`) {
		t.Errorf("the hand-written paragraph must be marked as unlisted:\n%s", page)
	}
	if res.Unlisted[pagePath] != 1 || len(res.Unlisted) != 1 {
		t.Errorf("unlisted = %v", res.Unlisted)
	}
	// 事実の表の行には印が付かない
	for _, line := range strings.Split(page, "\n") {
		if strings.HasPrefix(line, "<tr") && strings.Contains(line, "mark") {
			t.Errorf("a fact row must not be marked: %s", line)
		}
	}
}

func TestBuild_Diagrams(t *testing.T) {
	repo, wiki := fixtureWiki(t)
	res := buildFrom(t, repo, wiki)
	arch := string(res.Files["design/architecture.html"])
	if !strings.Contains(arch, `"interactive":true`) || !strings.Contains(arch, `"page":"../modules/example.com/mod/pkg/core/index.html"`) {
		t.Errorf("a recorded diagram must embed its data:\n%s", arch)
	}
	// site/design/architecture.html から見たリポジトリの core/
	if !strings.Contains(arch, `"source":"../../core"`) {
		t.Errorf("a package node must link to its source:\n%s", arch)
	}
	if len(res.Static) != 0 {
		t.Errorf("static = %v", res.Static)
	}

	// 矢印を一本消した図は、拡大縮小だけの図になり、件数が 1 になる
	p := filepath.Join(wiki, "design", "architecture.md")
	md, _ := os.ReadFile(p)
	edited := strings.Replace(string(md), "  n1 --> n2\n", "", 1)
	if edited == string(md) {
		t.Fatalf("the fixture has no arrow n1 --> n2:\n%s", md)
	}
	os.WriteFile(p, []byte(edited), 0o644)
	res = buildFrom(t, repo, wiki)
	arch = string(res.Files["design/architecture.html"])
	if res.Static["design/architecture.md"] != 1 || !strings.Contains(arch, `"interactive":false`) {
		t.Errorf("static = %v", res.Static)
	}
}

func TestBuild_IndexListsPages(t *testing.T) {
	repo, wiki := fixtureWiki(t)
	res := buildFrom(t, repo, wiki)
	idx := string(res.Files["index.html"])
	for _, want := range []string{
		`<a href="modules/example.com/mod/pkg/core/index.html">`,
		`<a href="design/architecture.html">アーキテクチャ設計</a>`,
		`<span class="dir-name">design/</span>`,
		`<span class="dir-name">modules/</span>`,
		`ページの一覧`,
		`プロダクト概要`,
	} {
		if !strings.Contains(idx, want) {
			t.Errorf("index.html lacks %q:\n%s", want, idx)
		}
	}
	// すべての .md に対応する HTML ができる
	var md []string
	filepath.Walk(wiki, func(p string, info os.FileInfo, err error) error {
		if err == nil && strings.HasSuffix(p, ".md") {
			rel, _ := filepath.Rel(wiki, p)
			md = append(md, HTMLPath(filepath.ToSlash(rel)))
		}
		return nil
	})
	sort.Strings(md)
	for _, p := range md {
		if _, ok := res.Files[p]; !ok {
			t.Errorf("%s is missing", p)
		}
	}
}

func TestWrite(t *testing.T) {
	repo, wiki := fixtureWiki(t)
	// 目印のない、ファイルを含む出力先ではエラーになり、何も書かれない
	other := t.TempDir()
	os.WriteFile(filepath.Join(other, "keep.txt"), []byte("x"), 0o644)
	res := buildFrom(t, repo, wiki)
	if err := Write(other, res.Files, res.Lang); err != ErrNotOurs {
		t.Errorf("err = %v", err)
	}
	if entries, _ := os.ReadDir(other); len(entries) != 1 {
		t.Errorf("nothing must be written: %v", entries)
	}

	// 空の出力先に書き出すと .repowiki-html と assets ができる
	dest := filepath.Join(t.TempDir(), "site")
	if err := Write(dest, res.Files, res.Lang); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{MarkerName, "assets/viewer.js", "assets/viewer.css", "index.html", "design/build-deploy.html"} {
		if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(p))); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dest, "assets", "README.md")); err == nil {
		t.Error("assets/README.md must not be written")
	}

	// 二回続けて書き出すと差分が生じない
	before := snapshot(t, dest)
	if err := Write(dest, buildFrom(t, repo, wiki).Files, res.Lang); err != nil {
		t.Fatal(err)
	}
	after := snapshot(t, dest)
	if len(before) != len(after) {
		t.Errorf("files changed: %d -> %d", len(before), len(after))
	}
	for p, b := range before {
		if !bytes.Equal(after[p], b) {
			t.Errorf("%s changed on the second write", p)
		}
	}

	// ページが一つ減ると、そのページの HTML が消える
	files := buildFrom(t, repo, wiki).Files
	delete(files, "design/release.html")
	if err := Write(dest, files, res.Lang); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "design", "release.html")); err == nil {
		t.Error("design/release.html must be removed")
	}
}

func TestBuild_NoDiagramsFile(t *testing.T) {
	repo, wiki := fixtureWiki(t)
	os.Remove(filepath.Join(wiki, render.DiagramsFileName))
	res := buildFrom(t, repo, wiki)
	if !res.NoDiagrams || len(res.Static) == 0 {
		t.Errorf("noDiagrams = %v, static = %v", res.NoDiagrams, res.Static)
	}
	for p, b := range res.Files {
		if strings.Contains(string(b), `"interactive":true`) {
			t.Errorf("%s has an interactive diagram without .diagrams.json", p)
		}
	}
}

func TestBuild_NoEvidence(t *testing.T) {
	if _, err := Build(Options{WikiDir: t.TempDir()}); err != ErrNoEvidence {
		t.Errorf("err = %v", err)
	}
}

func snapshot(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			out[filepath.ToSlash(rel)], _ = os.ReadFile(p)
		}
		return nil
	})
	return out
}

// TestBuild_Golden は internal/output/render/testdata/golden 相当の wiki から作った HTML を golden と比べる。
// 一時ディレクトリの位置に左右されないよう、ソースへのリンクは --source-url で固定する。
func TestBuild_Golden(t *testing.T) {
	repo, wiki := fixtureWiki(t)
	res, err := Build(Options{RepoRoot: repo, WikiDir: wiki, DestDir: filepath.Join(repo, "site"), SourceURL: "https://example.com/src/"})
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "golden")
	if *update {
		os.RemoveAll(golden)
		for p, b := range res.Files {
			full := filepath.Join(golden, filepath.FromSlash(p))
			os.MkdirAll(filepath.Dir(full), 0o755)
			if err := os.WriteFile(full, b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	want := snapshot(t, golden)
	if len(want) != len(res.Files) {
		var got []string
		for p := range res.Files {
			got = append(got, p)
		}
		sort.Strings(got)
		t.Fatalf("files = %v, golden has %d (run go test -update)", got, len(want))
	}
	for p, b := range res.Files {
		if !bytes.Equal(bytes.ReplaceAll(want[p], []byte("\r\n"), []byte("\n")), b) {
			t.Errorf("%s differs from golden (run go test -update)", p)
		}
	}
}

func TestBuild_Navigation(t *testing.T) {
	repo, wiki := fixtureWiki(t)
	evPath := filepath.Join(wiki, render.EvidenceFileName)
	pagePath := "modules/example.com/mod/pkg/core/index.md"
	full := filepath.Join(wiki, filepath.FromSlash(pagePath))
	md, _ := os.ReadFile(full)
	judgment := block.Block{Kind: block.Paragraph, Text: "core does the work. 根拠：[`Run`](core.go#L1)、[`Stop`](core.go#L9)"}
	os.WriteFile(full, []byte(string(md)+"\n"+judgment.Markdown()+"\n"), 0o644)
	evData, _ := os.ReadFile(evPath)
	os.WriteFile(evPath, []byte(strings.Replace(string(evData), `"blocks": [`, `"blocks": [
    {"page": "`+pagePath+`", "hash": "`+judgment.Hash()+`", "basis": "judgment"},`, 1)), 0o644)

	res := buildFrom(t, repo, wiki)
	page := string(res.Files["modules/example.com/mod/pkg/core/index.html"])
	t.Run("根拠のリンクの列は本文と別の要素に入る", func(t *testing.T) {
		re := regexp.MustCompile(`core does the work\. <span class="basis-links">根拠：<a href="[^"]*core\.go#L1"><code>Run</code></a>、<a href="[^"]*core\.go#L9"><code>Stop</code></a></span></p>`)
		if !re.MatchString(page) {
			t.Errorf("the evidence links are not separated:\n%s", page)
		}
	})
	t.Run("左の一覧では今のページに印が付き、index.md はディレクトリの名前のリンクになる", func(t *testing.T) {
		nav := page[strings.Index(page, `<nav class="site-nav"`):strings.Index(page, `<main>`)]
		for _, want := range []string{
			`<li class="current" aria-current="page"><a href="index.html" title="example.com/mod/core">core</a>`,
			`<a href="../../index.html" title="example.com/mod">modules/example.com/mod</a>`,
			`<a href="../../../../../design/architecture.html"`,
		} {
			if !strings.Contains(nav, want) {
				t.Errorf("nav lacks %q:\n%s", want, nav)
			}
		}
	})
	t.Run("右の目次に h2 の見出しが並ぶ", func(t *testing.T) {
		if !strings.Contains(page, `<nav class="toc" aria-label="このページの目次">`) || !strings.Contains(page, `<li class="toc-h2"><a href="#`) {
			t.Errorf("page has no table of contents:\n%s", page)
		}
	})
	t.Run("同梱物の URL に版の印が付く", func(t *testing.T) {
		if !strings.Contains(page, `assets/viewer.css?v=`+assetVersion+`"`) || !strings.Contains(page, `assets/viewer.js?v=`+assetVersion+`"`) {
			t.Errorf("asset URLs lack the version:\n%s", page[:600])
		}
	})
}

// TestPageTree_ReadingOrder は、ページの一覧がプロダクト概要の目次と同じ順（機能別リファレンス、設計書を読む順に、最後にモジュール）に並ぶことを確かめる。
func TestPageTree_ReadingOrder(t *testing.T) {
	want := []string{"index", "reference/pay", "design/usage-flows", "design/usecases", "design/api", "design/testing", "design/database/users", "modules/example.com/mod/pkg/core/zz", "modules/example.com/mod/pkg/design/aa"}
	titles := map[string]string{}
	var pages []string
	for _, p := range want {
		pages = append(pages, p+".md")
		titles[p+".md"] = p
	}
	slices.Sort(pages)
	for _, current := range []string{"", "index.md"} {
		var got []string
		for _, m := range regexp.MustCompile(`href="([^"]+)\.html"`).FindAllStringSubmatch(pageTree(".", pages, titles, current), -1) {
			got = append(got, m[1])
		}
		if !slices.Equal(got, want) {
			t.Errorf("current %q:\ngot  %v\nwant %v", current, got, want)
		}
	}
}
