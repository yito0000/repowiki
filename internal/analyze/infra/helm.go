package infra

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/yito0000/repowiki/internal/graph"
)

var (
	templateKind = regexp.MustCompile(`(?m)^kind:\s*(\S+)`)
	templateName = regexp.MustCompile(`(?m)^\s{2}name:\s*(.+?)\s*$`)
)

// readChart は Helm のチャートを、テンプレートを描画せずに読む。values.yaml の値（二段めまでの定数）と、
// テンプレートに書かれたリソースの種類と名前（{{ }} を含む値は描画していないまま）を属性にする。
func readChart(dir string, chartYAML, values []byte, templates map[string][]byte) graph.Node {
	var chart struct {
		Name    string `yaml:"name"`
		Version string `yaml:"version"`
	}
	yaml.Unmarshal(chartYAML, &chart)
	name := chart.Name
	if name == "" {
		name = path.Base(dir)
	}
	d := &graph.InfraResourceData{System: graph.InfraHelm, Kind: "chart", Name: name, NotRendered: true}
	attrs := map[string]string{}
	if chart.Version != "" {
		attrs["version"] = chart.Version
	}
	var vals map[string]any
	if yaml.Unmarshal(values, &vals) == nil {
		for k, v := range vals {
			switch x := v.(type) {
			case map[string]any:
				for k2, v2 := range x {
					if s, ok := scalar(v2); ok {
						attrs["values."+k+"."+k2] = s
					}
				}
			default:
				if s, ok := scalar(x); ok {
					attrs["values."+k] = s
				}
			}
		}
	}
	if len(attrs) > 0 {
		d.Attributes = attrs
	}
	var files []string
	for f := range templates {
		files = append(files, f)
	}
	sort.Strings(files)
	for _, f := range files {
		for _, doc := range strings.Split(string(templates[f]), "\n---") {
			k := templateKind.FindStringSubmatch(doc)
			if k == nil {
				continue
			}
			t := graph.HelmTemplate{File: f, Kind: k[1]}
			if n := templateName.FindStringSubmatch(doc); n != nil {
				t.Name = n[1]
			}
			d.Templates = append(d.Templates, t)
		}
	}
	return graph.Node{ID: graph.HelmChartID(dir), Kind: graph.KindInfraResource, Name: name, Location: graph.Location{File: path.Join(dir, "Chart.yaml"), StartLine: 1}, Data: d}
}

func scalar(v any) (string, bool) {
	switch v.(type) {
	case string, int, int64, float64, bool:
		return fmt.Sprint(v), true
	}
	return "", false
}
