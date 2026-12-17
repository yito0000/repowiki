package designdoc

import (
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/output/render/block"
)

func pageText(p *Page) string {
	var sb strings.Builder
	for _, b := range p.Blocks {
		sb.WriteString(b.Text)
		sb.WriteString(strings.Join(b.Cells, " | "))
		sb.WriteString("\n")
	}
	return sb.String()
}

func addModule(g *graph.Graph, path string) {
	g.AddNode(graph.Node{ID: graph.ModuleID(path), Kind: graph.KindModule, Name: path, Data: &graph.ModuleData{Path: path, Dir: "."}})
}

func addWorkflow(g *graph.Graph, rel string, triggers []graph.Trigger, jobs ...*graph.JobData) {
	g.AddNode(graph.Node{ID: rel, Kind: graph.KindWorkflow, Name: rel, Location: graph.Location{File: rel}, Data: &graph.WorkflowData{System: "github-actions", Path: rel, Triggers: triggers}})
	for _, jd := range jobs {
		jd.Workflow = rel
		id := graph.JobID(rel, jd.Key)
		g.AddNode(graph.Node{ID: id, Kind: graph.KindJob, Name: jd.Key, Location: graph.Location{File: rel}, Data: jd})
		g.AddEdge(graph.Edge{From: rel, To: id, Kind: graph.EdgeContains})
	}
}

func addStep(g *graph.Graph, rel, job string, i int, sd *graph.StepData) string {
	sd.Job, sd.Index = graph.JobID(rel, job), i
	id := graph.StepID(rel, job, i)
	g.AddNode(graph.Node{ID: id, Kind: graph.KindStep, Location: graph.Location{File: rel}, Data: sd})
	g.AddEdge(graph.Edge{From: sd.Job, To: id, Kind: graph.EdgeContains})
	return id
}

func addSection(g *graph.Graph, file string, headings []string, body string) {
	g.AddNode(graph.Node{ID: graph.DocSectionID(file, headings), Kind: graph.KindDocSection, Name: headings[len(headings)-1], Location: graph.Location{File: file, StartLine: 1},
		Data: &graph.DocSectionData{File: file, Headings: headings, Level: len(headings), Body: body}})
}

func TestRelease_NoEvidence(t *testing.T) {
	g := graph.New()
	addModule(g, "example.com/mod")
	addSection(g, "README.md", []string{"mod"}, "使い方を書く。")
	if p := Release(g, nopLinks{}); p != nil {
		t.Errorf("page must not be built: %s", pageText(p))
	}
}

func TestRelease_DeployOnMain(t *testing.T) {
	g := graph.New()
	addModule(g, "example.com/mod")
	addWorkflow(g, ".github/workflows/deploy.yml", []graph.Trigger{{Event: "push", Branches: []string{"main"}}}, &graph.JobData{Key: "deploy", Environment: "production"})
	p := Release(g, nopLinks{})
	if p == nil {
		t.Fatal("page must be built")
	}
	text := pageText(p)
	if !strings.Contains(text, "`push` | `main` | `deploy`（`production`）") {
		t.Errorf("the branch of the deploy workflow must be a fact:\n%s", text)
	}
	for _, name := range branchStrategyNames {
		if strings.Contains(text, name) {
			t.Errorf("%q must not appear without a document:\n%s", name, text)
		}
	}
	for _, b := range p.Blocks {
		if b.Basis != "" && b.Basis != block.Fact {
			t.Errorf("all blocks must be facts: %+v", b)
		}
	}
}

func TestRelease_BranchStrategyDocument(t *testing.T) {
	g := graph.New()
	addModule(g, "example.com/mod")
	addWorkflow(g, ".github/workflows/ci.yml", []graph.Trigger{{Event: "push", Branches: []string{"main"}}})
	addSection(g, "CONTRIBUTING.md", []string{"開発の流れ"}, "GitHub Flow で運用する。")
	addSection(g, "internal/notes.md", []string{"メモ"}, "Git Flow も検討した。")
	text := pageText(Release(g, nopLinks{}))
	if !strings.Contains(text, "`CONTRIBUTING.md` の[「開発の流れ」](CONTRIBUTING.md)の節がブランチ戦略の名前（GitHub Flow）に触れている") {
		t.Errorf("the section must be cited:\n%s", text)
	}
	if strings.Contains(text, "Git Flow") {
		t.Errorf("a document outside README, CONTRIBUTING, and docs/ must not be cited:\n%s", text)
	}
}

func TestRelease_GoReleaserOnTag(t *testing.T) {
	g := graph.New()
	addModule(g, "example.com/mod")
	wf := ".github/workflows/release.yml"
	addWorkflow(g, wf, []graph.Trigger{{Event: "push", Tags: []string{"v*"}}}, &graph.JobData{Key: "goreleaser"})
	step := addStep(g, wf, "goreleaser", 0, &graph.StepData{Uses: "goreleaser/goreleaser-action", Version: "v6"})
	g.AddNode(graph.Node{ID: graph.ReleaseTargetID(".goreleaser.yaml"), Kind: graph.KindReleaseTarget, Location: graph.Location{File: ".goreleaser.yaml"},
		Data: &graph.ReleaseTargetData{File: ".goreleaser.yaml", Tool: "goreleaser", Destinations: []graph.ReleaseDestination{{Kind: "brew", Target: "o/homebrew-tap"}}}})
	g.AddEdge(graph.Edge{From: step, To: graph.ReleaseTargetID(".goreleaser.yaml"), Kind: graph.EdgeInvokes})
	text := pageText(Release(g, nopLinks{}))
	if !strings.Contains(text, "`push` のタグ `v*` | ジョブ `goreleaser` の `goreleaser/goreleaser-action`") {
		t.Errorf("the tag workflow must be listed:\n%s", text)
	}
	if !strings.Contains(text, "配布先：Homebrew `o/homebrew-tap`") {
		t.Errorf("the destination must be listed:\n%s", text)
	}
}

func TestRelease_Versioning(t *testing.T) {
	g := graph.New()
	addModule(g, "example.com/mod/v2")
	for _, tag := range []string{"v2.0.0", "v2.1.0", "nightly"} {
		g.AddNode(graph.Node{ID: graph.TagID(tag), Kind: graph.KindTag, Name: tag, Data: &graph.TagData{Name: tag, Commit: "c"}})
	}
	text := pageText(Release(g, nopLinks{}))
	if !strings.Contains(text, "タグは 3 件あり、そのうち 2 件が `v1.2.3` の形（semver）である。新しい順に `v2.1.0`、`v2.0.0`、`nightly`") {
		t.Errorf("tags:\n%s", text)
	}
	if !strings.Contains(text, "`example.com/mod/v2` のパスはメジャーバージョンの `/v2` で終わる") {
		t.Errorf("major version path:\n%s", text)
	}
}

func TestRelease_TagForms(t *testing.T) {
	for _, c := range []struct {
		name          string
		tags          []string
		want, notWant []string
	}{
		{"成果物の名前の接頭辞", []string{"app/1.0.0", "worker/1.0.0", "app/1.1.0-RC.1", "v0.1.0"},
			[]string{"タグは 4 件あり、そのうち 1 件が `v1.2.3` の形（semver）である。ほかに、接頭辞付きの形が 3 件ある。接頭辞のないタグは、新しい順に `v0.1.0`。",
				"`app` | 2 | `app/1.1.0-RC.1` | \n", "`worker` | 1 | `worker/1.0.0` | \n"}, nil},
		{"v のないタグと省略した版", []string{"v1.0.0", "1.1.0", "v1", "nightly"},
			[]string{"そのうち 1 件が `v1.2.3`", "`v` のない `1.2.3` の形が 1 件、そのほかが 2 件ある。"}, []string{"接頭辞"}},
		{"プレリリースとビルドの情報", []string{"v1.0.0+build", "v1.0.0-rc.1"}, []string{"タグは 2 件あり、そのうち 2 件が"}, []string{"ほかに"}},
		{"モジュールのタグ", []string{"tools/v1.2.0", "a/b/v1.0.0"},
			[]string{"`tools` | 1 | `tools/v1.2.0` | `example.com/mod/tools`", "`a/b` | 1 | `a/b/v1.0.0` | \n"}, []string{"新しい順"}},
		{"モジュールのディレクトリに v のないタグ", []string{"tools/1.2.0"}, []string{"`tools` | 1 | `tools/1.2.0` | \n"}, nil},
		{"版でないタグ", []string{"release/summer", "v1.0.0"}, []string{"そのうち 1 件が", "`release/summer`"}, []string{"接頭辞", "ほかに"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := graph.New()
			addModule(g, "example.com/mod")
			g.AddNode(graph.Node{ID: graph.ModuleID("example.com/mod/tools"), Kind: graph.KindModule, Name: "example.com/mod/tools", Data: &graph.ModuleData{Path: "example.com/mod/tools", Dir: "tools"}})
			for _, tag := range c.tags {
				g.AddNode(graph.Node{ID: graph.TagID(tag), Kind: graph.KindTag, Name: tag, Data: &graph.TagData{Name: tag, Commit: "c"}})
			}
			text := pageText(Release(g, nopLinks{}))
			for _, w := range c.want {
				if !strings.Contains(text, w) {
					t.Errorf("missing %q:\n%s", w, text)
				}
			}
			for _, w := range c.notWant {
				if strings.Contains(text, w) {
					t.Errorf("unexpected %q:\n%s", w, text)
				}
			}
		})
	}
}

func TestRelease_NoTags(t *testing.T) {
	g := graph.New()
	addModule(g, "example.com/mod")
	addWorkflow(g, ".github/workflows/ci.yml", []graph.Trigger{{Event: "push", Branches: []string{"main"}}})
	text := pageText(Release(g, nopLinks{}))
	if !strings.Contains(text, "クローンにタグが一つもないため、タグの形式を判定できなかった") {
		t.Errorf("no tags must be stated:\n%s", text)
	}
}

func TestContainsWord(t *testing.T) {
	for _, c := range []struct {
		text, w string
		want    bool
	}{
		{"このリポジトリ自身（build-and-release 5.1〜5.3）", "release", false},
		{"pre-release builds", "release", false},
		{"releasing the module", "release", false},
		{"how to release", "release", true},
		{"release: tag the commit", "release", true},
		{"リリースの手順", "リリース", true},
		{"we follow github flow.", "github flow", true},
	} {
		if got := containsWord(c.text, c.w); got != c.want {
			t.Errorf("containsWord(%q, %q) = %v, want %v", c.text, c.w, got, c.want)
		}
	}
}
