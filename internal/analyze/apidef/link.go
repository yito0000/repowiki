package apidef

import (
	"regexp"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
)

// paramRe はパスのパラメータ（{id}、:id、{id...}、chi の {id:[0-9]+}、gin と echo のワイルドカード *filepath）。
// 名前のない *（前置きによる登録の表記）はパラメータとみなさない。
var paramRe = regexp.MustCompile(`\{[^}]*\}|:[A-Za-z_][A-Za-z0-9_]*|\*[A-Za-z_][A-Za-z0-9_]*`)

// NormalizePath はパスのパラメータの名前と末尾の / の違いを無視して比べられる形にする。
func NormalizePath(p string) string {
	p = paramRe.ReplaceAllString(p, "{}")
	if len(p) > 1 {
		p = strings.TrimRight(p, "/")
	}
	return p
}

// Link は、OpenAPI のオペレーションからメソッドとパスが一致するエンドポイントへ、
// .proto のメソッドから名前が一致する gRPC のサービスへ、specifies の辺を張る。
// メソッドが ANY のエンドポイントは、どのメソッドのオペレーションとも結ぶ。
func Link(g *graph.Graph) {
	type key struct{ method, path string }
	endpoints := map[key][]string{}
	for _, n := range g.NodesOfKind(graph.KindEndpoint) {
		d, ok := graph.Data[*graph.EndpointData](n)
		if !ok {
			continue
		}
		k := key{d.Method, NormalizePath(d.Path)}
		endpoints[k] = append(endpoints[k], n.ID)
	}
	for _, op := range g.NodesOfKind(graph.KindAPIOperation) {
		d, ok := graph.Data[*graph.APIOperationData](op)
		if !ok {
			continue
		}
		p := NormalizePath(d.Path)
		for _, m := range []string{d.Method, "ANY"} {
			for _, id := range endpoints[key{m, p}] {
				g.AddEdge(graph.Edge{From: op.ID, To: id, Kind: graph.EdgeSpecifies})
			}
		}
	}
	services := map[string][]string{}
	for _, n := range g.NodesOfKind(graph.KindService) {
		if d, ok := graph.Data[*graph.ServiceData](n); ok {
			services[d.Name] = append(services[d.Name], n.ID)
		}
	}
	for _, m := range g.NodesOfKind(graph.KindRPCMethod) {
		d, ok := graph.Data[*graph.RPCMethodData](m)
		if !ok {
			continue
		}
		for _, id := range services[d.Service] {
			g.AddEdge(graph.Edge{From: m.ID, To: id, Kind: graph.EdgeSpecifies})
		}
	}
}
