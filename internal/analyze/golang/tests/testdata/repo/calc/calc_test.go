package calc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRun(t *testing.T) {
	t.Parallel()
	if Run() != 1 {
		t.Fatal("bad")
	}
}

func TestParse(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"a", 1},
		{"ab", 2},
		{"abc", 3},
	}
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) {
			if got, _ := Parse(c.in); got != c.want {
				t.Errorf("got %d", got)
			}
		})
	}
}

func TestMap(t *testing.T) {
	for name, c := range map[string]struct{ in string }{"empty": {""}, "one": {"a"}} {
		t.Run(name, func(t *testing.T) { Parse(c.in) })
	}
}

type helperCase struct{ in string }

func runCases(t *testing.T, cases []helperCase) {
	for _, c := range cases {
		t.Run(c.in, func(t *testing.T) { Parse(c.in) })
	}
}

func TestHelper(t *testing.T) {
	runCases(t, []helperCase{{"a"}, {"b"}})
}

var pkgCases = []struct {
	in   string
	want int
}{{"x", 1}, {"yy", 2}, {"zzz", 3}}

func TestPkgVar(t *testing.T) {
	for _, tc := range pkgCases {
		t.Run(tc.in, func(t *testing.T) {})
	}
}

func TestGolden(t *testing.T) {
	os.ReadFile("testdata/golden.txt")
	os.ReadFile(filepath.Join("testdata", "other.txt"))
}

func BenchmarkRun(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Run()
	}
}

func FuzzParse(f *testing.F) {
	f.Fuzz(func(t *testing.T, s string) { Parse(s) })
}

func Testify() {}
