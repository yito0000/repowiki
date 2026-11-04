package golang

import (
	"bytes"
	"go/ast"
	"go/doc"
	"go/format"
	"go/printer"
	"go/token"
	"strings"
)

// declSource は doc コメントを含む宣言のソースを go/format で整形して返す。
// 内容ハッシュの対象なので、空白と改行の違いが結果に残らないようにする。
func declSource(fset *token.FileSet, file *ast.File, node ast.Node, docGroup *ast.CommentGroup) string {
	start := node.Pos()
	if docGroup != nil && docGroup.Pos() < start {
		start = docGroup.Pos()
	}
	end := node.End()
	var comments []*ast.CommentGroup
	for _, cg := range file.Comments {
		if cg.Pos() >= start && cg.End() <= end {
			comments = append(comments, cg)
		}
	}
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, &printer.CommentedNode{Node: node, Comments: comments}); err != nil {
		return ""
	}
	src := buf.String()
	if docGroup != nil && !containsGroup(comments, docGroup) {
		src = commentText(docGroup) + src
	}
	return src
}

func containsGroup(groups []*ast.CommentGroup, g *ast.CommentGroup) bool {
	for _, x := range groups {
		if x == g {
			return true
		}
	}
	return false
}

func commentText(cg *ast.CommentGroup) string {
	var b strings.Builder
	for _, c := range cg.List {
		b.WriteString(strings.TrimRight(c.Text, " \t"))
		b.WriteByte('\n')
	}
	return b.String()
}

// typeSpecDecl は型の宣言一つを、グループから切り出した単独の GenDecl として返す。
func typeSpecDecl(gd *ast.GenDecl, ts *ast.TypeSpec) (ast.Node, *ast.CommentGroup) {
	docGroup := ts.Doc
	if docGroup == nil && len(gd.Specs) == 1 {
		docGroup = gd.Doc
	}
	if len(gd.Specs) == 1 {
		return gd, docGroup
	}
	return &ast.GenDecl{TokPos: ts.Pos(), Tok: token.TYPE, Specs: []ast.Spec{ts}}, docGroup
}

// funcSignature は本体と doc コメントを除いた関数の宣言を一行で返す。
func funcSignature(fset *token.FileSet, fd *ast.FuncDecl) string {
	c := *fd
	c.Doc = nil
	c.Body = nil
	return nodeString(fset, &c)
}

// typeSignature は型の宣言の要約を返す。構造体とインターフェースは中身を省く。
func typeSignature(fset *token.FileSet, ts *ast.TypeSpec) string {
	head := "type " + ts.Name.Name
	if ts.TypeParams != nil {
		var params []string
		for _, f := range ts.TypeParams.List {
			var names []string
			for _, n := range f.Names {
				names = append(names, n.Name)
			}
			params = append(params, strings.Join(names, ", ")+" "+nodeString(fset, f.Type))
		}
		head += "[" + strings.Join(params, ", ") + "]"
	}
	switch ts.Type.(type) {
	case *ast.StructType:
		return head + " struct"
	case *ast.InterfaceType:
		return head + " interface"
	}
	sep := " "
	if ts.Assign.IsValid() {
		sep = " = "
	}
	return head + sep + nodeString(fset, ts.Type)
}

func nodeString(fset *token.FileSet, n ast.Node) string {
	var buf bytes.Buffer
	cfg := printer.Config{Mode: printer.RawFormat}
	if err := cfg.Fprint(&buf, fset, n); err != nil {
		return ""
	}
	return strings.Join(strings.Fields(buf.String()), " ")
}

// synopsis は doc コメントの最初の文を返す。
func synopsis(cg *ast.CommentGroup) string {
	if cg == nil {
		return ""
	}
	return new(doc.Package).Synopsis(cg.Text())
}

func receiverName(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return ""
	}
	t := fd.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
		case *ast.ParenExpr:
			t = x.X
		case *ast.IndexExpr:
			t = x.X
		case *ast.IndexListExpr:
			t = x.X
		case *ast.Ident:
			return x.Name
		default:
			return ""
		}
	}
}
