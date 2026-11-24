package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun_HTMLAfterGenerate(t *testing.T) {
	repo, out := fixtureRepo(t)
	if code, _, stderr := runCLI("generate", repo, "--out", out, "--no-llm"); code != 0 {
		t.Fatal(stderr)
	}
	before := snapshot(t, out)
	dest := filepath.Join(repo, "site")
	code, stdout, stderr := runCLI("html", repo, "--out", out, "--dest", dest)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.Contains(stdout, "wrote") {
		t.Errorf("stdout = %s", stdout)
	}
	for _, p := range []string{"index.html", "design/architecture.html", "assets/viewer.js", ".repowiki-html"} {
		if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(p))); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
	// wiki/ のファイルは変わらない
	after := snapshot(t, out)
	if len(after) != len(before) {
		t.Fatalf("wiki files changed: %d -> %d", len(before), len(after))
	}
	for k, v := range before {
		if after[k] != v {
			t.Errorf("%s changed", k)
		}
	}
	if stderr != "" {
		t.Errorf("a fresh wiki must not be reported: %s", stderr)
	}

	// 手で段落を足したページは、そのページのパスと 1 件が出て、終了コードは 0
	page := filepath.Join(out, "modules", "example.com", "mod", "pkg", "core", "index.md")
	md, _ := os.ReadFile(page)
	os.WriteFile(page, append(md, []byte("\nA hand-written paragraph.\n")...), 0o644)
	code, _, stderr = runCLI("html", repo, "--out", out, "--dest", dest)
	if code != 0 || !strings.Contains(stderr, "modules/example.com/mod/pkg/core/index.md: 1 blocks not in .evidence.json") {
		t.Errorf("exit %d, stderr = %s", code, stderr)
	}
}

func TestRun_HTMLUsage(t *testing.T) {
	repo, out := fixtureRepo(t)
	// --dest がないと終了コード 2 で使い方が出る
	if code, _, stderr := runCLI("html", repo, "--out", out); code != 2 || !strings.Contains(stderr, "usage: repowiki html") {
		t.Errorf("exit %d, stderr = %s", code, stderr)
	}
	// .evidence.json のない --out では終了コード 1 で generate を求める
	empty := t.TempDir()
	if code, _, stderr := runCLI("html", repo, "--out", empty, "--dest", filepath.Join(repo, "site")); code != 1 || !strings.Contains(stderr, "run repowiki generate first") {
		t.Errorf("exit %d, stderr = %s", code, stderr)
	}
	// http:// か https:// で始まらない --source-url は終了コード 2
	if code, _, stderr := runCLI("html", repo, "--out", out, "--dest", filepath.Join(repo, "site"), "--source-url", "github.com/o/r"); code != 2 || !strings.Contains(stderr, "must start with http:// or https://") {
		t.Errorf("exit %d, stderr = %s", code, stderr)
	}
	// 引数なしの実行で、サブコマンドの一覧に html が載る
	if code, _, stderr := runCLI(); code != 2 || !strings.Contains(stderr, "html ") || !strings.Contains(stderr, "generate") || !strings.Contains(stderr, "check") {
		t.Errorf("exit %d, stderr = %s", code, stderr)
	}
	// 目印のない、ファイルを含む出力先には書かず、終了コード 1
	if code, _, stderr := runCLI("generate", repo, "--out", out, "--no-llm"); code != 0 {
		t.Fatal(stderr)
	}
	other := t.TempDir()
	os.WriteFile(filepath.Join(other, "keep.txt"), []byte("x"), 0o644)
	if code, _, stderr := runCLI("html", repo, "--out", out, "--dest", other); code != 1 || !strings.Contains(stderr, ".repowiki-html") {
		t.Errorf("exit %d, stderr = %s", code, stderr)
	}
}
