package golang

import (
	"slices"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

// TestEntry_FlagSetNotSubcommand は、名前が空、バイナリと同じ、または定数でない FlagSet と、Parse を呼ばない FlagSet から、
// サブコマンドを作らないことを確かめる。sync は、同じ形で名前だけが違うサブコマンド。
func TestEntry_FlagSetNotSubcommand(t *testing.T) {
	g := analyzeFixture(t, "flagsets", Options{}).Graph
	var got []string
	for _, n := range g.NodesOfKind(graph.KindCommand) {
		got = append(got, n.ID)
	}
	slices.Sort(got)
	if want := []string{"cli:solo", "cli:solo sync"}; !slices.Equal(got, want) {
		t.Errorf("commands = %q, want %q", got, want)
	}
}
