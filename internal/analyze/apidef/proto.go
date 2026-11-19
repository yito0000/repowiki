package apidef

import (
	"bytes"
	"sort"
	"strings"

	"github.com/emicklei/proto"

	"github.com/yito0000/repowiki/internal/graph"
)

// parseProto は .proto のサービスのメソッドをノードにする。import は辿らず、型の解決もしない。
func parseProto(rel string, data []byte) ([]graph.Node, error) {
	def, err := proto.NewParser(bytes.NewReader(data)).Parse()
	if err != nil {
		return nil, err
	}
	pkg := ""
	var out []graph.Node
	proto.Walk(def,
		proto.WithPackage(func(p *proto.Package) { pkg = p.Name }),
		proto.WithService(func(s *proto.Service) {
			for _, e := range s.Elements {
				rpc, ok := e.(*proto.RPC)
				if !ok {
					continue
				}
				d := &graph.RPCMethodData{File: rel, Package: pkg, Service: s.Name, Method: rpc.Name,
					Request: rpc.RequestType, Response: rpc.ReturnsType, StreamsRequest: rpc.StreamsRequest, StreamsResponse: rpc.StreamsReturns}
				if rpc.Comment != nil {
					d.Comment = strings.TrimSpace(strings.Join(rpc.Comment.Lines, "\n"))
				}
				out = append(out, graph.Node{ID: graph.RPCMethodID(rel, s.Name, rpc.Name), Kind: graph.KindRPCMethod, Name: s.Name + "." + rpc.Name,
					Location: graph.Location{File: rel, StartLine: rpc.Position.Line}, Data: d})
			}
		}),
	)
	// package 文がサービスの後にあっても同じ値にする
	for _, n := range out {
		n.Data.(*graph.RPCMethodData).Package = pkg
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
