package render

import (
	"testing"
	"time"

	"github.com/yito0000/repowiki/internal/platform/vcs"
)

func TestPkgsiteURL(t *testing.T) {
	tagged := vcs.Info{Tags: []string{"v1.2.3"}, Commit: "0123456789abcdef0123", CommitTime: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	untagged := vcs.Info{Commit: "0123456789abcdef0123", CommitTime: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	cases := []struct {
		name     string
		opts     PkgsiteOptions
		mod, dir string
		pkg      string
		info     vcs.Info
		want     string
	}{
		{"public host with tag", PkgsiteOptions{}, "github.com/x/y", ".", "github.com/x/y/pkg", tagged, "https://pkg.go.dev/github.com/x/y/pkg@v1.2.3"},
		{"untagged commit", PkgsiteOptions{}, "github.com/x/y", ".", "github.com/x/y/pkg", untagged, ""},
		{"internal host", PkgsiteOptions{}, "git.internal.example/x/y", ".", "git.internal.example/x/y/pkg", tagged, ""},
		{"never on public host", PkgsiteOptions{Mode: "never"}, "github.com/x/private", ".", "github.com/x/private/pkg", tagged, ""},
		{"always on internal host", PkgsiteOptions{Mode: "always"}, "git.internal.example/x/y", ".", "git.internal.example/x/y", tagged, "https://pkg.go.dev/git.internal.example/x/y@v1.2.3"},
		{"internal pkgsite", PkgsiteOptions{Mode: "https://pkgsite.internal.example/"}, "git.internal.example/x/y", ".", "git.internal.example/x/y", tagged, "https://pkgsite.internal.example/git.internal.example/x/y@v1.2.3"},
		{"pseudo version", PkgsiteOptions{PseudoVersion: true}, "github.com/x/y", ".", "github.com/x/y", untagged, "https://pkg.go.dev/github.com/x/y@v0.0.0-20260102030405-0123456789ab"},
		{"pseudo version v2", PkgsiteOptions{PseudoVersion: true}, "github.com/x/y/v2", ".", "github.com/x/y/v2", untagged, "https://pkg.go.dev/github.com/x/y/v2@v2.0.0-20260102030405-0123456789ab"},
		{"submodule tag", PkgsiteOptions{}, "github.com/x/y/tools", "tools", "github.com/x/y/tools", vcs.Info{Tags: []string{"tools/v0.4.0", "v1.2.3"}}, "https://pkg.go.dev/github.com/x/y/tools@v0.4.0"},
		{"major version mismatch", PkgsiteOptions{}, "github.com/x/y/v2", ".", "github.com/x/y/v2", tagged, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := pkgsiteURL(tc.opts, tc.mod, tc.dir, tc.pkg, tc.info); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPagePaths(t *testing.T) {
	if got := ModulePagePath("example.com/mod"); got != "modules/example.com/mod/index.md" {
		t.Error(got)
	}
	if got := PackagePagePath("example.com/mod", "example.com/mod"); got != "modules/example.com/mod/pkg/index.md" {
		t.Error(got)
	}
	if got := PackagePagePath("example.com/mod", "example.com/mod/internal/core"); got != "modules/example.com/mod/pkg/internal/core/index.md" {
		t.Error(got)
	}
	l := linker{repoRoot: "/repo", outDir: "/repo/wiki"}
	if got := l.page("modules/example.com/mod/pkg/internal/core/index.md", "modules/example.com/mod/index.md"); got != "../../../index.md" {
		t.Errorf("page link = %s", got)
	}
	if got := l.source("modules/example.com/mod/pkg/index.md", "core/run.go", 12); got != "../../../../../core/run.go#L12" {
		t.Errorf("source link = %s", got)
	}
}
