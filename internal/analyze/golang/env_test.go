package golang

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func gorootWith(t *testing.T, version string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "VERSION"), []byte(version), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestCheckGOROOT(t *testing.T) {
	t.Run("版が違えば、一行のエラーで直し方を示す", func(t *testing.T) {
		root := gorootWith(t, "go1.26.10\ntime 2026-10-01T00:00:00Z\n")
		err := checkGOROOT(root, "go1.27.0")
		if err == nil {
			t.Fatal("want an error")
		}
		for _, w := range []string{root, "go1.26.10", "go1.27.0", "unset GOROOT", "$GOROOT/bin"} {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("missing %q: %v", w, err)
			}
		}
		if strings.Contains(err.Error(), "\n") {
			t.Errorf("the error must be one line: %q", err)
		}
	})
	for name, c := range map[string]struct{ goroot, version string }{
		"版が同じ":                {gorootWith(t, "go1.27.0\ntime 2026-10-01T00:00:00Z\n"), "go1.27.0"},
		"改行が CRLF":            {gorootWith(t, "go1.27.0\r\ntime x\r\n"), "go1.27.0"},
		"実験の指定が続く":            {gorootWith(t, "go1.27.0\n"), "go1.27.0 X:jsonv2"},
		"GOROOT が空":           {"", "go1.27.0"},
		"VERSION がない":         {t.TempDir(), "go1.27.0"},
		"VERSION が go の版ではない": {gorootWith(t, "devel +abc\n"), "go1.27.0"},
	} {
		t.Run(name, func(t *testing.T) {
			if err := checkGOROOT(c.goroot, c.version); err != nil {
				t.Error(err)
			}
		})
	}
}

// TestAnalyze_GOROOTMismatch は、読み込みを始める前に止まることを確かめる。
// go コマンドが GOROOT として受け付けるように、pkg/tool と bin を持つ形だけの GOROOT を作る。
func TestAnalyze_GOROOTMismatch(t *testing.T) {
	root := gorootWith(t, "go1.20.1\n")
	for _, d := range []string{"bin", "src", filepath.Join("pkg", "tool", runtime.GOOS+"_"+runtime.GOARCH)} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOROOT", root)
	_, err := Analyze(context.Background(), Options{RepoRoot: filepath.Join("testdata", "simple")})
	if err == nil || !strings.Contains(err.Error(), "go1.20.1") || !strings.Contains(err.Error(), "unset GOROOT") {
		t.Fatalf("want a GOROOT mismatch error, got %v", err)
	}
}
