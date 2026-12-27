package main

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/platform/llm"
)

const testPrompt = "Rules:\n- x\n\nPackage: p (id=p)\n\nDeclarations in the package:\n" +
	"- id=p#Run file=p/a.go signature=func Run()\n- id=p#Stop file=p/a.go signature=func Stop()\n" +
	"- id=p#t.Do file=p/a.go signature=func (t) Do()\n- id=p#Other file=p/b.go signature=func Other()\n" +
	"\nFile id=p/a.go\nfunc Run() {\n\treturn\n}\n"

func testRequest() llm.Request { return llm.Request{Prompt: testPrompt, Targets: []string{"p/a.go"}} }

func TestGrade(t *testing.T) {
	b := []llm.Block{{Target: "p/a.go", Text: "x", Evidence: []string{"p#Run"}}, {Target: "p/a.go", Text: "y", Evidence: []string{"p#Other"}}}
	for _, tc := range []struct {
		name   string
		blocks []llm.Block
		vs     []Verdict
		clean  float64
		wrong  float64
	}{
		{"all supported", b, []Verdict{{Block: 1, Verdict: supported}, {Block: 2, Verdict: supported}}, 1, 0},
		{"unsupported alone does not fail", b, []Verdict{{Block: 1, Verdict: supported}, {Block: 2, Verdict: unsupported}}, 1, 0},
		{"one contradiction", b, []Verdict{{Block: 1, Verdict: supported}, {Block: 2, Verdict: contradicted}}, 0, 1},
		{"a minor contradiction alone does not fail", b, []Verdict{{Block: 1, Verdict: supported}, {Block: 2, Verdict: minor}}, 1, 0},
		{"nothing supported", b, []Verdict{{Block: 1, Verdict: unsupported}, {Block: 2, Verdict: unsupported}}, 0, 0},
		{"empty output", nil, nil, 0, 0},
	} {
		if g := grade(testRequest(), tc.blocks, tc.vs); g["clean"] != tc.clean || g["wrong"] != tc.wrong {
			t.Errorf("%s: %v", tc.name, g)
		}
	}
	// 公開された宣言は Run と Stop だけ。非公開の型のメソッドと、別のファイルの宣言は数えない
	if g := grade(testRequest(), b, nil); g["coverage"] != 0.5 {
		t.Errorf("coverage = %v", g["coverage"])
	}
}

func TestJudgeCheck(t *testing.T) {
	req, err := judgeRequest("judge", testRequest(), []llm.Block{{Target: "p/a.go", Text: "x"}, {Target: "p/a.go", Text: "y"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(req.Prompt, "- x\n") {
		t.Error("the generator's instructions leaked into the judge prompt")
	}
	for in, ok := range map[string]bool{
		`{"verdicts":[{"block":1,"verdict":"supported"},{"block":2,"verdict":"contradicted","quote":"func Run() {\n    return"}]}`: true,
		`{"verdicts":[{"block":1,"verdict":"supported"},{"block":2,"verdict":"contradicted","quote":"return nil"}]}`:               false,
		`{"verdicts":[{"block":1,"verdict":"supported"},{"block":2,"verdict":"minor","quote":""}]}`:                                false,
		`{"verdicts":[{"block":1,"verdict":"supported"}]}`:                                                                         false,
		`{"verdicts":[{"block":1,"verdict":"supported"},{"block":1,"verdict":"supported"}]}`:                                       false,
	} {
		if err := req.Check(json.RawMessage(in)); (err == nil) != ok {
			t.Errorf("%s: %v", in, err)
		}
	}
}

// TestParseStream は、本物の claude から記録した出力を読めることを確かめる。
func TestParseStream(t *testing.T) {
	f, err := os.Open("../../../internal/platform/llm/claudecode/testdata/streams/ok-subscription.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	a, err := parseStream(f)
	want := Usage{Input: 2, Output: 485, CacheRead: 3350, CacheWrite: 665, CacheWrite1h: 665}
	if err != nil || a.Model != "claude-haiku-5-5" || a.Usage != want || a.Seconds == 0 || a.StopReason != "tool_use" || a.RawBlocks != 1 {
		t.Errorf("%+v, %v", a, err)
	}
	// 定価からの換算が、Claude Code の計算と合う
	if c, err := cost(a.Model, a.Usage); err != nil || math.Abs(c-a.ReportedCost) > 1e-6 {
		t.Errorf("cost = %v, reported %v, %v", c, a.ReportedCost, err)
	}
	if _, err := parseStream(strings.NewReader(`{"type":"system","subtype":"init","apiKeySource":"ANTHROPIC_API_KEY"}`)); err == nil {
		t.Error("an API key must be refused")
	}
}

func TestExtract(t *testing.T) {
	archive := func(name string) *bytes.Buffer {
		var buf bytes.Buffer
		w := tar.NewWriter(&buf)
		if err := w.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o644, Size: 1}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte("x")); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return &buf
	}
	root := t.TempDir()
	dir := filepath.Join(root, "src")
	if err := extract(archive("a/b.go"), dir); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "a", "b.go")); err != nil || string(b) != "x" {
		t.Errorf("a/b.go = %q, %v", b, err)
	}
	if err := extract(archive("../evil.go"), dir); err == nil {
		t.Error("a path outside the directory must be refused")
	}
	if _, err := os.Stat(filepath.Join(root, "evil.go")); !os.IsNotExist(err) {
		t.Errorf("a file was written outside the directory: %v", err)
	}
}

func TestExistingRefusesOtherPrompts(t *testing.T) {
	r := &runner{dir: t.TempDir(), model: "m", judge: "j"}
	row := Row{PromptID: "a", Model: "m", Meta: Meta{Grader: graderSHA("j"), PromptSHA: "p1"}}
	if err := r.appendLine("results.jsonl", row); err != nil {
		t.Fatal(err)
	}
	if done, err := r.existing(map[string]string{"a": "p1"}, false); err != nil || !done[key("a", 0)] {
		t.Errorf("same prompt: %v, %v", done, err)
	}
	for name, prompts := range map[string]map[string]string{"changed prompt": {"a": "p2"}, "removed case": {"b": "p1"}} {
		if done, err := r.existing(prompts, true); err == nil {
			t.Errorf("%s: want an error, got %v", name, done)
		}
	}
}
