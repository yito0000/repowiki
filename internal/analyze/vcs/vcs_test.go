package vcs

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func newRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644)
	gitRun(t, dir, "add", ".")
	gitRun(t, dir, "commit", "-q", "-m", "first")
	return dir
}

func analyze(t *testing.T, dir string) (*graph.Graph, Result, []string) {
	t.Helper()
	g := graph.New()
	var warns []string
	res, err := Analyze(context.Background(), dir, g, func(s string) { warns = append(warns, s) })
	if err != nil {
		t.Fatal(err)
	}
	return g, res, warns
}

func TestAnalyze_TagMoved(t *testing.T) {
	dir := newRepo(t)
	gitRun(t, dir, "tag", "-a", "v1.2.0", "-m", "release")
	g, res, _ := analyze(t, dir)
	n, ok := g.Node("git:tag/v1.2.0")
	if !ok || res.Tags != 1 || res.NoTags() {
		t.Fatalf("tag node = %v, result = %+v", ok, res)
	}
	before := graph.ContentHash(n)

	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("b"), 0o644)
	gitRun(t, dir, "commit", "-q", "-am", "second")
	gitRun(t, dir, "tag", "-f", "-a", "v1.2.0", "-m", "release")
	g, _, _ = analyze(t, dir)
	n, _ = g.Node("git:tag/v1.2.0")
	if graph.ContentHash(n) == before {
		t.Error("moving the tag must change the content hash")
	}
	if d, _ := graph.Data[*graph.TagData](n); len(d.Commit) != 40 {
		t.Errorf("annotated tag must point to the commit: %+v", d)
	}
}

func TestAnalyze_NoTags(t *testing.T) {
	dir := newRepo(t)
	g, res, warns := analyze(t, dir)
	if len(g.NodesOfKind(graph.KindTag)) != 0 || !res.NoTags() || len(warns) != 0 {
		t.Errorf("result = %+v, warnings = %v", res, warns)
	}
}

func TestAnalyze_NotRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	g, res, warns := analyze(t, dir)
	if len(g.Nodes()) != 0 || res.Repository || len(warns) != 1 || !strings.Contains(warns[0], "not a git repository") {
		t.Errorf("result = %+v, warnings = %v", res, warns)
	}
}
