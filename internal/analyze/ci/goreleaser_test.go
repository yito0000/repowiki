package ci

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func TestParseGoReleaser(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "goreleaser", ".goreleaser.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	n, err := parseGoReleaser(".goreleaser.yaml", data)
	if err != nil {
		t.Fatal(err)
	}
	g := graph.New()
	g.AddNode(n) // 並べ替えは登録時に行う
	n, _ = g.Node(graph.ReleaseTargetID(".goreleaser.yaml"))
	d, _ := graph.Data[*graph.ReleaseTargetData](n)
	if !reflect.DeepEqual(d.GOOS, []string{"darwin", "linux", "windows"}) || !reflect.DeepEqual(d.GOARCH, []string{"amd64", "arm64"}) {
		t.Errorf("targets = %v %v", d.GOOS, d.GOARCH)
	}
	if !reflect.DeepEqual(d.Formats, []string{"tar.gz", "zip"}) || !reflect.DeepEqual(d.Binaries, []string{"app"}) {
		t.Errorf("formats = %v, binaries = %v", d.Formats, d.Binaries)
	}
	want := []graph.ReleaseDestination{
		{Kind: "brew", Target: "example/homebrew-tap"},
		{Kind: "docker", Target: "ghcr.io/example/app:{{ .Version }}"},
		{Kind: "release", Target: "github:example/app"},
	}
	if !reflect.DeepEqual(d.Destinations, want) {
		t.Errorf("destinations = %+v", d.Destinations)
	}
}

func TestParseGoReleaser_Invalid(t *testing.T) {
	if _, err := parseGoReleaser(".goreleaser.yaml", []byte("- a\n- b\n")); err == nil {
		t.Error("a sequence at the top level must be an error")
	}
}
