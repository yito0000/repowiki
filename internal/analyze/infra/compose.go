package infra

import (
	"fmt"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/yito0000/repowiki/internal/graph"
)

// composeFiles は Compose が既定で読むファイルの名前。
var composeFiles = map[string]bool{"docker-compose.yml": true, "docker-compose.yaml": true, "compose.yml": true, "compose.yaml": true}

type composeService struct {
	node      graph.Node
	dependsOn []string
}

// readCompose は Compose のファイルのサービスと depends_on を読む。
func readCompose(rel string, data []byte) ([]*composeService, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("top level must be a mapping")
	}
	services := lookup(doc.Content[0], "services")
	if services == nil || services.Kind != yaml.MappingNode {
		return nil, nil
	}
	var out []*composeService
	for i := 0; i+1 < len(services.Content); i += 2 {
		k, v := services.Content[i], services.Content[i+1]
		d := &graph.InfraResourceData{System: graph.InfraCompose, Kind: "service", Name: k.Value}
		s := &composeService{}
		attrs := map[string]string{}
		if n := lookup(v, "image"); n != nil {
			attrs["image"] = n.Value
		}
		if n := lookup(v, "build"); n != nil {
			if n.Kind == yaml.ScalarNode {
				attrs["build"] = n.Value
			} else if c := lookup(n, "context"); c != nil {
				attrs["build"] = c.Value
			}
		}
		if n := lookup(v, "ports"); n != nil && n.Kind == yaml.SequenceNode {
			var ports []string
			for _, p := range n.Content {
				if p.Kind == yaml.ScalarNode {
					ports = append(ports, p.Value)
				} else if t := lookup(p, "target"); t != nil {
					ports = append(ports, t.Value)
				}
			}
			attrs["ports"] = strings.Join(ports, ", ")
		}
		if n := lookup(v, "depends_on"); n != nil {
			switch n.Kind {
			case yaml.SequenceNode:
				for _, c := range n.Content {
					s.dependsOn = append(s.dependsOn, c.Value)
				}
			case yaml.MappingNode:
				for j := 0; j+1 < len(n.Content); j += 2 {
					s.dependsOn = append(s.dependsOn, n.Content[j].Value)
				}
			}
			sort.Strings(s.dependsOn)
		}
		if len(attrs) > 0 {
			d.Attributes = attrs
		}
		s.node = graph.Node{ID: graph.ComposeID(rel, k.Value), Kind: graph.KindInfraResource, Name: k.Value, Location: graph.Location{File: rel, StartLine: k.Line, EndLine: endLine(v)}, Data: d}
		out = append(out, s)
	}
	return out, nil
}

func lookup(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func endLine(n *yaml.Node) int {
	last := n.Line
	for _, c := range n.Content {
		last = max(last, endLine(c))
	}
	return last
}
