package designdoc

import (
	"regexp"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
)

// 読み手が見るのは Calls ではなく図なので、描いた図でも、入口から処理へ矢印が出ていることを確かめる。
// 矢印の先と線の種類は決めない。参加者を関数にするかパッケージにするか、起点をどう表すかで変わるためである。
func TestUseCasesPageInterfaceHandler(t *testing.T) {
	p := UseCasesPage(UseCasesInput{Graph: ifaceHandlerGraph(t), Links: nopLinks{}, Depth: 5})
	if p == nil {
		t.Fatal("ユースケースのページができていない")
	}
	md := block.Write(p.Blocks)
	_, section, ok := strings.Cut(md, "## GET /orders\n")
	if !ok {
		t.Fatalf("GET /orders の節がない:\n%s", md)
	}
	section, _, _ = strings.Cut(section, "\n## ")
	m := regexp.MustCompile(`(?m)^\s*participant (\w+) as GET /orders$`).FindStringSubmatch(section)
	if m == nil {
		t.Fatalf("図に入口の参加者がない:\n%s", section)
	}
	if !regexp.MustCompile(`(?m)^\s*` + m[1] + `--?>>\w+:`).MatchString(section) {
		t.Errorf("図に入口から出る矢印がない:\n%s", section)
	}
}
