package designdoc

import (
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

type nopLinks struct{}

func (nopLinks) Page(from, to string) string               { return to }
func (nopLinks) Source(from, file string, line int) string { return file }

func TestBuildDeploy_NoCI(t *testing.T) {
	g := graph.New()
	g.AddNode(graph.Node{ID: "example.com/m", Kind: graph.KindPackage})
	if p := BuildDeploy(g, nopLinks{}); p != nil {
		t.Errorf("page must not be built without workflows: %+v", p)
	}
}
