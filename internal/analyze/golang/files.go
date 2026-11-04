package golang

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strconv"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
)

var (
	generatedRe = regexp.MustCompile(`^// Code generated (.*) DO NOT EDIT\.$`)
	sourceRe    = regexp.MustCompile(`(?i)^//\s*source:\s*(\S+)`)
)

// fileData は構文木からファイルの属性を作る。
func fileData(fset *token.FileSet, f *ast.File, id string, test bool) *graph.FileData {
	d := &graph.FileData{Path: id, Test: test}
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			if strings.HasPrefix(c.Text, "//go:build ") && c.Pos() < f.Package {
				d.BuildConstraint = strings.TrimPrefix(c.Text, "//go:build ")
			}
			if cmd, ok := strings.CutPrefix(c.Text, "//go:generate "); ok {
				d.GoGenerate = append(d.GoGenerate, graph.GoGenerate{Command: strings.TrimSpace(cmd), Line: fset.Position(c.Pos()).Line})
			}
		}
	}
	if ast.IsGenerated(f) {
		d.Generated = true
		for _, cg := range f.Comments {
			if cg.Pos() > f.Package {
				break
			}
			for _, c := range cg.List {
				if m := generatedRe.FindStringSubmatch(c.Text); m != nil && d.Generator == "" {
					d.Generator = generatorName(m[1])
				}
				if m := sourceRe.FindStringSubmatch(c.Text); m != nil {
					d.GeneratedFrom = append(d.GeneratedFrom, m[1])
				}
			}
		}
	}
	for _, imp := range f.Imports {
		if p, err := strconv.Unquote(imp.Path.Value); err == nil && p != "C" {
			d.Imports = appendUnique(d.Imports, p)
		}
	}
	return d
}

// generatorName は "// Code generated <text> DO NOT EDIT." の <text> からツール名を取り出す。
// 例："by \"stringer -type=Kind\";" → stringer、"by protoc-gen-go." → protoc-gen-go
func generatorName(text string) string {
	text = strings.TrimSpace(text)
	if i := strings.Index(text, "by "); i >= 0 {
		text = text[i+3:]
	}
	text = strings.TrimLeft(text, "\"'` ")
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return ""
	}
	name := strings.TrimRight(fields[0], "\"'`;,.:")
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	return name
}

// excludedFileData はビルドから除外されたファイルを読み、除外の理由を決める。
// import "C" を持てば cgo、それ以外はビルド制約による除外とする。
func excludedFileData(fset *token.FileSet, path, id string, test bool) *graph.FileData {
	d := &graph.FileData{Path: id, Test: test, Excluded: graph.ExcludedBuildConstraints}
	f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly|parser.ParseComments)
	if err != nil {
		return d
	}
	for _, imp := range f.Imports {
		if imp.Path.Value == `"C"` {
			d.Excluded = graph.ExcludedCgo
		}
	}
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			if strings.HasPrefix(c.Text, "//go:build ") && c.Pos() < f.Package {
				d.BuildConstraint = strings.TrimPrefix(c.Text, "//go:build ")
			}
		}
	}
	return d
}

func appendUnique(s []string, v string) []string {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}
