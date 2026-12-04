package summarize

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// goldenVersion は golden の内容から版の値（SHA-256 の先頭 12 桁）を計算する。
func goldenVersion(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])[:12]
}

// TestTemplateVersions は、種類ごとの版が今のプロンプトの golden から計算した値と一致することを確かめる。
// プロンプトを変えたのに版を変え忘れると、古い要約がキャッシュから使われ続けるので、ここで止める。
func TestTemplateVersions(t *testing.T) {
	for kind, version := range templateVersions {
		content, err := readGolden(promptGolden(kind))
		if err != nil {
			t.Errorf("%s: %v", kind, err)
			continue
		}
		if got := goldenVersion(content); got != version {
			t.Error(templateMismatch(kind, got))
		}
	}
}

// TestTemplateVersions_Goldens は、版の表の種類と testdata/prompts の golden が一対一に対応することを確かめる。
func TestTemplateVersions_Goldens(t *testing.T) {
	entries, err := os.ReadDir(filepath.Dir(promptGolden("x")))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, e := range entries {
		kind, ok := strings.CutSuffix(e.Name(), ".golden")
		if !ok {
			continue
		}
		seen[kind] = true
		if _, ok := templateVersions[kind]; !ok {
			t.Errorf("%s has a golden but no version in templates.go", kind)
		}
	}
	for kind := range templateVersions {
		if !seen[kind] {
			t.Errorf("%s has a version in templates.go but no golden in testdata/prompts", kind)
		}
	}
}

func TestGoldenVersion_Message(t *testing.T) {
	// 一致しないときのメッセージに、種類の名前と新しい値が入ることを、表を一時的に書き換えて確かめる
	saved := templateVersions[KindAPI]
	t.Cleanup(func() { templateVersions[KindAPI] = saved })
	templateVersions[KindAPI] = "000000000000"
	content, err := readGolden(promptGolden(KindAPI))
	if err != nil {
		t.Fatal(err)
	}
	want := goldenVersion(content)
	if want == templateVersions[KindAPI] {
		t.Fatal("the golden hash must differ from the dummy version")
	}
	msg := templateMismatch(KindAPI, want)
	if !strings.Contains(msg, `"api"`) || !strings.Contains(msg, want) {
		t.Errorf("message = %q", msg)
	}
}

// templateMismatch は版が golden と一致しないときのメッセージ。
func templateMismatch(kind, got string) string {
	return "the " + kind + " prompt changed; set templateVersions[\"" + kind + "\"] in templates.go to \"" + got + "\""
}
