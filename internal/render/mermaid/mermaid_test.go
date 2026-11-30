package mermaid

import (
	"reflect"
	"testing"
)

func TestFlowchart_OrderIndependent(t *testing.T) {
	a := Flowchart("LR",
		[]Node{{ID: "w#jobs.test", Label: "test"}, {ID: "w#jobs.release", Label: "release"}, {ID: "w#jobs.lint", Label: `say "hi"`}},
		[]Edge{{From: "w#jobs.test", To: "w#jobs.release"}, {From: "w#jobs.lint", To: "w#jobs.release"}, {From: "x", To: "w#jobs.test"}})
	b := Flowchart("LR",
		[]Node{{ID: "w#jobs.lint", Label: `say "hi"`}, {ID: "w#jobs.release", Label: "release"}, {ID: "w#jobs.test", Label: "test"}},
		[]Edge{{From: "w#jobs.lint", To: "w#jobs.release"}, {From: "w#jobs.test", To: "w#jobs.release"}, {From: "w#jobs.test", To: "w#jobs.release"}})
	want := "flowchart LR\n" +
		"  n0[\"say #quot;hi#quot;\"]\n" +
		"  n1[\"release\"]\n" +
		"  n2[\"test\"]\n" +
		"  n0 --> n1\n" +
		"  n2 --> n1\n"
	if a != want || b != want {
		t.Errorf("got:\n%s\n%s\nwant:\n%s", a, b, want)
	}
}

func TestNestedFlowchart(t *testing.T) {
	got := NestedFlowchart("TB",
		[]Group{{ID: "vpc", Label: "VPC"}, {ID: "subnet", Label: "subnet", Parent: "vpc"}},
		[]GroupedNode{{Node: Node{ID: "web", Label: "web"}, Group: "subnet"}, {Node: Node{ID: "app", Label: "app"}, Group: "subnet"}, {Node: Node{ID: "dns", Label: "dns"}}},
		[]Edge{{From: "web", To: "app"}, {From: "dns", To: "vpc"}, {From: "web", To: "missing"}})
	want := `flowchart TB
  subgraph g1["VPC"]
    subgraph g0["subnet"]
      n0["app"]
      n2["web"]
    end
  end
  n1["dns"]
  n1 --> g1
  n2 --> n0
`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestSequenceDiagram(t *testing.T) {
	got := SequenceDiagram(
		[]Participant{{ID: "a", Label: "POST /orders"}, {ID: "b", Label: "Service.Create"}, {ID: "c", Label: "memStore.Save"}},
		[]Message{{From: "a", To: "b", Label: "Create"}, {From: "b", To: "c", Label: "Save", Dotted: true}, {From: "c", Note: "以下省略"}, {From: "x", To: "a"}},
	)
	want := "sequenceDiagram\n  participant p0 as POST /orders\n  participant p1 as Service.Create\n  participant p2 as memStore.Save\n" +
		"  p0->>p1: Create\n  p1-->>p2: Save\n  Note over p2: 以下省略\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestDiagramValue_SourceMatches は、五種類の図のそれぞれで、全行の text の連結が記述の文字列と一致することを確かめる。
func TestDiagramValue_SourceMatches(t *testing.T) {
	nodes := []Node{{ID: "b", Label: "B"}, {ID: "a", Label: "A \"q\""}}
	edges := []Edge{{From: "a", To: "b"}, {From: "a", To: "missing"}}
	cases := map[string]struct {
		d   Diagram
		src string
	}{
		"flowchart": {FlowchartDiagram("LR", nodes, edges), Flowchart("LR", nodes, edges)},
		"nested": {
			NestedFlowchartDiagram("LR", []Group{{ID: "G", Label: "g"}, {ID: "H", Label: "h", Parent: "G"}}, []GroupedNode{{Node: Node{ID: "a", Label: "A"}, Group: "H"}, {Node: Node{ID: "b", Label: "B"}}}, edges),
			NestedFlowchart("LR", []Group{{ID: "G", Label: "g"}, {ID: "H", Label: "h", Parent: "G"}}, []GroupedNode{{Node: Node{ID: "a", Label: "A"}, Group: "H"}, {Node: Node{ID: "b", Label: "B"}}}, edges),
		},
		"er": {
			ERDiagramOf([]Entity{{ID: "t1", Label: "users", Attributes: []Attribute{{Type: "int", Name: "id", Key: "PK"}, {Type: "text", Name: "name"}}}, {ID: "t2", Label: "orders"}}, []Relation{{From: "t2", To: "t1", Label: "user_id"}}),
			ERDiagram([]Entity{{ID: "t1", Label: "users", Attributes: []Attribute{{Type: "int", Name: "id", Key: "PK"}, {Type: "text", Name: "name"}}}, {ID: "t2", Label: "orders"}}, []Relation{{From: "t2", To: "t1", Label: "user_id"}}),
		},
		"class": {
			ClassDiagramOf([]Class{{ID: "x", Label: "X"}, {ID: "y", Label: "Y"}}, []ClassRelation{{From: "x", To: "y", Kind: "field", Label: "f"}}),
			ClassDiagram([]Class{{ID: "x", Label: "X"}, {ID: "y", Label: "Y"}}, []ClassRelation{{From: "x", To: "y", Kind: "field", Label: "f"}}),
		},
		"sequence": {
			SequenceDiagramOf([]Participant{{ID: "h", Label: "Handler"}, {ID: "s", Label: "Store"}}, []Message{{From: "h", To: "s", Label: "Get"}, {From: "s", Note: "note"}}),
			SequenceDiagram([]Participant{{ID: "h", Label: "Handler"}, {ID: "s", Label: "Store"}}, []Message{{From: "h", To: "s", Label: "Get"}, {From: "s", Note: "note"}}),
		},
	}
	for name, c := range cases {
		if got := c.d.Source(); got != c.src {
			t.Errorf("%s: joined lines differ from the description:\n%q\n%q", name, got, c.src)
		}
	}
}

func TestDiagramValue_Owners(t *testing.T) {
	// 両端のどちらかがない矢印は行にも現れない
	d := FlowchartDiagram("LR", []Node{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, []Edge{{From: "a", To: "b"}, {From: "a", To: "missing"}})
	var edges int
	for _, l := range d.Lines {
		if l.From != "" {
			edges++
			if l.From != "n0" || l.To != "n1" {
				t.Errorf("edge line = %+v", l)
			}
		}
	}
	if edges != 1 {
		t.Errorf("edge lines = %d, want 1", edges)
	}

	// 入れ子の枠：開きと閉じが同じ枠の名前を持ち、親が記録される
	nd := NestedFlowchartDiagram("LR", []Group{{ID: "G", Label: "g"}, {ID: "H", Label: "h", Parent: "G"}}, []GroupedNode{{Node: Node{ID: "a", Label: "A"}, Group: "H"}}, nil)
	open, close := map[string]int{}, map[string]int{}
	for _, l := range nd.Lines {
		switch l.Mark {
		case "open":
			open[l.Group]++
		case "close":
			close[l.Group]++
		}
	}
	if open["g0"] != 1 || close["g0"] != 1 || open["g1"] != 1 || close["g1"] != 1 {
		t.Errorf("open = %v, close = %v", open, close)
	}
	if len(nd.Groups) != 2 || nd.Groups[1].Alias != "g1" || nd.Groups[1].Parent != "g0" || nd.Nodes[0].Group != "g1" {
		t.Errorf("groups = %+v, nodes = %+v", nd.Groups, nd.Nodes)
	}

	// ER 図：一つのエンティティの属性の行はすべて同じノードの持ち主
	er := ERDiagramOf([]Entity{{ID: "t1", Label: "users", Attributes: []Attribute{{Type: "int", Name: "id"}, {Type: "text", Name: "name"}}}}, nil)
	for _, l := range er.Lines[1:] {
		if l.Node != "e0" {
			t.Errorf("entity line %q has owner %q", l.Text, l.Node)
		}
	}
	if len(er.Lines) != 5 {
		t.Errorf("lines = %d, want 5", len(er.Lines))
	}

	// シーケンス図：呼び出しの行には持ち主が付かない
	sq := SequenceDiagramOf([]Participant{{ID: "h", Label: "H"}, {ID: "s", Label: "S"}}, []Message{{From: "h", To: "s", Label: "Get"}})
	last := sq.Lines[len(sq.Lines)-1]
	if last.Node != "" || last.From != "" || last.To != "" {
		t.Errorf("call line has an owner: %+v", last)
	}
	if sq.Lines[1].Node != "p0" || sq.Lines[2].Node != "p1" {
		t.Errorf("participant lines = %+v", sq.Lines[1:3])
	}
}

func TestDiagramValue_OrderIndependent(t *testing.T) {
	a := FlowchartDiagram("LR", []Node{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, []Edge{{From: "a", To: "b"}})
	b := FlowchartDiagram("LR", []Node{{ID: "b", Label: "B"}, {ID: "a", Label: "A"}}, []Edge{{From: "a", To: "b"}})
	if !reflect.DeepEqual(a, b) {
		t.Errorf("the order of the nodes must not change the value:\n%+v\n%+v", a, b)
	}
}
