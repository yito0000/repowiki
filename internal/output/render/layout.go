package render

import (
	"net/url"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/yito0000/repowiki/internal/platform/i18n"
)

// IndexPagePath はプロダクト概要のページの、出力先からのパス。出力先の直下に置く。
const IndexPagePath = "index.md"

// ModulePagePath はモジュールのページの、出力先からのパスを返す。
func ModulePagePath(modulePath string) string {
	return path.Join("modules", modulePath, "index.md")
}

// PackagePagePath はパッケージのページの、出力先からのパスを返す。
// パッケージは pkg/ の下に置き、ルートのパッケージがモジュールのページと衝突しないようにする。
func PackagePagePath(modulePath, importPath string) string {
	rel := strings.TrimPrefix(strings.TrimPrefix(importPath, modulePath), "/")
	return path.Join("modules", modulePath, "pkg", rel, "index.md")
}

// linker はページからほかのページとソースへの相対リンクを作り、固定の文言の言語を持つ。
type linker struct {
	repoRoot string // 絶対パス
	outDir   string // 絶対パス
	lang     i18n.Lang
}

// page は from のページから to のページ（どちらも出力先からのパス）への相対リンクを返す。
func (l linker) page(from, to string) string {
	rel, err := filepath.Rel(filepath.Dir(filepath.FromSlash(from)), filepath.FromSlash(to))
	if err != nil {
		return escapePath(to)
	}
	return escapePath(filepath.ToSlash(rel))
}

// source は from のページから、リポジトリのルートからのパス file への相対リンクを返す。line が 0 より大きければ #L<行> を付ける。
func (l linker) source(from, file string, line int) string {
	pageDir := filepath.Dir(filepath.Join(l.outDir, filepath.FromSlash(from)))
	target := filepath.Join(l.repoRoot, filepath.FromSlash(file))
	rel, err := filepath.Rel(pageDir, target)
	if err != nil {
		rel = target
	}
	link := escapePath(filepath.ToSlash(rel))
	if line > 0 {
		link += "#L" + strconv.Itoa(line)
	}
	return link
}

// Page、Source、Lang は designdoc.Links を満たすための公開の入り口。
func (l linker) Page(from, to string) string { return l.page(from, to) }

func (l linker) Source(from, file string, line int) string { return l.source(from, file, line) }

func (l linker) Lang() i18n.Lang { return l.lang }

func escapePath(p string) string {
	return (&url.URL{Path: p}).EscapedPath()
}

// mdLink は Markdown のリンクを返す。
// リンクの文字列の角括弧は、対になっていればそのまま書ける（コードスパンの中ではエスケープが文字として残る）。
func mdLink(text, target string) string {
	if strings.Count(text, "[") != strings.Count(text, "]") {
		text = strings.NewReplacer("[", `\[`, "]", `\]`).Replace(text)
	}
	return "[" + text + "](" + target + ")"
}

func code(s string) string {
	if strings.Contains(s, "`") {
		return "`` " + s + " ``"
	}
	return "`" + s + "`"
}
