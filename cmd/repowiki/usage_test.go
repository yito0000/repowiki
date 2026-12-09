package main

import (
	"regexp"
	"strings"
	"testing"
)

// TestUsage_ListsEveryFlag は、各コマンドの -h の先頭にある手書きの usage の行が、
// FlagSet に定義したフラグをすべて載せていることを確かめる。
// フラグを足して usage の定数を直し忘れると、ここで落ちる。
func TestUsage_ListsEveryFlag(t *testing.T) {
	flagLine := regexp.MustCompile(`^  -(\S+)`)
	for _, cmd := range []string{"generate", "check", "html"} {
		t.Run(cmd, func(t *testing.T) {
			code, _, stderr := runCLI(cmd, "-h")
			if code != exitOK {
				t.Fatalf("exit code = %d, want %d\n%s", code, exitOK, stderr)
			}
			var synopsis strings.Builder
			var flags []string
			for _, line := range strings.Split(stderr, "\n") {
				if m := flagLine.FindStringSubmatch(line); m != nil {
					flags = append(flags, m[1])
					continue
				}
				if len(flags) == 0 {
					synopsis.WriteString(line + "\n")
				}
			}
			if len(flags) == 0 {
				t.Fatalf("no flag defaults in -h output:\n%s", stderr)
			}
			for _, name := range flags {
				if !regexp.MustCompile(`--` + regexp.QuoteMeta(name) + `\b`).MatchString(synopsis.String()) {
					t.Errorf("usage of %s does not mention --%s:\n%s", cmd, name, synopsis.String())
				}
			}
		})
	}
}
