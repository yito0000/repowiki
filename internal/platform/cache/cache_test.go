package cache

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/platform/llm"
)

func TestKey_Boundaries(t *testing.T) {
	if Key("ab", "c") == Key("a", "bc") {
		t.Error("part boundaries must change the key")
	}
	if Key("a", "b") != Key("a", "b") {
		t.Error("key must be deterministic")
	}
}

func TestStore_PutGet(t *testing.T) {
	root := filepath.Join(t.TempDir(), ".repowiki")
	s := &Store{Root: root}
	k := Key("x")
	if _, ok, _ := s.Get(k); ok {
		t.Fatal("empty store must miss")
	}
	want := Entry{Blocks: []llm.Block{{Kind: llm.Paragraph, Section: "overview", Text: "a", Basis: llm.Judgment, Evidence: []string{"p"}}}}
	if err := s.Put(k, want); err != nil {
		t.Fatal(err)
	}
	got, ok, err := s.Get(k)
	if err != nil || !ok || got.Blocks[0].Text != "a" {
		t.Errorf("get = %+v, %v, %v", got, ok, err)
	}
	if _, err := os.Stat(filepath.Join(root, Dir, k[:2], k+".json")); err != nil {
		t.Error(err)
	}
	gi, _ := os.ReadFile(filepath.Join(root, ".gitignore"))
	if !strings.Contains(string(gi), "cache/") {
		t.Errorf(".gitignore = %q", gi)
	}
}

func TestEnsureGitignore_Keeps(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, ".gitignore"), []byte("local.yaml"), 0o644)
	EnsureGitignore(root)
	EnsureGitignore(root)
	gi, _ := os.ReadFile(filepath.Join(root, ".gitignore"))
	if string(gi) != "local.yaml\ncache/\n" {
		t.Errorf(".gitignore = %q", gi)
	}
}
