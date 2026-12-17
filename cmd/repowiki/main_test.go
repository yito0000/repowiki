package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

func runCLI(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(context.Background(), args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestRun_UsageErrors(t *testing.T) {
	cases := []struct {
		name   string
		args   []string
		stderr string
	}{
		{"no args", nil, "usage"},
		{"unknown command", []string{"genrate", "./repo"}, "generate"},
		{"missing out", []string{"generate", "."}, "--out"},
		{"missing repository", []string{"generate", "--out", "wiki"}, "usage"},
		{"invalid pkgsite", []string{"generate", ".", "--out", "wiki", "--pkgsite=sometimes"}, "auto, always, never"},
		{"invalid goos", []string{"generate", ".", "--out", "wiki", "--goos", "plan10"}, "accepted values"},
		{"unknown flag", []string{"generate", ".", "--out", "wiki", "--bogus"}, "bogus"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _, stderr := runCLI(tc.args...)
			if code != 2 {
				t.Errorf("exit code = %d, want 2", code)
			}
			if !strings.Contains(stderr, tc.stderr) {
				t.Errorf("stderr %q does not contain %q", stderr, tc.stderr)
			}
		})
	}
}

func TestRun_Version(t *testing.T) {
	for _, arg := range []string{"version", "--version"} {
		code, stdout, _ := runCLI(arg)
		if code != 0 || strings.TrimSpace(stdout) != "repowiki "+version {
			t.Errorf("%s: code = %d, stdout = %q", arg, code, stdout)
		}
	}
}

func TestBuildVersion(t *testing.T) {
	for in, want := range map[string]string{"v1.0.0": "v1.0.0", "(devel)": "devel", "": "devel"} {
		if got := buildVersion(&debug.BuildInfo{Main: debug.Module{Version: in}}); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
	if got := buildVersion(nil); got != "devel" {
		t.Errorf("nil: got %q", got)
	}
}

func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRun_GenerateTwice(t *testing.T) {
	repo := t.TempDir()
	copyDir(t, filepath.Join("..", "..", "internal", "output", "render", "testdata", "repo"), repo)
	out := filepath.Join(repo, "wiki")

	code, _, stderr := runCLI("generate", repo, "--out", out, "--no-llm")
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr)
	}
	first := snapshot(t, out)
	if _, ok := first[".evidence.json"]; !ok {
		t.Fatal(".evidence.json not written")
	}
	if _, ok := first["modules/example.com/mod/pkg/index.md"]; !ok {
		t.Fatalf("root package page not written: %v", keys(first))
	}
	if _, ok := first["modules/example.com/mod/pkg/core_test/index.md"]; ok {
		t.Error("external test package must not have a page")
	}

	// 二回目：出力先を解析から外すので、差分は出ない
	code, _, stderr = runCLI("generate", repo, "--out", out, "--no-llm")
	if code != 0 {
		t.Fatalf("second run exit code = %d, stderr = %s", code, stderr)
	}
	second := snapshot(t, out)
	if len(first) != len(second) {
		t.Fatalf("file count changed: %v vs %v", keys(first), keys(second))
	}
	for k, v := range first {
		if second[k] != v {
			t.Errorf("%s changed on the second run", k)
		}
	}
}

func TestRun_ConfigAndFlagPriority(t *testing.T) {
	repo := t.TempDir()
	copyDir(t, filepath.Join("..", "..", "internal", "output", "render", "testdata", "repo"), repo)
	os.MkdirAll(filepath.Join(repo, ".repowiki"), 0o755)
	os.WriteFile(filepath.Join(repo, ".repowiki", "config.yaml"), []byte("goos: windows\ngoarc: arm64\n"), 0o644)
	t.Setenv("GOOS", "darwin")

	out := filepath.Join(repo, "wiki")
	code, _, stderr := runCLI("generate", repo, "--out", out, "--no-llm")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if !strings.Contains(stderr, `"goarc"`) {
		t.Errorf("unknown key must be warned: %s", stderr)
	}
	page := snapshot(t, out)["modules/example.com/mod/pkg/core/index.md"]
	if !strings.Contains(page, "windows/amd64") {
		t.Errorf("config goos must be used:\n%s", page)
	}

	code, _, stderr = runCLI("generate", repo, "--out", out, "--no-llm", "--goos", "darwin")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	page = snapshot(t, out)["modules/example.com/mod/pkg/core/index.md"]
	if !strings.Contains(page, "darwin/amd64") {
		t.Errorf("command line goos must win:\n%s", page)
	}
}

func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	m := map[string]string{}
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			rel, _ := filepath.Rel(dir, path)
			data, _ := os.ReadFile(path)
			m[filepath.ToSlash(rel)] = string(data)
		}
		return nil
	})
	return m
}

func keys(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestRun_GoReleaserTargetWarning(t *testing.T) {
	cases := []struct {
		name  string
		goos  string
		warns bool
	}{
		{"windows only", "[windows]", true},
		{"includes linux", "[linux, windows]", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			copyDir(t, filepath.Join("..", "..", "internal", "output", "render", "testdata", "repo"), repo)
			os.WriteFile(filepath.Join(repo, ".goreleaser.yaml"), []byte("builds:\n  - goos: "+tc.goos+"\n    goarch: [amd64]\n"), 0o644)
			code, _, stderr := runCLI("generate", repo, "--out", filepath.Join(repo, "wiki"), "--no-llm")
			if code != 0 {
				t.Fatalf("exit %d: %s", code, stderr)
			}
			got := strings.Contains(stderr, "GOOS=linux") && strings.Contains(stderr, "one of: windows")
			if got != tc.warns {
				t.Errorf("warned = %v, want %v; stderr:\n%s", got, tc.warns, stderr)
			}
		})
	}
}

// outsideLinkRepo は、CHANGELOG.md がリポジトリの外の SECRET-TOKEN を含むファイルを指すリポジトリを作る。
// CHANGELOG の見出しはリリースのページにそのまま載るので、読んでしまえば wiki に現れる。
// シンボリックリンクを作れない環境ではテストを飛ばす。リポジトリとリンク先のパスを返す。
func outsideLinkRepo(t *testing.T) (repo, secret string) {
	t.Helper()
	base := t.TempDir()
	repo = filepath.Join(base, "repo")
	copyDir(t, filepath.Join("..", "..", "internal", "output", "render", "testdata", "repo"), repo)
	secret = filepath.Join(base, "outside", "credentials")
	os.MkdirAll(filepath.Dir(secret), 0o755)
	os.WriteFile(secret, []byte("# Changelog\n\n## SECRET-TOKEN\n\n- SECRET-TOKEN\n"), 0o644)
	if err := os.Symlink(secret, filepath.Join(repo, "CHANGELOG.md")); err != nil {
		t.Skipf("symbolic links are not available: %v", err)
	}
	return repo, secret
}

func TestRun_OutsideSymlink(t *testing.T) {
	repo, secret := outsideLinkRepo(t)
	out := filepath.Join(repo, "wiki")
	code, _, stderr := runCLI("generate", repo, "--out", out, "--no-llm")
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr)
	}
	for p, content := range snapshot(t, out) {
		if strings.Contains(content, "SECRET-TOKEN") {
			t.Errorf("%s contains the content of the file outside the repository", p)
		}
	}
	if !strings.Contains(stderr, "CHANGELOG.md") {
		t.Errorf("stderr does not warn about CHANGELOG.md: %s", stderr)
	}
	if strings.Contains(stderr, secret) || strings.Contains(stderr, filepath.ToSlash(secret)) || strings.Contains(stderr, "credentials") {
		t.Errorf("stderr must not contain the link target: %s", stderr)
	}
}

func TestRun_ConfigGenerateSettings(t *testing.T) {
	repo := t.TempDir()
	copyDir(t, filepath.Join("..", "..", "internal", "output", "render", "testdata", "repo"), repo)
	os.MkdirAll(filepath.Join(repo, ".repowiki"), 0o755)
	cfgPath := filepath.Join(repo, ".repowiki", "config.yaml")
	os.WriteFile(cfgPath, []byte("callgraph: cha\n"), 0o644)
	out := filepath.Join(repo, "wiki")

	// フラグがなければ設定ファイルの値を使う
	code, stdout, stderr := runCLI("generate", repo, "--out", out, "--no-llm")
	if code != 0 || !strings.Contains(stdout, "call graph built with CHA") {
		t.Fatalf("exit %d: stdout = %s, stderr = %s", code, stdout, stderr)
	}
	// フラグを指定すれば、設定ファイルより優先する
	code, stdout, stderr = runCLI("generate", repo, "--out", out, "--no-llm", "--callgraph", "vta")
	if code != 0 || strings.Contains(stdout, "call graph built with CHA") {
		t.Fatalf("exit %d: stdout = %s, stderr = %s", code, stdout, stderr)
	}
	// 設定ファイルの不正な値は、フラグの不正な値と同じく終了コード 2
	os.WriteFile(cfgPath, []byte("usage_limit: 150\n"), 0o644)
	code, _, stderr = runCLI("generate", repo, "--out", out, "--no-llm")
	if code != 2 || !strings.Contains(stderr, "usage_limit") {
		t.Errorf("exit %d: %s", code, stderr)
	}
}
