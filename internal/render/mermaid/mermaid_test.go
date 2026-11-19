package mermaid

import "testing"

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
