package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheck_NoEvidence(t *testing.T) {
	repo, out := fixtureRepo(t)
	code, _, stderr := runCLI("check", repo, "--out", out)
	if code != 2 || !strings.Contains(stderr, ".evidence.json") {
		t.Errorf("exit %d: %s", code, stderr)
	}
}

func TestCheck_AfterGenerate(t *testing.T) {
	repo, out := fixtureRepo(t)
	if code, _, stderr := runCLI("generate", repo, "--out", out, "--no-llm"); code != 0 {
		t.Fatal(stderr)
	}
	code, stdout, stderr := runCLI("check", repo, "--out", out)
	if code != 0 || !strings.Contains(stdout, "no problems found") {
		t.Fatalf("exit %d: %s %s", code, stdout, stderr)
	}

	// 関数の本体を変えると、古くなった可能性があるものとして報告し、終了コード 1 で終える
	p := filepath.Join(repo, "core", "core.go")
	data, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(data), "return fmt.Sprint(tools.Tool())", "return fmt.Sprint(tools.Tool(), 2)", 1)), 0o644)
	code, stdout, _ = runCLI("check", repo, "--out", out, "--format", "json")
	var res struct {
		Reports []struct{ Kind string }
	}
	if err := json.Unmarshal([]byte(stdout), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, stdout)
	}
	if code != 1 || len(res.Reports) == 0 || res.Reports[0].Kind != "stale" {
		t.Errorf("exit %d: %s", code, stdout)
	}
}
