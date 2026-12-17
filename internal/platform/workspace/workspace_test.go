package workspace

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestWrite_CreatesDirAndRoundTrips(t *testing.T) {
	repo := t.TempDir()
	if err := Write(repo, Pages, []byte("files: []\n")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(repo, ".repowiki", "pages.yaml"))
	if err != nil || string(got) != "files: []\n" {
		t.Errorf("pages.yaml = %q, %v", got, err)
	}
	if got, err := Read(repo, Pages); err != nil || string(got) != "files: []\n" {
		t.Errorf("Read = %q, %v", got, err)
	}
}

func TestRead_Missing(t *testing.T) {
	if _, err := Read(t.TempDir(), Config); !os.IsNotExist(err) {
		t.Errorf("err = %v, want not exist", err)
	}
}

func TestEnsureGitignore_Keeps(t *testing.T) {
	repo := t.TempDir()
	os.MkdirAll(filepath.Join(repo, ".repowiki"), 0o755)
	os.WriteFile(filepath.Join(repo, ".repowiki", ".gitignore"), []byte("local.yaml"), 0o644)
	EnsureGitignore(repo)
	EnsureGitignore(repo)
	gi, _ := os.ReadFile(filepath.Join(repo, ".repowiki", ".gitignore"))
	if string(gi) != "local.yaml\ncache/\n" {
		t.Errorf(".gitignore = %q", gi)
	}
}

// TestOnlyWorkspaceNamesItsFiles は、.repowiki/ の下のパスを書いた文字列が、このパッケージの外のコードにないことを確かめる。
// 読み書きする場所を足すときは、ここに File を足して使う。利用者に見せる文の中のパス（空白を含む文字列）は数えない。
func TestOnlyWorkspaceNamesItsFiles(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	self := filepath.Join(root, "internal", "platform", "workspace")
	var found []string
	for _, top := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "testdata" || p == self {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			f, err := parser.ParseFile(token.NewFileSet(), p, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(f, func(n ast.Node) bool {
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				s, _ := strconv.Unquote(lit.Value)
				s = strings.TrimPrefix(s, "./")
				if !strings.ContainsAny(s, " \t\n") && (s == Dir || strings.HasPrefix(s, Dir+"/")) {
					found = append(found, filepath.ToSlash(p)+": "+lit.Value)
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range found {
		t.Errorf(".repowiki/ の下のパスは workspace の File を使う: %s", f)
	}
}
