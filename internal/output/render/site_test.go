package render

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/yito0000/repowiki/internal/analyze/ci"
	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/llm"
	"github.com/yito0000/repowiki/internal/platform/vcs"
)

var update = flag.Bool("update", false, "update golden files")

func buildFixture(t *testing.T, info vcs.Info, pkgsite PkgsiteOptions) map[string][]byte {
	t.Helper()
	return buildFixtureIn(t, "ja", info, pkgsite)
}

// buildFixtureIn は、固定の文言の言語を決めて testdata/repo のページを組み立てる。
func buildFixtureIn(t *testing.T, language string, info vcs.Info, pkgsite PkgsiteOptions) map[string][]byte {
	t.Helper()
	repo, _ := filepath.Abs(filepath.Join("testdata", "repo"))
	out := filepath.Join(repo, "wiki") // 書き出さず、リンクの計算にだけ使う
	res, err := golang.Analyze(context.Background(), golang.Options{RepoRoot: repo, OutDir: out})
	if err != nil {
		t.Fatal(err)
	}
	if err := ci.Analyze(repo, res.Graph, nil); err != nil {
		t.Fatal(err)
	}
	s := &Site{
		Facts:   Facts{Graph: res.Graph, RepoRoot: repo, VCS: info, GOOS: res.GOOS, GOARCH: res.GOARCH, GoVersion: "go1.27.0"},
		Options: Options{OutDir: out, Pkgsite: pkgsite, Language: language, Repowiki: "v0.0.0-test"},
	}
	files, err := s.Build()
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestBuild_Golden(t *testing.T) {
	for language, golden := range map[string]string{"ja": "golden", "en": "golden_en"} {
		t.Run(language, func(t *testing.T) {
			compareGolden(t, filepath.Join("testdata", golden), buildFixtureIn(t, language, vcs.Info{}, PkgsiteOptions{}))
		})
	}
}

// compareGolden は、組み立てたファイルの一覧と中身が golden と同じことを確かめる。
func compareGolden(t *testing.T, golden string, files map[string][]byte) {
	t.Helper()
	if *update {
		os.RemoveAll(golden)
		for p, data := range files {
			full := filepath.Join(golden, filepath.FromSlash(p))
			os.MkdirAll(filepath.Dir(full), 0o755)
			if err := os.WriteFile(full, data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	var want []string
	filepath.Walk(golden, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			rel, _ := filepath.Rel(golden, path)
			want = append(want, filepath.ToSlash(rel))
		}
		return nil
	})
	var got []string
	for p := range files {
		got = append(got, p)
	}
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("files = %v\nwant %v", got, want)
	}
	for _, p := range want {
		data, _ := os.ReadFile(filepath.Join(golden, filepath.FromSlash(p)))
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
		if !bytes.Equal(files[p], data) {
			t.Errorf("%s differs from golden (run go test -update):\n%s", p, files[p])
		}
	}
}

func TestBuild_PageContents(t *testing.T) {
	files := buildFixture(t, vcs.Info{}, PkgsiteOptions{})
	mod := string(files["modules/example.com/mod/index.md"])
	if !strings.Contains(mod, "[example.com/mod/tools](tools/index.md)") {
		t.Errorf("module page must link to the replaced module:\n%s", mod)
	}
	if !strings.Contains(mod, "`golang.org/x/mod`") {
		t.Errorf("module page must list the external module:\n%s", mod)
	}
	if _, ok := files["modules/example.com/mod/pkg/index.md"]; !ok {
		t.Error("root package page must be pkg/index.md")
	}
	if _, ok := files["modules/example.com/mod/pkg/core_test/index.md"]; ok {
		t.Error("external test package must not have a page")
	}

	core := string(files["modules/example.com/mod/pkg/core/index.md"])
	for _, want := range []string{
		"## 公開 API",
		"| [`func (r *Runner) Run() string`](../../../../../../core/core.go#L",
		"`fmt` | 標準ライブラリ",
		"[example.com/mod/tools](../../tools/pkg/index.md) | リポジトリ内",
		"| [kind_string.go](../../../../../../core/kind_string.go#L1) | `stringer` |  | [`//go:generate stringer -type=Kind`](../../../../../../core/core.go#L10) |",
		"- [native.go](../../../../../../core/native.go)：cgo",
		"- [win.go](../../../../../../core/win.go)：ビルド制約（`//go:build windows`）",
		"core_ext_test.go",
	} {
		if !strings.Contains(core, want) {
			t.Errorf("core page lacks %q:\n%s", want, core)
		}
	}
	if strings.Contains(core, "helper") {
		t.Error("unexported declarations must not be in the public API list")
	}

	tools := string(files["modules/example.com/mod/tools/pkg/index.md"])
	if strings.Contains(tools, "## 生成コード") || strings.Contains(tools, "除外されたファイル") {
		t.Errorf("empty sections must not be written:\n%s", tools)
	}
}

func TestBuild_Pkgsite(t *testing.T) {
	files := buildFixture(t, vcs.Info{Tags: []string{"v1.2.3"}}, PkgsiteOptions{Mode: "always"})
	core := string(files["modules/example.com/mod/pkg/core/index.md"])
	if !strings.Contains(core, "https://pkg.go.dev/example.com/mod/core@v1.2.3") || strings.Contains(core, "## 公開 API") {
		t.Errorf("tagged commit with pkgsite=always must link to pkg.go.dev:\n%s", core)
	}
	// 疑似バージョン
	files = buildFixture(t, vcs.Info{Commit: "abcdef0123456789", CommitTime: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}, PkgsiteOptions{Mode: "always", PseudoVersion: true})
	core = string(files["modules/example.com/mod/pkg/core/index.md"])
	if !strings.Contains(core, "@v0.0.0-20260102030405-abcdef012345") {
		t.Errorf("pseudo version link missing:\n%s", core)
	}
}

func TestBuild_EvidenceDeterministic(t *testing.T) {
	a := buildFixture(t, vcs.Info{}, PkgsiteOptions{})
	b := buildFixture(t, vcs.Info{}, PkgsiteOptions{})
	if !bytes.Equal(a[EvidenceFileName], b[EvidenceFileName]) {
		t.Error(".evidence.json differs between two builds")
	}
	ev := string(a[EvidenceFileName])
	for _, want := range []string{`"goVersion": "go1.27.0"`, `"repowiki": "v0.0.0-test"`, `"id": "fmt"`} {
		if want == `"id": "fmt"` {
			if strings.Contains(ev, want) {
				t.Error("evidence must not refer to nodes that do not exist")
			}
			continue
		}
		if !strings.Contains(ev, want) {
			t.Errorf(".evidence.json lacks %s", want)
		}
	}
}

// TestBuild_EvidenceMatchesPages はページを読み直してブロックに分け、.evidence.json と一致することを確かめる。
func TestBuild_EvidenceMatchesPages(t *testing.T) {
	files := buildFixture(t, vcs.Info{}, PkgsiteOptions{})
	var ev Evidence
	if err := json.Unmarshal(files[EvidenceFileName], &ev); err != nil {
		t.Fatal(err)
	}
	recorded := map[string]int{}
	for _, b := range ev.Blocks {
		recorded[b.Page+" "+b.Hash]++
		if b.Basis == "fact" && len(b.Evidence) == 0 {
			t.Errorf("fact block without evidence in %s", b.Page)
		}
	}
	parsed := map[string]int{}
	for p, data := range files {
		if p == EvidenceFileName || p == DiagramsFileName {
			continue
		}
		for _, b := range block.Parse(string(data)) {
			parsed[p+" "+b.Hash()]++
		}
	}
	if len(recorded) != len(parsed) {
		t.Errorf("recorded %d distinct blocks, parsed %d", len(recorded), len(parsed))
	}
	for k, n := range recorded {
		if parsed[k] != n {
			t.Errorf("%s: recorded %d, parsed %d", k, n, parsed[k])
		}
	}
	// 依存一覧の表の行には、依存先のパッケージのノード ID、版、位置が記録される
	var found bool
	for _, b := range ev.Blocks {
		for _, r := range b.Evidence {
			if r.ID == "example.com/mod/tools" && b.Page == "modules/example.com/mod/pkg/core/index.md" && strings.HasPrefix(r.Version, "sha256:") && r.File == "tools" {
				found = true
			}
		}
	}
	if !found {
		t.Error("dependency row must record the dependency package as evidence")
	}
}

func TestFinalize(t *testing.T) {
	g := graph.New()
	g.AddNode(graph.Node{ID: "a"})
	s := &Site{Facts: Facts{Graph: g}}
	in := []block.Block{
		{Kind: block.Heading, Level: 1, Text: "title"},
		{Kind: block.Heading, Level: 2, Text: "empty"},
		{Kind: block.Row, Header: true, Cells: []string{"x"}},
		{Kind: block.Row, Basis: block.Fact, Cells: []string{"gone"}, Evidence: []string{"missing"}},
		{Kind: block.Heading, Level: 2, Text: "kept"},
		{Kind: block.Item, Basis: block.Fact, Text: "ok", Evidence: []string{"missing", "a"}},
		{Kind: block.Heading, Level: 2, Text: "nested"},
		{Kind: block.Heading, Level: 3, Text: "empty child"},
	}
	out := s.finalize(in)
	var texts []string
	for _, b := range out {
		texts = append(texts, b.Markdown())
	}
	want := []string{"# title", "## kept", "- ok"}
	if strings.Join(texts, "|") != strings.Join(want, "|") {
		t.Errorf("got %v, want %v", texts, want)
	}
	if len(out[2].Evidence) != 1 || out[2].Evidence[0] != "a" {
		t.Errorf("nonexistent evidence must be dropped: %v", out[2].Evidence)
	}
}

func TestWrite_RemovesStalePages(t *testing.T) {
	dir := t.TempDir()
	old := &Evidence{Version: 1, Blocks: []EvidenceBlock{{Page: "modules/x/index.md", Hash: "h"}, {Page: "modules/y/index.md", Hash: "h"}}}
	data, _ := old.Marshal()
	os.MkdirAll(filepath.Join(dir, "modules", "x"), 0o755)
	os.MkdirAll(filepath.Join(dir, "modules", "y"), 0o755)
	os.WriteFile(filepath.Join(dir, "modules", "x", "index.md"), []byte("old"), 0o644)
	os.WriteFile(filepath.Join(dir, "modules", "y", "index.md"), []byte("old"), 0o644)
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("mine"), 0o644)
	os.WriteFile(filepath.Join(dir, EvidenceFileName), data, 0o644)

	if err := Write(dir, map[string][]byte{"modules/x/index.md": []byte("new"), EvidenceFileName: []byte("{}")}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "modules", "y")); !os.IsNotExist(err) {
		t.Error("stale page and its empty directory must be removed")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "README.md")); string(b) != "mine" {
		t.Error("files not written by repowiki must be kept")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "modules", "x", "index.md")); string(b) != "new" {
		t.Error("page must be updated")
	}
}

// TestBuild_DiagramEvidence は依存の図のブロックが、図に描いたジョブをすべて根拠に持つことを確かめる。
func TestBuild_DiagramEvidence(t *testing.T) {
	files := buildFixture(t, vcs.Info{}, PkgsiteOptions{})
	var ev Evidence
	if err := json.Unmarshal(files[EvidenceFileName], &ev); err != nil {
		t.Fatal(err)
	}
	blocks := block.Parse(string(files["design/build-deploy.md"]))
	var diagram *block.Block
	for i, b := range blocks {
		if b.Kind == block.Code && b.Lang == "mermaid" && strings.Contains(b.Text, "release") && strings.Contains(b.Text, "lint") {
			diagram = &blocks[i]
		}
	}
	if diagram == nil {
		t.Fatalf("no diagram of CI jobs:\n%s", files["design/build-deploy.md"])
	}
	if got := strings.Count(diagram.Text, "-->"); got != 2 {
		t.Errorf("arrows = %d, want 2 (lint → release, test → release)", got)
	}
	var ids []string
	for _, b := range ev.Blocks {
		if b.Page == "design/build-deploy.md" && b.Hash == diagram.Hash() {
			for _, r := range b.Evidence {
				ids = append(ids, r.ID)
			}
		}
	}
	want := []string{".github/workflows/ci.yml#jobs.lint", ".github/workflows/ci.yml#jobs.release", ".github/workflows/ci.yml#jobs.test"}
	if strings.Join(ids, " ") != strings.Join(want, " ") {
		t.Errorf("diagram evidence = %v, want %v", ids, want)
	}
}

// TestBuild_LLMGolden は LLM の要約を組み込んだページを固定する。根拠と出典のリンク、節の順、欠けた要約の書き方を確かめる。
func TestBuild_LLMGolden(t *testing.T) {
	files := buildLLMFixture(t, "ja")
	compareLLMGolden(t, "golden_llm", files)
	core := string(files["modules/example.com/mod/pkg/core/index.md"])
	if strings.Contains(core, "dropped") || strings.Contains(core, "## 構成") {
		t.Error("a block without existing evidence and its empty section must not be written")
	}
	if strings.Index(core, "## 概要") > strings.Index(core, "## 使い方") {
		t.Error("sections must follow the defined order")
	}
}

// TestBuild_LLMGoldenEnglish は、同じ要約を英語の見出しと印で組み込んだページを固定する。
func TestBuild_LLMGoldenEnglish(t *testing.T) {
	compareLLMGolden(t, "golden_llm_en", buildLLMFixture(t, "en"))
}

// buildLLMFixture は、決まった要約を入れて testdata/repo のページを組み立てる。
func buildLLMFixture(t *testing.T, language string) map[string][]byte {
	t.Helper()
	repo, _ := filepath.Abs(filepath.Join("testdata", "repo"))
	out := filepath.Join(repo, "wiki")
	res, err := golang.Analyze(context.Background(), golang.Options{RepoRoot: repo, OutDir: out})
	if err != nil {
		t.Fatal(err)
	}
	j := func(sec, text string, ev ...string) llm.Block {
		return llm.Block{Kind: llm.Paragraph, Section: sec, Text: text, Basis: llm.Judgment, Evidence: ev}
	}
	sum := Summaries{
		Packages: map[string][]llm.Block{"example.com/mod/core": {
			j("usage", "Callers use `Runner.Run`.", "example.com/mod/core#Runner.Run"),
			j("overview", "core does the work.\n\n- with a list", "example.com/mod/core#Kind", "example.com/mod/core#Missing"),
			{Kind: llm.Item, Section: "overview", Text: "Documented.", Basis: llm.Doc, Evidence: []string{"example.com/mod/core"}},
			j("structure", "dropped: no evidence exists", "example.com/mod/core#Nope"),
		}},
		Files:   map[string][]llm.Block{"core/core.go": {j("overview", "core.go defines Kind.", "example.com/mod/core#Kind", "core/core.go")}},
		Modules: map[string][]llm.Block{"mod:example.com/mod": {j("overview", "The module has a core.", "example.com/mod/core")}},
		Missing: map[string]bool{"core/win.go": true},
	}
	s := &Site{
		Facts: Facts{Graph: res.Graph, RepoRoot: repo, GOOS: res.GOOS, GOARCH: res.GOARCH, GoVersion: "go1.27.0"},
		LLM: &LLMOutput{Summaries: sum, Overview: []llm.Block{
			j("purpose", "The repository runs a core.", "mod:example.com/mod"),
			j("entrypoints", "Use the `core` package as a library.", "example.com/mod/core"),
			j("operation", "It runs a core.", "example.com/mod/core"),
		}},
		Options: Options{OutDir: out, Language: language, Repowiki: "v0.0.0-test", FilePages: []string{"core/native.go"}},
	}
	files, err := s.Build()
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// compareLLMGolden は、LLM の要約が入るページだけを golden と比べる。
func compareLLMGolden(t *testing.T, name string, files map[string][]byte) {
	t.Helper()
	golden := filepath.Join("testdata", name)
	for _, p := range []string{"modules/example.com/mod/pkg/core/index.md", "modules/example.com/mod/pkg/core/native.go.md", "modules/example.com/mod/index.md", "index.md"} {
		full := filepath.Join(golden, filepath.FromSlash(p))
		if *update {
			os.MkdirAll(filepath.Dir(full), 0o755)
			os.WriteFile(full, files[p], 0o644)
		}
		want, _ := os.ReadFile(full)
		if !bytes.Equal(files[p], bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))) {
			t.Errorf("%s differs from golden (run go test -update):\n%s", p, files[p])
		}
	}
}

func TestPackagePage_NotExposedImportCaveat(t *testing.T) {
	repo, _ := filepath.Abs(filepath.Join("..", "..", "analyze", "golang", "testdata", "expose_custom"))
	out := filepath.Join(t.TempDir(), "wiki")
	res, err := golang.Analyze(context.Background(), golang.Options{RepoRoot: repo, OutDir: out})
	if err != nil {
		t.Fatal(err)
	}
	s := &Site{Facts: Facts{Graph: res.Graph, RepoRoot: repo, GOOS: res.GOOS, GOARCH: res.GOARCH}, Options: Options{OutDir: out, Language: "ja"}}
	files, err := s.Build()
	if err != nil {
		t.Fatal(err)
	}
	page := string(files[PackagePagePath("example.com/exposecustom", "example.com/exposecustom")])
	if !strings.Contains(page, "## 注意点") || !strings.Contains(page, "`net/http/pprof` を import しているため、`/debug/pprof/`") {
		t.Errorf("page:\n%s", page)
	}
}
