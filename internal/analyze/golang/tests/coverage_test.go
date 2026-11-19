package tests

import "testing"

func TestParseProfile(t *testing.T) {
	data := []byte("mode: set\n" +
		"example.com/tt/calc/calc.go:7.25,7.38 1 1\n" +
		"example.com/tt/calc/calc.go:10.35,11.18 1 0\n" +
		"example.com/tt/calc/calc.go:10.35,11.18 1 1\n" +
		"example.com/tt/calc/calc.go:14.2,14.19 2 0\n")
	got, err := ParseProfile(data)
	if err != nil {
		t.Fatal(err)
	}
	c := got["example.com/tt/calc"]
	if c.Statements != 4 || c.Covered != 2 || c.Percent() != 50 {
		t.Errorf("coverage = %+v", c)
	}
	if _, err := ParseProfile([]byte("mode: set\nbroken\n")); err == nil {
		t.Error("want error for a broken line")
	}
}
