package golang

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// TestCheckLoaded は、Go のファイルがあるのにパッケージが一つも読み込めなかったときだけエラーにすることを確かめる。
// Windows のスマート アプリ コントロールが Go のコンパイラを止めたとき、go/packages はエラーなしで何も返さなかった（add-llm-summaries の 7.3）。
func TestCheckLoaded(t *testing.T) {
	write := func(t *testing.T, root string, files ...string) {
		t.Helper()
		for _, f := range files {
			p := filepath.Join(root, filepath.FromSlash(f))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte("package x\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}

	t.Run("Go のファイルがあり、読み込んだパッケージが一つもないときはエラーになる", func(t *testing.T) {
		dir := t.TempDir()
		write(t, dir, "go.mod", "a/a.go")
		err := checkLoaded(dir, nil, excluder{root: dir})
		if err == nil || !strings.Contains(err.Error(), "no packages were loaded") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("Go のファイルがあり、パッケージを読み込めたときはエラーにならない", func(t *testing.T) {
		dir := t.TempDir()
		write(t, dir, "go.mod", "a/a.go")
		pkgs := []*packages.Package{{ID: "m/a", GoFiles: []string{filepath.Join(dir, "a", "a.go")}}}
		if err := checkLoaded(dir, pkgs, excluder{root: dir}); err != nil {
			t.Error(err)
		}
	})
	t.Run("Go のファイルがないモジュールでは、エラーにならない", func(t *testing.T) {
		dir := t.TempDir()
		// testdata、vendor、"_" と "." で始まるディレクトリ、入れ子のモジュールの Go のファイルはパッケージにならない
		write(t, dir, "go.mod", "README.md", "testdata/x.go", "vendor/v/v.go", "_tools/t.go", ".hidden/h.go", "nested/go.mod", "nested/n.go")
		if err := checkLoaded(dir, nil, excluder{root: dir}); err != nil {
			t.Error(err)
		}
	})
}
