package render

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/generate/mermaid"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/vcs"
)

func nestedRecord() DiagramRecord {
	d := mermaid.NestedFlowchartDiagram("TB",
		[]mermaid.Group{{ID: "G", Label: "outer"}, {ID: "H", Label: "inner", Parent: "G"}, {ID: "K", Label: "other"}},
		[]mermaid.GroupedNode{
			{Node: mermaid.Node{ID: "a", Label: "A"}, Group: "H"},
			{Node: mermaid.Node{ID: "b", Label: "B"}, Group: "K"},
			{Node: mermaid.Node{ID: "c", Label: "C"}},
		},
		[]mermaid.Edge{{From: "a", To: "b"}, {From: "a", To: "c"}})
	return DiagramRecord{Page: "design/infrastructure.md", Hash: "sha256:x", Diagram: d}
}

func TestDiagrams_MarshalDeterministic(t *testing.T) {
	r := nestedRecord()
	other := DiagramRecord{Page: "design/architecture.md", Hash: "sha256:y", Diagram: mermaid.FlowchartDiagram("LR", []mermaid.Node{{ID: "a", Label: "A"}}, nil)}
	a, err := (&Diagrams{Version: 1, Diagrams: []DiagramRecord{r, other}}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := (&Diagrams{Version: 1, Diagrams: []DiagramRecord{other, r}}).Marshal()
	if !bytes.Equal(a, b) {
		t.Error("marshalling must not depend on the order of the records")
	}
	var back Diagrams
	if err := json.Unmarshal(a, &back); err != nil {
		t.Fatal(err)
	}
	if back.Diagrams[0].Page != "design/architecture.md" || back.Diagrams[1].Full() != strings.TrimSuffix(r.Source(), "\n") {
		t.Errorf("round trip = %+v", back)
	}
}

func TestDiagrams_EmptyList(t *testing.T) {
	data, err := (&Diagrams{Version: 1}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"diagrams": []`) {
		t.Errorf("no diagrams must be written as an empty list:\n%s", data)
	}
	// 図のないリポジトリの生成でも空の一覧が書かれる
	g := graph.New()
	g.AddNode(graph.Node{ID: "mod:example.com/r", Kind: graph.KindModule, Data: &graph.ModuleData{Path: "example.com/r", Dir: "."}})
	files, err := (&Site{Facts: Facts{Graph: g, RepoRoot: "/repo"}, Options: Options{OutDir: "/repo/wiki"}}).Build()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(files[DiagramsFileName]), `"diagrams": []`) {
		t.Errorf(".diagrams.json = %s", files[DiagramsFileName])
	}
}

func TestDiagrams_Neighborhood(t *testing.T) {
	r := nestedRecord()
	if r.Full() != strings.TrimSuffix(r.Source(), "\n") {
		t.Error("the full description must match the original")
	}
	// A（n0）だけを残すと、A を含む枠 inner（g1）と祖先の outer（g0）だけが残り、other（g2）は消える
	got := r.Neighborhood(map[string]bool{"n0": true})
	want := "flowchart TB\n" +
		"  subgraph g0[\"outer\"]\n" +
		"    subgraph g1[\"inner\"]\n" +
		"      n0[\"A\"]\n" +
		"    end\n" +
		"  end"
	if got != want {
		t.Errorf("neighbourhood =\n%s\nwant\n%s", got, want)
	}
	// 両端の片方を残さない辺の行は外れ、両端を残す辺は残る
	got = r.Neighborhood(map[string]bool{"n0": true, "n2": true})
	if !strings.Contains(got, "n0 --> n2") || strings.Contains(got, "n0 --> n1") {
		t.Errorf("edges of the neighbourhood are wrong:\n%s", got)
	}
}

// TestBuild_DiagramsMatchPages は、図のブロックごとに .diagrams.json の記録から組み立てた記述が、
// 同じページの図のコードブロックの中身と一致することを確かめる。
func TestBuild_DiagramsMatchPages(t *testing.T) {
	files := buildFixture(t, vcs.Info{}, PkgsiteOptions{})
	var dg Diagrams
	if err := json.Unmarshal(files[DiagramsFileName], &dg); err != nil {
		t.Fatal(err)
	}
	blocks := 0
	for p, data := range files {
		if !strings.HasSuffix(p, ".md") {
			continue
		}
		for _, b := range block.Parse(string(data)) {
			if b.Kind != block.Code || b.Lang != "mermaid" {
				continue
			}
			blocks++
			r, ok := dg.Find(p, b.Hash())
			if !ok {
				t.Errorf("%s: a diagram has no record", p)
				continue
			}
			if r.Full() != b.Text {
				t.Errorf("%s: the record does not rebuild the diagram:\n%s\n---\n%s", p, r.Full(), b.Text)
			}
		}
	}
	if blocks == 0 || blocks != len(dg.Diagrams) {
		t.Errorf("diagram blocks = %d, records = %d", blocks, len(dg.Diagrams))
	}
}
