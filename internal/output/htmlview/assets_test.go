package htmlview

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"testing"
)

// assets/README.md の表に書いた SHA-256 が、埋め込んだ同梱物のバイト列と一致するかを確かめる。
// 改行の変換や、版を上げたときの表の書き忘れで食い違う。
func TestBundledAssetsMatchREADME(t *testing.T) {
	readme, err := assets.ReadFile("assets/README.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := regexp.MustCompile("(?m)^\\| `([^`]+)` \\|.*\\| `([0-9a-f]{64})` \\|\r?$").FindAllStringSubmatch(string(readme), -1)
	if len(rows) == 0 {
		t.Fatal("assets/README.md に SHA-256 の行が見つからない")
	}
	for _, row := range rows {
		name, want := row[1], row[2]
		b, err := assets.ReadFile("assets/" + name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		sum := sha256.Sum256(b)
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Errorf("%s: SHA-256 が assets/README.md と違う: got %s, want %s", name, got, want)
		}
	}
}
