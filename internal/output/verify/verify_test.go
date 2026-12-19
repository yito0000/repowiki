package verify

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/analyze/ci"
	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/output/render"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

var update = flag.Bool("update", false, "update golden files")

type fixture struct {
	repo, out string
}

// newFixture は render の testdata のリポジトリを写し、LLM の段落を含む wiki を生成する。
func newFixture(t *testing.T) *fixture {
	t.Helper()
	repo := t.TempDir()
	src := filepath.Join("..", "render", "testdata", "repo")
	filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if info.IsDir() {
			return os.MkdirAll(filepath.Join(repo, rel), 0o755)
		}
		data, _ := os.ReadFile(p)
		return os.WriteFile(filepath.Join(repo, rel), bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")), 0o644)
	})
	f := &fixture{repo: repo, out: filepath.Join(repo, "wiki")}
	g, goVersion := f.analyze(t)
	j := func(text string, ev ...string) llm.Block {
		return llm.Block{Kind: llm.Paragraph, Section: "overview", Text: text, Basis: llm.Judgment, Evidence: ev}
	}
	site := &render.Site{
		Facts:   render.Facts{Graph: g, RepoRoot: repo, GOOS: "linux", GOARCH: "amd64", GoVersion: goVersion},
		Options: render.Options{OutDir: f.out, Language: "ja", Repowiki: "v0.0.0-test"},
		LLM: &render.LLMOutput{Summaries: render.Summaries{Packages: map[string][]llm.Block{"example.com/mod/core": {
			j("Callers call the `Run` method of `Runner.Run`.", "example.com/mod/core#Runner.Run"),
			j("`Runner` has a method `Run`.", "example.com/mod/core#Runner"),
			j("The package also offers `Execute`.", "example.com/mod/core"),
		}}}},
	}
	files, err := site.Build()
	if err != nil {
		t.Fatal(err)
	}
	if err := render.Write(f.out, files); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) analyze(t *testing.T) (*graph.Graph, string) {
	t.Helper()
	res, err := golang.Analyze(context.Background(), golang.Options{RepoRoot: f.repo, OutDir: f.out})
	if err != nil {
		t.Fatal(err)
	}
	if err := ci.Analyze(f.repo, res.Graph, nil); err != nil {
		t.Fatal(err)
	}
	return res.Graph, res.GoVersion
}

func (f *fixture) edit(t *testing.T, rel, old, new string) {
	t.Helper()
	p := filepath.Join(f.repo, filepath.FromSlash(rel))
	data, _ := os.ReadFile(p)
	s := strings.Replace(string(data), old, new, 1)
	if s == string(data) {
		t.Fatalf("%s does not contain %q", rel, old)
	}
	os.WriteFile(p, []byte(s), 0o644)
}

func (f *fixture) check(t *testing.T) *Result {
	t.Helper()
	ev, err := render.ReadEvidence(filepath.Join(f.out, render.EvidenceFileName))
	if err != nil {
		t.Fatal(err)
	}
	pages := map[string]string{}
	for _, p := range ev.Pages() {
		if data, err := os.ReadFile(filepath.Join(f.out, filepath.FromSlash(p))); err == nil {
			pages[p] = string(data)
		}
	}
	g, goVersion := f.analyze(t)
	res, err := Check(Input{Evidence: ev, Pages: pages, Graph: g, GoVersion: goVersion, HasTags: true})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func kinds(res *Result) map[Kind][]Report {
	m := map[Kind][]Report{}
	for _, r := range res.Reports {
		m[r.Kind] = append(m[r.Kind], r)
	}
	return m
}

func TestCheck_Clean(t *testing.T) {
	f := newFixture(t)
	res := f.check(t)
	// 本文中の識別子の検査だけは、存在しない Execute を報告する
	k := kinds(res)
	if len(res.Reports) != 1 || len(k[UnknownIdentifier]) != 1 || k[UnknownIdentifier][0].Detail != "Execute" {
		t.Errorf("reports = %+v", res.Reports)
	}
	if res.GoVersionNote != "" {
		t.Errorf("note = %q", res.GoVersionNote)
	}
}

func TestCheck_DeletedFunction(t *testing.T) {
	f := newFixture(t)
	f.edit(t, "core/core.go", "func (r *Runner) Run() string { return fmt.Sprint(tools.Tool()) }", "var _ = fmt.Sprint(tools.Tool())")
	// Run を使うテストも消す
	os.Remove(filepath.Join(f.repo, "core", "core_test.go"))
	os.Remove(filepath.Join(f.repo, "core", "core_ext_test.go"))
	k := kinds(f.check(t))
	// テストを消したので、テスト設計の記述も根拠が消えたものとして報告される。そのうちの一つが Runner.Run を根拠にする記述であればよい
	found := false
	for _, r := range k[MissingEvidence] {
		if strings.Contains(r.Excerpt+strings.Join(r.IDs, " "), "Runner.Run") {
			found = true
		}
	}
	if !found {
		t.Errorf("missing = %+v", k[MissingEvidence])
	}
}

func TestCheck_ChangedBody(t *testing.T) {
	f := newFixture(t)
	f.edit(t, "core/core.go", "return fmt.Sprint(tools.Tool())", "return fmt.Sprint(tools.Tool(), 1)")
	k := kinds(f.check(t))
	found := false
	for _, r := range k[Stale] {
		if strings.Contains(r.Excerpt, "Callers call") {
			found = true
		}
	}
	if !found || len(k[MissingEvidence]) != 0 {
		t.Errorf("stale = %+v", k[Stale])
	}
	if len(k[Rewritten]) != 0 || len(k[Unlisted]) != 0 {
		t.Errorf("no rewrite must be reported: %+v", k)
	}
}

func TestCheck_LineShift(t *testing.T) {
	f := newFixture(t)
	f.edit(t, "core/core.go", "// Kind is a kind.", "func added() {}\n\n// Kind is a kind.")
	res := f.check(t)
	k := kinds(res)
	if len(k[Stale]) != 0 || len(k[MissingEvidence]) != 0 {
		t.Errorf("only line shifts expected: %+v", res.Reports)
	}
	shifted := false
	for _, r := range k[LineShift] {
		if strings.Contains(r.Excerpt, "Callers call") {
			shifted = true
		}
	}
	if !shifted {
		t.Errorf("line shift of Run not reported: %+v", k[LineShift])
	}
	// 識別子の報告を除けば、行のずれだけでは失敗にしない
	res.Reports = append(k[LineShift][:0:0], k[LineShift]...)
	if res.Failed() {
		t.Error("line shifts alone must not fail")
	}
}

func TestCheck_AddedParagraph(t *testing.T) {
	f := newFixture(t)
	p := filepath.Join(f.out, "modules", "example.com", "mod", "pkg", "core", "index.md")
	data, _ := os.ReadFile(p)
	s := strings.Replace(string(data), "## 公開 API", "A note written by hand.\n\n## 公開 API", 1)
	os.WriteFile(p, []byte(s), 0o644)
	k := kinds(f.check(t))
	if len(k[Unlisted]) != 1 || k[Unlisted][0].Excerpt != "A note written by hand." || len(k[Rewritten]) != 0 {
		t.Errorf("reports = %+v", k)
	}
}

func TestCheck_RewrittenParagraph(t *testing.T) {
	f := newFixture(t)
	p := filepath.Join(f.out, "modules", "example.com", "mod", "pkg", "core", "index.md")
	data, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(data), "`Runner` has a method", "`Runner` has the method", 1)), 0o644)
	k := kinds(f.check(t))
	if len(k[Rewritten]) != 1 || len(k[Unlisted]) != 1 {
		t.Errorf("reports = %+v", k)
	}
}

func TestCheck_GoVersionAndTags(t *testing.T) {
	ev := &render.Evidence{GoVersion: "go1.27.0", Blocks: []render.EvidenceBlock{{Page: "a.md", Hash: "h", Evidence: []render.Ref{{ID: "git:tag/v1.0.0"}}}}}
	if _, err := Check(Input{Evidence: ev, Graph: graph.New(), GoVersion: "go1.27.2"}); !errors.Is(err, ErrNoTags) || !strings.Contains(err.Error(), "fetch-depth: 0") {
		t.Errorf("err = %v", err)
	}
	res, err := Check(Input{Evidence: ev, Graph: graph.New(), GoVersion: "go1.27.2", HasTags: true})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	res.WriteText(&buf)
	if !strings.HasPrefix(buf.String(), "note: the output was generated with go1.27.0 but this environment has go1.27.2") {
		t.Errorf("output = %s", buf.String())
	}
}

func TestIdentifiers(t *testing.T) {
	got := Identifiers("Use `Server.Start()` and ``a`b`` but not `go test ./...`; see [`Run`](../x.go#L3) and `Run`.")
	want := []string{"Server.Start", "a`b", "Run"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("identifiers = %q", got)
	}
	// パッケージのパターンと英字を含まないものは外し、名前、キー、パスは取り出す
	got = Identifiers("Run `./...`, `200` and `./`; see `internal/verify`, `.repowiki/config.yaml` and `Result.Failed()`.")
	want = []string{"internal/verify", ".repowiki/config.yaml", "Result.Failed"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("identifiers = %q, want %q", got, want)
	}
	// `_` で始まる名前の断片（接尾辞の _test）と空白識別子は外す
	got = Identifiers("Tests in the `_test` package, assigned to `_`, call `Run`.")
	want = []string{"Run"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("identifiers = %q, want %q", got, want)
	}
}

func TestReport_Golden(t *testing.T) {
	f := newFixture(t)
	f.edit(t, "core/core.go", "return fmt.Sprint(tools.Tool())", "return fmt.Sprint(tools.Tool(), 1)")
	res := f.check(t)
	var text, js bytes.Buffer
	res.WriteText(&text)
	if err := res.WriteJSON(&js); err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string][]byte{"report.txt": text.Bytes(), "report.json": js.Bytes()} {
		golden := filepath.Join("testdata", name)
		if *update {
			os.MkdirAll("testdata", 0o755)
			os.WriteFile(golden, got, 0o644)
		}
		want, _ := os.ReadFile(golden)
		if !bytes.Equal(got, bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))) {
			t.Errorf("%s differs from golden (run go test -update):\n%s", name, got)
		}
	}
}

func TestCheck_NotOnAnyPage(t *testing.T) {
	g := graph.New()
	g.AddNode(graph.Node{ID: "cli:repowiki generate", Kind: graph.KindCommand})
	g.AddNode(graph.Node{ID: "cli:repowiki generate --out", Kind: graph.KindFlag})
	g.AddNode(graph.Node{ID: "cli:repowiki generate --verbose", Kind: graph.KindFlag})
	g.AddNode(graph.Node{ID: "example.com/mod/export", Kind: graph.KindPackage, Data: &graph.PackageData{ImportPath: "example.com/mod/export", Name: "export"}})
	g.AddNode(graph.Node{ID: "export/a.go", Kind: graph.KindFile, Data: &graph.FileData{Path: "export/a.go"}})
	g.AddNode(graph.Node{ID: "example.com/mod/export#DebugDump", Kind: graph.KindFunction, Location: graph.Location{File: "export/a.go"},
		Data: &graph.DeclData{Package: "example.com/mod/export", Exported: true}})
	ev := &render.Evidence{Blocks: []render.EvidenceBlock{{Page: "reference/generate.md", Hash: "h",
		Evidence: []render.Ref{{ID: "cli:repowiki generate"}, {ID: "cli:repowiki generate --out"}}}}}
	res, err := Check(Input{Evidence: ev, Graph: g, HasTags: true, Excluded: []string{"example.com/mod/export#DebugDump"}})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range res.Reports {
		if r.Kind == NotOnAnyPage {
			got = append(got, r.Excerpt)
		}
	}
	t.Run("フラグを足して generate し直さずに check するとそのフラグが報告される", func(t *testing.T) {
		if !slices.Contains(got, "cli:repowiki generate --verbose") || !res.Failed() {
			t.Errorf("reports = %v", got)
		}
	})
	t.Run("excluded にある DebugDump は報告されない", func(t *testing.T) {
		if slices.Contains(got, "example.com/mod/export#DebugDump") || len(got) != 1 {
			t.Errorf("reports = %v", got)
		}
	})
	t.Run("reference のページがない出力では検査しない", func(t *testing.T) {
		ev2 := &render.Evidence{Blocks: []render.EvidenceBlock{{Page: "modules/x/index.md", Hash: "h"}}}
		res, _ := Check(Input{Evidence: ev2, Graph: g, HasTags: true})
		for _, r := range res.Reports {
			if r.Kind == NotOnAnyPage {
				t.Errorf("reports = %+v", res.Reports)
			}
		}
	})
}

func TestNames_DocSectionBody(t *testing.T) {
	g := graph.New()
	id := "docs/a.md#標準ライブラリ"
	g.AddNode(graph.Node{ID: id, Kind: graph.KindDocSection, Data: &graph.DocSectionData{File: "docs/a.md", Headings: []string{"標準ライブラリ"},
		Body: "パッケージは単独の `go.mod` を持たない。", CodeBlocks: []graph.CodeBlock{{Text: "go mod init example.com/csv"}}}})
	names := newNeighbors(g).names([]string{id})
	for _, ident := range []string{"go.mod", "example.com/csv"} {
		if !matches(ident, names) {
			t.Errorf("文書の本文に書かれた %s は根拠の近くの名前になる", ident)
		}
	}
}

func TestNames_CommandInSameFile(t *testing.T) {
	g := graph.New()
	run := "example.com/mod/cmd/tool#runCheck"
	other := "example.com/mod/cmd/tool#runHTML"
	g.AddNode(graph.Node{ID: run, Kind: graph.KindFunction, Name: "runCheck", Location: graph.Location{File: "cmd/tool/check.go", StartLine: 10}})
	g.AddNode(graph.Node{ID: other, Kind: graph.KindFunction, Name: "runHTML", Location: graph.Location{File: "cmd/tool/html.go", StartLine: 10}})
	g.AddNode(graph.Node{ID: graph.CommandID("tool check"), Kind: graph.KindCommand, Name: "tool check",
		Location: graph.Location{File: "cmd/tool/check.go", StartLine: 20}, Data: &graph.CommandData{Path: "tool check", Framework: "flag"}})
	nb := newNeighbors(g)
	t.Run("根拠と同じファイルで定義されたサブコマンドは、最後の語でも根拠の近くの名前になる", func(t *testing.T) {
		names := nb.names([]string{run})
		for _, ident := range []string{"check", "tool check"} {
			if !matches(ident, names) {
				t.Errorf("%s is not a nearby name", ident)
			}
		}
	})
	t.Run("別のファイルのサブコマンドは近くの名前にならない", func(t *testing.T) {
		if matches("check", nb.names([]string{other})) {
			t.Error("check is a nearby name of runHTML")
		}
	})
}
