package htmlview

import "testing"

func TestInline(t *testing.T) {
	var got []string
	record := func(target string) string {
		got = append(got, target)
		return "X:" + target
	}
	cases := []struct{ in, want string }{
		{"`a|b`", "<code>a|b</code>"},
		{`a \| b \# c`, "a | b # c"},
		{"[x](../index.md)", `<a href="X:../index.md">x</a>`},
		{"<script>alert(1)</script>", "&lt;script&gt;alert(1)&lt;/script&gt;"},
		{"![a](b.png)", "![a](b.png)"},
		{"**bold** and `` a`b ``", "<strong>bold</strong> and <code>a`b</code>"},
		{"[`f[]`](f.go#L3)、[y](y.md)", `<a href="X:f.go#L3"><code>f[]</code></a>、<a href="X:y.md">y</a>`},
		{"unclosed [x](y", "unclosed [x](y"},
	}
	for _, c := range cases {
		if out := Inline(c.in, record); out != c.want {
			t.Errorf("Inline(%q) = %q, want %q", c.in, out, c.want)
		}
	}
	if len(got) == 0 || got[0] != "../index.md" {
		t.Errorf("link targets = %v", got)
	}
	for _, g := range got {
		if g == "b.png" {
			t.Error("an image must not be treated as a link")
		}
	}
}
