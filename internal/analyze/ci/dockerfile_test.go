package ci

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func TestParseDockerfile_MultiStage(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "docker", "Dockerfile"))
	if err != nil {
		t.Fatal(err)
	}
	df := parseDockerfile("Dockerfile", data)
	if len(df.stages) != 2 {
		t.Fatalf("stages = %+v", df.stages)
	}
	build, final := df.stages[0], df.stages[1]
	if build.ID != "docker:Dockerfile#build" || final.ID != "docker:Dockerfile#1" || df.final != final.ID {
		t.Errorf("ids = %s, %s, final %s", build.ID, final.ID, df.final)
	}
	bd, _ := graph.Data[*graph.DockerStageData](build)
	if bd.Base != "golang:1.25" || bd.Final || bd.Name != "build" {
		t.Errorf("build = %+v", bd)
	}
	if build.Location.StartLine != 2 || build.Location.EndLine != 6 {
		t.Errorf("build location = %+v", build.Location)
	}
	fd, _ := graph.Data[*graph.DockerStageData](final)
	if !fd.Final || fd.Entrypoint != `["/app"]` || !reflect.DeepEqual(fd.Artifacts, []string{"/app"}) || !reflect.DeepEqual(fd.CopyFrom, []string{"build"}) {
		t.Errorf("final = %+v", fd)
	}
	if !reflect.DeepEqual(fd.Expose, []string{"8080"}) {
		t.Errorf("expose = %v", fd.Expose)
	}
	if len(df.edges) != 1 || df.edges[0] != (graph.Edge{From: final.ID, To: build.ID, Kind: graph.EdgeBuilds}) {
		t.Errorf("edges = %+v", df.edges)
	}
}

func TestIsDockerfile(t *testing.T) {
	for name, want := range map[string]bool{
		"Dockerfile": true, "dockerfile": true, "Dockerfile.dev": true, "app.Dockerfile": true, "api.dockerfile": true,
		"dockerfile.go": false, "dockerfile_test.go": false, "Dockerfile.md": false, "docker-compose.yml": false,
	} {
		if got := isDockerfile(name); got != want {
			t.Errorf("isDockerfile(%q) = %v, want %v", name, got, want)
		}
	}
}
