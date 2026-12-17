package htmlview

import (
	"strings"
	"testing"
)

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

func TestInline_UnsafeLink(t *testing.T) {
	o := Options{RepoRoot: "/r", WikiDir: "/r/wiki", DestDir: "/r/site"}
	link := func(target string) string { return o.Link("index.md", target) }
	cases := []struct{ in, want string }{
		// リンクにできない宛先は、元の書き方のまま文字として出す
		{"[x](javascript:alert(1))", "[x](javascript:alert(1))"},
		{`[x](javascript:alert("a"))`, "[x](javascript:alert(&#34;a&#34;))"},
		{"[x](data:text/html,x)", "[x](data:text/html,x)"},
		{"[x](https://example.com)", `<a href="https://example.com">x</a>`},
		{"[x](#h)", `<a href="#h">x</a>`},
	}
	for _, c := range cases {
		if out := Inline(c.in, link); out != c.want {
			t.Errorf("Inline(%q) = %q, want %q", c.in, out, c.want)
		}
	}
	// link が nil でも、安全でないスキームはリンクにしない
	if out := Inline("[x](javascript:alert(1))", nil); strings.Contains(out, "href") {
		t.Errorf("Inline with nil link = %q", out)
	}
}
