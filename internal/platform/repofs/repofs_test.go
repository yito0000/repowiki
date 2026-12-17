package repofs

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// symlink はリンクを作る。作れない環境（権限のない Windows など）ではテストを飛ばす。
func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symbolic links are not available: %v", err)
	}
}

func write(t *testing.T, p, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fixture はルートの中と外にファイルを置いた一時ディレクトリを作り、ルートと外のディレクトリを返す。
func fixture(t *testing.T) (root, outside string) {
	base := t.TempDir()
	root = filepath.Join(base, "repo")
	outside = filepath.Join(base, "outside")
	write(t, filepath.Join(root, "docs", "a.md"), "inside")
	write(t, filepath.Join(outside, "secret.txt"), "SECRET")
	return root, outside
}

func TestReadFile(t *testing.T) {
	root, outside := fixture(t)
	symlink(t, filepath.Join("..", "docs", "a.md"), filepath.Join(root, "rel", "a.md"))
	symlink(t, filepath.Join(root, "docs", "a.md"), filepath.Join(root, "abs", "a.md"))
	symlink(t, filepath.Join(outside, "secret.txt"), filepath.Join(root, "docs", "secret.md"))
	// ルートの中のリンクを経て外を指す二段のリンク
	symlink(t, "secret.md", filepath.Join(root, "docs", "chain.md"))
	symlink(t, outside, filepath.Join(root, "outdir"))

	for _, rel := range []string{"docs/a.md", "rel/a.md", "abs/a.md"} {
		data, err := ReadFile(root, rel)
		if err != nil || string(data) != "inside" {
			t.Errorf("ReadFile(%s) = %q, %v", rel, data, err)
		}
	}
	for _, rel := range []string{"docs/secret.md", "docs/chain.md", "outdir/secret.txt", "../outside/secret.txt", "docs/../../outside/secret.txt"} {
		data, err := ReadFile(root, rel)
		if !errors.Is(err, ErrOutside) {
			t.Errorf("ReadFile(%s) = %q, %v; want ErrOutside", rel, data, err)
		}
	}
	if _, err := ReadFile(root, filepath.Join(outside, "secret.txt")); !errors.Is(err, ErrOutside) {
		t.Errorf("an absolute path must be ErrOutside: %v", err)
	}
	if _, err := ReadFile(root, "docs/none.md"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a missing file must be ErrNotExist: %v", err)
	}
}

func TestReadFile_RootIsLink(t *testing.T) {
	root, _ := fixture(t)
	link := filepath.Join(filepath.Dir(root), "repo-link")
	symlink(t, root, link)
	data, err := ReadFile(link, "docs/a.md")
	if err != nil || string(data) != "inside" {
		t.Errorf("ReadFile through a linked root = %q, %v", data, err)
	}
}

func TestOutsideLinks(t *testing.T) {
	root, outside := fixture(t)
	symlink(t, filepath.Join(outside, "secret.txt"), filepath.Join(root, "docs", "secret.md"))
	symlink(t, outside, filepath.Join(root, "outdir"))
	symlink(t, filepath.Join("..", "docs", "a.md"), filepath.Join(root, "rel", "a.md"))
	symlink(t, filepath.Join(outside, "missing"), filepath.Join(root, "dangling"))
	// .git と skip の下は見ない
	symlink(t, filepath.Join(outside, "secret.txt"), filepath.Join(root, ".git", "x"))
	symlink(t, filepath.Join(outside, "secret.txt"), filepath.Join(root, "wiki", "x"))

	got, err := OutsideLinks(root, []string{"wiki"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"docs/secret.md", "outdir"}
	if !slices.Equal(got, want) {
		t.Errorf("OutsideLinks = %v, want %v", got, want)
	}
	got, err = OutsideLinks(root, []string{filepath.Join(root, "wiki")})
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("OutsideLinks with an absolute skip = %v, %v", got, err)
	}
}
