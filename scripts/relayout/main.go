// Command relayout は、internal/ のパッケージを層のディレクトリへ移し、移した先を指すように参照を書き換える（Issue #46 の段階 1）。
//
// 書き換えるのは、Go の import、Go のコメント、テストの filepath.Join("..", ...) の相対パス、
// 文書や CI の設定に書いたリポジトリの中のパスである。testdata の下と htmlview の assets の下は、
// 生成される文書に入るので書き換えない。
//
// 今の状態から差分だけを当てるので、何度流しても同じ結果になる。移し終えた後に流しても何も変えない。
//
// 使い方（リポジトリの根で）：
//
//	go run ./scripts/relayout
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// moves は、移す前と後のディレクトリである。上から順に移すので、後の行は前の行で移した先から移してよい。
var moves = []struct{ from, to string }{
	{"internal/render", "internal/output/render"},
	{"internal/htmlview", "internal/output/htmlview"},
	{"internal/verify", "internal/output/verify"},
	{"internal/summarize", "internal/generate/summarize"},
	{"internal/designdoc", "internal/generate/designdoc"},
	{"internal/reference", "internal/generate/reference"},
	{"internal/testdesign", "internal/generate/testdesign"},
	{"internal/registry", "internal/graph/registry"},
	{"internal/llm", "internal/platform/llm"},
	{"internal/cache", "internal/platform/cache"},
	{"internal/vcs", "internal/platform/vcs"},
	{"internal/repofs", "internal/platform/repofs"},
	{"internal/config", "internal/platform/config"},
	// 段階 2：generate の層も使うページの書式と図の記述を、output から generate へ下ろす
	{"internal/output/render/block", "internal/generate/block"},
	{"internal/output/render/mermaid", "internal/generate/mermaid"},
}

const module = "github.com/yito0000/repowiki/"

// rewriteWhole は、文字列の中のパスまで書き換える Go のファイルである。ほかの Go のファイルの文字列は、テストの入力なので触れない。
var rewriteWhole = map[string]bool{"internal/graph/boundary_test.go": true}

var (
	importRe  = regexp.MustCompile(regexp.QuoteMeta(module) + `internal(?:/[A-Za-z0-9_]+)+`)
	pathRe    = regexp.MustCompile(`internal(?:/[A-Za-z0-9_]+)+`)
	joinRe    = regexp.MustCompile(`filepath\.Join\(((?:"[^"]*", )*"[^"]*")`)
	commentRe = regexp.MustCompile(`(?m)^[ \t]*//.*$`)
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "relayout:", err)
		os.Exit(1)
	}
}

func run() error {
	if _, err := os.Stat("go.mod"); err != nil {
		return fmt.Errorf("リポジトリの根で流す: %w", err)
	}
	for _, m := range moves {
		if !exists(m.from) {
			continue
		}
		if exists(m.to) {
			return fmt.Errorf("%s と %s の両方がある", m.from, m.to)
		}
		if err := os.MkdirAll(filepath.Dir(filepath.FromSlash(m.to)), 0o755); err != nil {
			return err
		}
		if err := git("mv", m.from, m.to); err != nil {
			return err
		}
		fmt.Println("移した:", m.from, "->", m.to)
	}

	out, err := exec.Command("git", "ls-files", "-z").Output()
	if err != nil {
		return fmt.Errorf("git ls-files: %w", err)
	}
	var changedGo []string
	for _, f := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		if strings.Contains("/"+f, "/testdata/") || strings.Contains(f, "/htmlview/assets/") || f == "scripts/relayout/main.go" {
			continue
		}
		b, err := os.ReadFile(filepath.FromSlash(f))
		if err != nil {
			if os.IsNotExist(err) {
				continue // 作業ツリーで消したファイル
			}
			return err
		}
		if bytes.IndexByte(b, 0) >= 0 {
			continue
		}
		s := string(b)
		var t string
		if strings.HasSuffix(f, ".go") {
			t = rewriteGo(f, s)
		} else {
			t = rewriteText(s)
		}
		if t == s {
			continue
		}
		if err := os.WriteFile(filepath.FromSlash(f), []byte(t), 0o644); err != nil {
			return err
		}
		fmt.Println("書き換えた:", f)
		if strings.HasSuffix(f, ".go") {
			changedGo = append(changedGo, filepath.FromSlash(f))
		}
	}
	if len(changedGo) > 0 {
		// import のパスが変わると並びが変わるので、gofmt で並べ直す
		cmd := exec.Command("gofmt", append([]string{"-w"}, changedGo...)...)
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("gofmt: %w", err)
		}
	}
	return nil
}

// newPath は、移す前のパスを移した後のパスにする。moves を上から順に当てる。移すディレクトリの下にないパスはそのまま返す。
func newPath(p string) string {
	for _, m := range moves {
		if p == m.from || strings.HasPrefix(p, m.from+"/") {
			p = m.to + p[len(m.from):]
		}
	}
	return p
}

// oldPath は newPath の逆である。
func oldPath(p string) string {
	for i := len(moves) - 1; i >= 0; i-- {
		m := moves[i]
		if p == m.to || strings.HasPrefix(p, m.to+"/") {
			p = m.from + p[len(m.to):]
		}
	}
	return p
}

func rewriteGo(file, s string) string {
	s = importRe.ReplaceAllStringFunc(s, func(p string) string {
		return module + newPath(strings.TrimPrefix(p, module))
	})
	if rewriteWhole[file] {
		s = rewriteText(s)
	} else {
		s = commentRe.ReplaceAllStringFunc(s, rewriteText)
	}
	dir := path.Dir(file)
	return joinRe.ReplaceAllStringFunc(s, func(call string) string {
		lits := joinRe.FindStringSubmatch(call)[1]
		args, ok := parseArgs(lits)
		if !ok || args[0] != ".." {
			return call
		}
		if exists(path.Join(append([]string{dir}, args...)...)) {
			return call // 今の場所から解決できる。書き換え済みか、移していない
		}
		target := newPath(path.Join(append([]string{oldPath(dir)}, args...)...))
		if !exists(target) {
			return call // リポジトリの中を指していない（一時ディレクトリの中の相対パスなど）
		}
		rel, err := filepath.Rel(filepath.FromSlash(dir), filepath.FromSlash(target))
		if err != nil {
			return call
		}
		var quoted []string
		for _, seg := range strings.Split(filepath.ToSlash(rel), "/") {
			quoted = append(quoted, strconv.Quote(seg))
		}
		return strings.Replace(call, lits, strings.Join(quoted, ", "), 1)
	})
}

func parseArgs(lits string) ([]string, bool) {
	var args []string
	for _, q := range strings.Split(lits, ", ") {
		a, err := strconv.Unquote(q)
		if err != nil {
			return nil, false
		}
		args = append(args, a)
	}
	return args, true
}

// rewriteText は、文の中のリポジトリの根からのパス（internal/llm、./internal/llm、../internal/llm）を書き換える。
// 前に別のパスが付いたもの（example.com/mod/internal/config のような例や、モジュールのパス）は触れない。
func rewriteText(s string) string {
	var b strings.Builder
	last := 0
	for _, loc := range pathRe.FindAllStringIndex(s, -1) {
		i := loc[0]
		if i > 0 {
			c := s[i-1]
			isWord := c == '_' || c == '-' || c == '.' || ('0' <= c && c <= '9') || ('A' <= c && c <= 'Z') || ('a' <= c && c <= 'z')
			if isWord || (c == '/' && !strings.HasSuffix(s[:i], "./")) {
				continue
			}
		}
		b.WriteString(s[last:i])
		b.WriteString(newPath(s[i:loc[1]]))
		last = loc[1]
	}
	b.WriteString(s[last:])
	return b.String()
}

func exists(p string) bool {
	_, err := os.Stat(filepath.FromSlash(p))
	return err == nil
}

func git(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return nil
}
