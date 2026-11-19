package infra

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/yito0000/repowiki/internal/graph"
)

// workloadKinds はラベルセレクタで選ばれるワークロードの種類。
var workloadKinds = map[string]bool{"Deployment": true, "StatefulSet": true, "DaemonSet": true, "ReplicaSet": true, "Pod": true, "Job": true, "CronJob": true}

type k8sResource struct {
	node graph.Node
	data *graph.InfraResourceData
	// selector は Service のラベルセレクタ。backends は Ingress が向ける Service の名前。
	selector map[string]string
	backends []string
}

// manifest はリソースの文書を読むための形。
type manifest struct {
	APIVersion string         `yaml:"apiVersion"`
	Kind       string         `yaml:"kind"`
	Metadata   metadata       `yaml:"metadata"`
	Spec       map[string]any `yaml:"spec"`
	line       int
}

type metadata struct {
	Name      string            `yaml:"name"`
	Namespace string            `yaml:"namespace"`
	Labels    map[string]string `yaml:"labels"`
}

// readDocs は YAML の複数の文書を読む。読めない文書があればそこで止め、それまでの文書を返す。
func readDocs(data []byte) []manifest {
	var out []manifest
	dec := yaml.NewDecoder(bytes.NewReader(data))
	for {
		var n yaml.Node
		if err := dec.Decode(&n); err != nil {
			if !errors.Is(err, io.EOF) {
				return out
			}
			return out
		}
		var m manifest
		if err := n.Decode(&m); err != nil {
			continue
		}
		m.line = n.Line
		if len(n.Content) > 0 {
			m.line = n.Content[0].Line
		}
		out = append(out, m)
	}
}

// readManifests は Kubernetes のマニフェストのリソースを読む。apiVersion、kind、metadata.name のない文書は無視する。
func readManifests(rel string, data []byte) []*k8sResource {
	var out []*k8sResource
	for _, m := range readDocs(data) {
		if m.APIVersion == "" || m.Kind == "" || m.Metadata.Name == "" {
			continue
		}
		d := &graph.InfraResourceData{System: graph.InfraKubernetes, Kind: m.Kind, Name: m.Metadata.Name, Namespace: m.Metadata.Namespace, Labels: m.Metadata.Labels}
		r := &k8sResource{data: d}
		attrs := map[string]string{}
		if v, ok := m.Spec["replicas"]; ok {
			attrs["replicas"] = fmt.Sprint(v)
		}
		if workloadKinds[m.Kind] {
			if tl := templateLabels(m.Spec); tl != nil {
				d.Labels = tl
			}
			if img := firstImage(m.Kind, m.Spec); img != "" {
				attrs["image"] = img
			}
		}
		switch m.Kind {
		case "Service":
			r.selector = stringMap(m.Spec["selector"])
			if t, ok := m.Spec["type"].(string); ok {
				attrs["type"] = t
			}
			var ports []string
			for _, p := range list(m.Spec["ports"]) {
				if pm, ok := p.(map[string]any); ok {
					if v, ok := pm["port"]; ok {
						ports = append(ports, fmt.Sprint(v))
					}
				}
			}
			if len(ports) > 0 {
				attrs["ports"] = strings.Join(ports, ", ")
			}
		case "Ingress":
			r.backends = ingressBackends(m.Spec)
			var hosts []string
			for _, rule := range list(m.Spec["rules"]) {
				if rm, ok := rule.(map[string]any); ok {
					if h, ok := rm["host"].(string); ok {
						hosts = append(hosts, h)
					}
				}
			}
			if len(hosts) > 0 {
				attrs["hosts"] = strings.Join(hosts, ", ")
			}
		}
		if len(attrs) > 0 {
			d.Attributes = attrs
		}
		r.node = graph.Node{ID: graph.KubernetesID(rel, m.Kind, m.Metadata.Name), Kind: graph.KindInfraResource, Name: m.Kind + "/" + m.Metadata.Name, Location: graph.Location{File: rel, StartLine: m.line}, Data: d}
		out = append(out, r)
	}
	return out
}

func list(v any) []any {
	l, _ := v.([]any)
	return l
}

func stringMap(v any) map[string]string {
	m, ok := v.(map[string]any)
	if !ok || len(m) == 0 {
		return nil
	}
	out := map[string]string{}
	for k, x := range m {
		out[k] = fmt.Sprint(x)
	}
	return out
}

func dig(m map[string]any, keys ...string) any {
	var cur any = m
	for _, k := range keys {
		mm, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = mm[k]
	}
	return cur
}

// templateLabels はワークロードの Pod のテンプレートのラベルを返す。CronJob は jobTemplate の中を見る。
func templateLabels(spec map[string]any) map[string]string {
	if l := stringMap(dig(spec, "template", "metadata", "labels")); l != nil {
		return l
	}
	return stringMap(dig(spec, "jobTemplate", "spec", "template", "metadata", "labels"))
}

func firstImage(kind string, spec map[string]any) string {
	var containers any
	switch kind {
	case "Pod":
		containers = spec["containers"]
	case "CronJob":
		containers = dig(spec, "jobTemplate", "spec", "template", "spec", "containers")
	default:
		containers = dig(spec, "template", "spec", "containers")
	}
	for _, c := range list(containers) {
		if cm, ok := c.(map[string]any); ok {
			if img, ok := cm["image"].(string); ok {
				return img
			}
		}
	}
	return ""
}

// ingressBackends は Ingress が向ける Service の名前を返す（networking.k8s.io/v1 と v1beta1 の両方の形）。
func ingressBackends(spec map[string]any) []string {
	seen := map[string]bool{}
	var out []string
	add := func(b any) {
		bm, ok := b.(map[string]any)
		if !ok {
			return
		}
		name := ""
		if s, ok := dig(bm, "service", "name").(string); ok {
			name = s
		} else if s, ok := bm["serviceName"].(string); ok {
			name = s
		}
		if name != "" && !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	add(spec["defaultBackend"])
	add(spec["backend"])
	for _, rule := range list(spec["rules"]) {
		for _, p := range list(dig(asMap(rule), "http", "paths")) {
			add(dig(asMap(p), "backend"))
		}
	}
	sort.Strings(out)
	return out
}

func asMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

// kustomization は kustomization.yaml の読む部分。
type kustomization struct {
	Resources             []string `yaml:"resources"`
	Bases                 []string `yaml:"bases"`
	PatchesStrategicMerge []string `yaml:"patchesStrategicMerge"`
	Patches               []struct {
		Path string `yaml:"path"`
	} `yaml:"patches"`
	Replicas []struct {
		Name  string `yaml:"name"`
		Count int    `yaml:"count"`
	} `yaml:"replicas"`
	Images []struct {
		Name    string `yaml:"name"`
		NewName string `yaml:"newName"`
		NewTag  string `yaml:"newTag"`
	} `yaml:"images"`
}

func isKustomization(name string) bool {
	return name == "kustomization.yaml" || name == "kustomization.yml" || name == "Kustomization"
}

// overlay は、ほかのディレクトリを resources に持つ kustomization（overlay）から読んだ差分。
type overlay struct {
	env string
	// baseDirs は元にするディレクトリ。
	baseDirs []string
	// patches はパッチのファイルの文書。
	patches  []manifest
	replicas map[string]int
	images   map[string]string // 元のイメージの名前 → 新しい名前とタグ
}

// readKustomization は kustomization を読み、パッチのファイルの位置と、overlay なら差分を返す。
func readKustomization(dir string, data []byte, read func(rel string) ([]byte, error)) ([]string, *overlay) {
	var k kustomization
	if err := yaml.Unmarshal(data, &k); err != nil {
		return nil, nil
	}
	var patchFiles []string
	for _, p := range k.PatchesStrategicMerge {
		patchFiles = append(patchFiles, path.Join(dir, p))
	}
	for _, p := range k.Patches {
		if p.Path != "" {
			patchFiles = append(patchFiles, path.Join(dir, p.Path))
		}
	}
	ov := &overlay{env: path.Base(dir), replicas: map[string]int{}, images: map[string]string{}}
	for _, r := range append(append([]string(nil), k.Resources...), k.Bases...) {
		if strings.HasSuffix(r, ".yaml") || strings.HasSuffix(r, ".yml") || strings.Contains(r, "://") {
			continue
		}
		ov.baseDirs = append(ov.baseDirs, path.Clean(path.Join(dir, r)))
	}
	if len(ov.baseDirs) == 0 {
		return patchFiles, nil
	}
	for _, f := range patchFiles {
		if data, err := read(f); err == nil {
			ov.patches = append(ov.patches, readDocs(data)...)
		}
	}
	for _, r := range k.Replicas {
		ov.replicas[r.Name] = r.Count
	}
	for _, im := range k.Images {
		v := im.NewName
		if v == "" {
			v = im.Name
		}
		if im.NewTag != "" {
			v += ":" + im.NewTag
		}
		ov.images[im.Name] = v
	}
	return patchFiles, ov
}

// apply は overlay の差分を、元にするディレクトリのリソースの環境ごとの値にする。
func (ov *overlay) apply(resources []*k8sResource) {
	for _, r := range resources {
		if !ov.covers(path.Dir(r.node.Location.File)) {
			continue
		}
		d := r.data
		if n, ok := ov.replicas[d.Name]; ok {
			d.EnvValues = append(d.EnvValues, graph.EnvValue{Env: ov.env, Attr: "replicas", Value: strconv.Itoa(n)})
		}
		for _, p := range ov.patches {
			if p.Kind != d.Kind || p.Metadata.Name != d.Name {
				continue
			}
			if v, ok := p.Spec["replicas"]; ok {
				d.EnvValues = append(d.EnvValues, graph.EnvValue{Env: ov.env, Attr: "replicas", Value: fmt.Sprint(v)})
			}
			if img := firstImage(p.Kind, p.Spec); img != "" {
				d.EnvValues = append(d.EnvValues, graph.EnvValue{Env: ov.env, Attr: "image", Value: img})
			}
		}
		if img := d.Attributes["image"]; img != "" {
			name, _, _ := strings.Cut(img, ":")
			if v, ok := ov.images[name]; ok {
				d.EnvValues = append(d.EnvValues, graph.EnvValue{Env: ov.env, Attr: "image", Value: v})
			}
		}
	}
}

func (ov *overlay) covers(dir string) bool {
	for _, b := range ov.baseDirs {
		if dir == b {
			return true
		}
	}
	return false
}
