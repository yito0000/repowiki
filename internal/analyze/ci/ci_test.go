package ci

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func analyze(t *testing.T, dir string) (*graph.Graph, []string) {
	t.Helper()
	g := graph.New()
	var warns []string
	if err := Analyze(filepath.Join("testdata", dir), g, func(s string) { warns = append(warns, s) }); err != nil {
		t.Fatal(err)
	}
	return g, warns
}

func TestAnalyze_Nodes(t *testing.T) {
	g, _ := analyze(t, "basic")
	var got []string
	for _, n := range g.Nodes() {
		got = append(got, string(n.Kind)+" "+n.ID)
	}
	want := []string{
		"workflow .github/workflows/ci.yml",
		"job .github/workflows/ci.yml#jobs.release",
		"step .github/workflows/ci.yml#jobs.release.steps.0",
		"job .github/workflows/ci.yml#jobs.test",
		"step .github/workflows/ci.yml#jobs.test.steps.0",
		"step .github/workflows/ci.yml#jobs.test.steps.1",
		"step .github/workflows/ci.yml#jobs.test.steps.2",
		"workflow .github/workflows/nightly.yaml",
		"job .github/workflows/nightly.yaml#jobs.bench",
		"step .github/workflows/nightly.yaml#jobs.bench.steps.0",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("nodes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	var contains []string
	for _, e := range g.Outgoing(".github/workflows/ci.yml", graph.EdgeContains) {
		contains = append(contains, e.To)
	}
	if !reflect.DeepEqual(contains, []string{".github/workflows/ci.yml#jobs.release", ".github/workflows/ci.yml#jobs.test"}) {
		t.Errorf("contains = %v", contains)
	}
	if n := len(g.Outgoing(".github/workflows/ci.yml#jobs.test", graph.EdgeContains)); n != 3 {
		t.Errorf("test job steps = %d", n)
	}
}

func TestAnalyze_Needs(t *testing.T) {
	g, warns := analyze(t, "basic")
	needs := g.Outgoing(".github/workflows/ci.yml#jobs.release", graph.EdgeNeeds)
	if len(needs) != 1 || needs[0].To != ".github/workflows/ci.yml#jobs.test" {
		t.Errorf("needs = %+v", needs)
	}
	if len(warns) != 1 || !strings.Contains(warns[0], `needs unknown job "missing"`) || !strings.Contains(warns[0], "ci.yml:16") {
		t.Errorf("warnings = %v", warns)
	}
}

func TestAnalyze_Triggers(t *testing.T) {
	g, _ := analyze(t, "basic")
	n, _ := g.Node(".github/workflows/ci.yml")
	wd, _ := graph.Data[*graph.WorkflowData](n)
	want := []graph.Trigger{
		{Event: "pull_request"},
		{Event: "push", Branches: []string{"main"}, Tags: []string{"v*"}, PathsIgnore: []string{"docs/**"}},
	}
	if wd.Name != "CI" || !reflect.DeepEqual(wd.Triggers, want) {
		t.Errorf("workflow = %+v", wd)
	}
	n, _ = g.Node(".github/workflows/nightly.yaml")
	wd, _ = graph.Data[*graph.WorkflowData](n)
	want = []graph.Trigger{{Event: "schedule", Schedules: []string{"0 3 * * *"}}, {Event: "workflow_dispatch"}}
	if n.Name != "nightly.yaml" || !reflect.DeepEqual(wd.Triggers, want) {
		t.Errorf("nightly = %q %+v", n.Name, wd.Triggers)
	}
}

func TestAnalyze_Steps(t *testing.T) {
	g, _ := analyze(t, "basic")
	step := func(id string) *graph.StepData {
		n, ok := g.Node(id)
		if !ok {
			t.Fatalf("no node %s", id)
		}
		d, _ := graph.Data[*graph.StepData](n)
		return d
	}
	if d := step(".github/workflows/ci.yml#jobs.test.steps.1"); d.Uses != "actions/setup-go" || d.Version != "v5" || d.Name != "Set up Go" {
		t.Errorf("setup-go = %+v", d)
	}
	if d := step(".github/workflows/ci.yml#jobs.release.steps.0"); d.Run != "make release\necho done" || d.Uses != "" {
		t.Errorf("run = %+v", d)
	}
	n, _ := g.Node(".github/workflows/ci.yml#jobs.release")
	jd, _ := graph.Data[*graph.JobData](n)
	if jd.Environment != "production" || jd.RunsOn != "ubuntu-latest" {
		t.Errorf("job = %+v", jd)
	}
	if n.Location.StartLine != 16 || n.Location.EndLine != 23 {
		t.Errorf("job location = %+v", n.Location)
	}
}

func TestAnalyze_Broken(t *testing.T) {
	g, warns := analyze(t, "broken")
	if len(warns) != 1 || !strings.Contains(warns[0], "broken.yml") {
		t.Errorf("warnings = %v", warns)
	}
	if _, ok := g.Node(".github/workflows/ok.yml"); !ok {
		t.Error("the readable workflow must be in the graph")
	}
	if _, ok := g.Node(".github/workflows/broken.yml"); ok {
		t.Error("the broken workflow must not be in the graph")
	}
}

func TestAnalyze_NoCI(t *testing.T) {
	g, warns := analyze(t, "none")
	if len(g.Nodes()) != 0 || len(warns) != 0 {
		t.Errorf("nodes = %d, warnings = %v", len(g.Nodes()), warns)
	}
}
