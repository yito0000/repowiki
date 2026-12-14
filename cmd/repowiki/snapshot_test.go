package main

import (
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/snapshots from the current output")

// updateHint は、スナップショットと食い違ったときに書き直すコマンド。リポジトリの根から打てるようにパッケージを指定する
const updateHint = "go test ./cmd/repowiki -run TestSnapshot -update"

// toolchainRes は .evidence.json のうち、解析に使ったツールチェーンで変わる値。Go のパッチ版を上げるだけで変わるので伏せる。
// goVersion はツールチェーンの版。file を持たない根拠（標準ライブラリの関数など）の version は GOROOT のソースのハッシュ。
var toolchainRes = []struct {
	re   *regexp.Regexp
	repl string
}{
	{regexp.MustCompile(`"goVersion": "[^"]*"`), `"goVersion": "<go version>"`},
	{regexp.MustCompile(`("version": )"sha256:[0-9a-f]+"(\s*\})`), `$1"<outside the repository>"$2`},
}

// TestSnapshot は testdata/apps のアプリごとに、generate --no-llm の出力と generate --dry-run の見積もりを
// testdata/snapshots と比べる。生成が変わる PR では、スナップショットの差分がそのまま PR の差分に出る。
// 意図した変更なら go test ./cmd/repowiki -run TestSnapshot -update で書き直す。
func TestSnapshot(t *testing.T) {
	apps, err := os.ReadDir(filepath.Join("testdata", "apps"))
	if err != nil {
		t.Fatal(err)
	}
	for _, app := range apps {
		t.Run(app.Name(), func(t *testing.T) {
			// apps と stubs の並びを保って写す。go.mod の replace は ../../stubs を指す。
			// 一時ディレクトリに写すのは、このリポジトリの git の情報をページに載せないため
			base := t.TempDir()
			copyDir(t, filepath.Join("testdata", "stubs"), filepath.Join(base, "stubs"))
			repo := filepath.Join(base, "apps", app.Name())
			copyDir(t, filepath.Join("testdata", "apps", app.Name()), repo)

			// 出力先は利用者の多くと同じくリポジトリの中に置き、ページのリンクをリポジトリからの相対にする
			out := filepath.Join(repo, "wiki")
			code, _, stderr := runCLI("generate", repo, "--out", out, "--no-llm")
			if code != 0 {
				t.Fatalf("generate --no-llm: exit %d: %s", code, stderr)
			}
			got := snapshot(t, out)
			for _, r := range toolchainRes {
				got[".evidence.json"] = r.re.ReplaceAllString(got[".evidence.json"], r.repl)
			}

			code, stdout, stderr := runCLI("generate", repo, "--out", out, "--dry-run")
			if code != 0 {
				t.Fatalf("generate --dry-run: exit %d: %s", code, stderr)
			}
			got["dry-run.txt"] = stdout

			compareSnapshot(t, filepath.Join("testdata", "snapshots", app.Name()), got)
		})
	}
}

// compareSnapshot は got をディレクトリ dir のファイルと比べる。-update では dir を got で置き換える。
func compareSnapshot(t *testing.T, dir string, got map[string]string) {
	t.Helper()
	if *update {
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
		for p, s := range got {
			full := filepath.Join(dir, filepath.FromSlash(p))
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(s), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	want := snapshot(t, dir)
	for _, p := range sortedKeys(got) {
		w, ok := want[p]
		if !ok {
			t.Errorf("%s is generated but not in %s (run %s)", p, dir, updateHint)
			continue
		}
		// Windows の core.autocrlf で CRLF になった作業ツリーとも比べられるよう、改行をそろえる
		if w = strings.ReplaceAll(w, "\r\n", "\n"); w != got[p] {
			n, wl, gl := firstDiff(w, got[p])
			t.Errorf("%s differs from %s at line %d (run %s and review the diff)\nwant: %s\ngot:  %s", p, dir, n, updateHint, wl, gl)
		}
	}
	for _, p := range sortedKeys(want) {
		if _, ok := got[p]; !ok {
			t.Errorf("%s is in %s but no longer generated (run %s)", p, dir, updateHint)
		}
	}
}

// firstDiff は want と got で最初に食い違う行の番号（1 始まり）と、その行を返す。片方が先に尽きた側の行は空になる。
func firstDiff(want, got string) (int, string, string) {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := range max(len(w), len(g)) {
		var wl, gl string
		if i < len(w) {
			wl = w[i]
		}
		if i < len(g) {
			gl = g[i]
		}
		if wl != gl || i >= len(w) || i >= len(g) {
			return i + 1, wl, gl
		}
	}
	return 0, "", ""
}

func sortedKeys(m map[string]string) []string {
	ks := keys(m)
	slices.Sort(ks)
	return ks
}
