package graph

import "testing"

func TestGraph_Outgoing(t *testing.T) {
	g := New()
	g.AddNode(Node{ID: "a", Kind: KindFunction, Name: "A"})
	g.AddNode(Node{ID: "b", Kind: KindFunction, Name: "B"})
	g.AddNode(Node{ID: "p", Kind: KindPackage, Name: "p"})
	g.AddEdge(Edge{From: "a", To: "b", Kind: EdgeCalls})
	g.AddEdge(Edge{From: "p", To: "a", Kind: EdgeContains})

	cases := []struct {
		name string
		from string
		kind EdgeKind
		want int
	}{
		{"calls from a", "a", EdgeCalls, 1},
		{"contains from a", "a", EdgeContains, 0},
		{"contains from p", "p", EdgeContains, 1},
		{"unknown node", "x", EdgeCalls, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := len(g.Outgoing(tc.from, tc.kind)); got != tc.want {
				t.Errorf("want %d, got %d", tc.want, got)
			}
		})
	}
}
