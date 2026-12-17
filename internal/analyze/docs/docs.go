// Package docs はリポジトリ内の Markdown の文書を、見出しごとの節として構造グラフに入れる。
// README や docs/ に書かれた方針を、文書の記載の根拠として引けるようにする。
package docs

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/repofs"

	"github.com/yito0000/repowiki/internal/platform/workspace"
)

// skipDirs は降りないディレクトリ。.github は CONTRIBUTING.md などを置く場所なので降りる。
var skipDirs = map[string]bool{"vendor": true, "testdata": true, "node_modules": true, ".git": true, workspace.Dir: true}

// EvidenceFileName は repowiki の出力にある根拠の一覧。これを含むディレクトリは repowiki の出力とみなして読まない。
const EvidenceFileName = ".evidence.json"

// Analyze は repoRoot の Markdown を読み、節のノードを g に足す。outDir（repowiki の出力先）の下は読まない。
func Analyze(repoRoot, outDir string, g *graph.Graph) error {
	var rels []string
	err := filepath.WalkDir(repoRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrPermission) || (p == repoRoot && errors.Is(err, fs.ErrNotExist)) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			if p == repoRoot {
				return nil
			}
			name := d.Name()
			if skipDirs[name] || (strings.HasPrefix(name, ".") && name != ".github") || (outDir != "" && samePath(p, outDir)) {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(p, EvidenceFileName)); err == nil {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext == ".md" || ext == ".markdown" {
			rel, _ := filepath.Rel(repoRoot, p)
			rels = append(rels, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return err
	}
	sort.Strings(rels)
	for _, rel := range rels {
		data, err := repofs.ReadFile(repoRoot, rel)
		if errors.Is(err, repofs.ErrOutside) {
			continue // 外を指すリンクは読まない。警告は cmd/repowiki がまとめて出す
		}
		if err != nil {
			return err
		}
		for _, n := range Parse(rel, data) {
			if err := g.AddNode(n); err != nil {
				return err
			}
		}
	}
	return nil
}

func samePath(a, b string) bool {
	aa, err1 := filepath.Abs(a)
	bb, err2 := filepath.Abs(b)
	return err1 == nil && err2 == nil && strings.EqualFold(filepath.Clean(aa), filepath.Clean(bb))
}

var (
	atxHeading = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+(.*?))?[ \t]*$`)
	closingSeq = regexp.MustCompile(`[ \t]+#+$`)
	fenceOpen  = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})[ \t]*([^ \t`]*)")
	setextH1   = regexp.MustCompile(`^ {0,3}=+[ \t]*$`)
	setextH2   = regexp.MustCompile(`^ {0,3}-+[ \t]*$`)
)

type heading struct {
	line  int // 1 から
	level int
	text  string
	// bodyStart は本文の最初の行（0 から数えた添字）。
	bodyStart int
	// headStart は見出しの最初の行（0 から数えた添字。setext では見出しの文の行）。
	headStart int
}

// Parse は一つの文書を見出しごとの節のノードにする。最初の見出しより前の本文は節にしない。
func Parse(rel string, data []byte) []graph.Node {
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	var hs []heading
	fence := ""
	frontMatterEnd := -1
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines); i++ {
			if t := strings.TrimSpace(lines[i]); t == "---" || t == "..." {
				frontMatterEnd = i
				break
			}
		}
	}
	for i, line := range lines {
		if i <= frontMatterEnd {
			continue
		}
		if fence != "" {
			if strings.HasPrefix(strings.TrimLeft(line, " "), fence) && strings.Trim(strings.TrimSpace(line), fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if m := fenceOpen.FindStringSubmatch(line); m != nil {
			fence = m[1]
			continue
		}
		if m := atxHeading.FindStringSubmatch(line); m != nil {
			text := strings.TrimSpace(closingSeq.ReplaceAllString(m[2], ""))
			if text == strings.Repeat("#", len(text)) {
				text = ""
			}
			hs = append(hs, heading{line: i + 1, level: len(m[1]), text: text, bodyStart: i + 1, headStart: i})
			continue
		}
		if i > 0 && strings.TrimSpace(lines[i-1]) != "" && !isBlockStart(lines[i-1]) && (setextH1.MatchString(line) || setextH2.MatchString(line)) {
			// 直前の行が見出しの文。すでに前の見出しの本文になっていた行は見出しとして扱う
			if len(hs) > 0 && hs[len(hs)-1].headStart == i-1 {
				continue
			}
			level := 1
			if setextH2.MatchString(line) {
				level = 2
			}
			hs = append(hs, heading{line: i, level: level, text: strings.TrimSpace(lines[i-1]), bodyStart: i + 1, headStart: i - 1})
		}
	}

	var out []graph.Node
	var stack []heading
	seen := map[string]int{}
	for k, h := range hs {
		for len(stack) > 0 && stack[len(stack)-1].level >= h.level {
			stack = stack[:len(stack)-1]
		}
		stack = append(stack, h)
		var path []string
		for _, s := range stack {
			path = append(path, s.text)
		}
		end := len(lines)
		if k+1 < len(hs) {
			end = hs[k+1].headStart
		}
		bodyLines := lines[h.bodyStart:end]
		body := strings.Trim(strings.Join(bodyLines, "\n"), "\n")
		id := graph.DocSectionID(rel, path)
		seen[id]++
		if c := seen[id]; c > 1 {
			path[len(path)-1] += "~" + strconv.Itoa(c)
			id = graph.DocSectionID(rel, path)
		}
		lastLine := h.headStart + 1
		for j := end - 1; j >= h.bodyStart; j-- {
			if strings.TrimSpace(lines[j]) != "" {
				lastLine = j + 1
				break
			}
		}
		d := &graph.DocSectionData{File: rel, Headings: path, Level: h.level, Body: body, CodeBlocks: codeBlocks(bodyLines)}
		out = append(out, graph.Node{ID: id, Kind: graph.KindDocSection, Name: h.text, Location: graph.Location{File: rel, StartLine: h.headStart + 1, EndLine: lastLine}, Data: d})
	}
	return out
}

// isBlockStart は setext の見出しの文になれない行（リスト、引用、表など）かを返す。
func isBlockStart(line string) bool {
	t := strings.TrimLeft(line, " ")
	for _, p := range []string{"- ", "* ", "+ ", "> ", "|", "#"} {
		if strings.HasPrefix(t, p) {
			return true
		}
	}
	return setextH2.MatchString(line) || setextH1.MatchString(line)
}

// codeBlocks は本文のコードブロックを、言語の指定と本文の組にする。
func codeBlocks(lines []string) []graph.CodeBlock {
	var out []graph.CodeBlock
	fence, lang := "", ""
	var buf []string
	for _, line := range lines {
		if fence == "" {
			if m := fenceOpen.FindStringSubmatch(line); m != nil {
				fence, lang, buf = m[1], m[2], nil
			}
			continue
		}
		if strings.HasPrefix(strings.TrimLeft(line, " "), fence) && strings.Trim(strings.TrimSpace(line), fence[:1]) == "" {
			out = append(out, graph.CodeBlock{Lang: lang, Text: strings.Join(buf, "\n")})
			fence = ""
			continue
		}
		buf = append(buf, line)
	}
	return out
}
