//go:build entryprobe

package golang

// 公開リポジトリのエンドポイントの一覧を書き出すテスト（記録はコミット dab4aed の openspec/changes/archive/2026-11-12-add-entrypoint-config-extraction/）。
// エンドポイントはまだどのページにも載らないので、手で数えた一覧と比べるためにこのテストで書き出す。
//
//	REPOWIKI_PROBE_REPO=<リポジトリの絶対パス> go test -tags entryprobe -run TestProbeEndpoints -v ./internal/analyze/golang/
//
// REPOWIKI_PROBE_OUT を指定すると、一覧をタブ区切りで書き出す。
// 列はメソッド、パス、ルータ、前置きを特定できない（prefix?）、import による登録の公開の判定、ハンドラ、登録の位置。
// 対象のリポジトリでは、先に go mod download を実行しておく。

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func TestProbeEndpoints(t *testing.T) {
	repo := os.Getenv("REPOWIKI_PROBE_REPO")
	if repo == "" {
		t.Skip("REPOWIKI_PROBE_REPO に解析するリポジトリの絶対パスを指定する")
	}
	res, err := Analyze(context.Background(), Options{RepoRoot: repo, Warn: func(s string) { t.Logf("警告: %s", s) }})
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, n := range res.Graph.NodesOfKind(graph.KindEndpoint) {
		d, _ := graph.Data[*graph.EndpointData](n)
		if d == nil {
			d = &graph.EndpointData{}
		}
		var handlers []string
		for _, e := range res.Graph.Outgoing(n.ID, graph.EdgeHandles) {
			handlers = append(handlers, e.To)
		}
		prefix := ""
		if d.PrefixUnknown {
			prefix = "prefix?"
		}
		loc := ""
		if n.Location.File != "" {
			loc = fmt.Sprintf("%s:%d", n.Location.File, n.Location.StartLine)
		} else if d.ViaImport {
			loc = "import " + d.Source
		}
		lines = append(lines, strings.Join([]string{d.Method, d.Path, d.Router, prefix, d.Exposure, strings.Join(handlers, ","), loc}, "\t"))
	}
	sort.Strings(lines)
	t.Logf("エンドポイント %d 件", len(lines))
	for _, l := range lines {
		t.Log(l)
	}
	if path := os.Getenv("REPOWIKI_PROBE_OUT"); path != "" {
		body := "method\tpath\trouter\tprefix\texposure\thandlers\tlocation\n" + strings.Join(lines, "\n") + "\n"
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
