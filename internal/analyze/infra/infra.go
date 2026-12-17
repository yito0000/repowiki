// Package infra は IaC の定義（Terraform、Kubernetes のマニフェスト、Compose、Helm のチャート）を読み、
// リソースとリソース間の参照を構造グラフに入れる。リポジトリにある定義だけを根拠にし、実環境にもネットワークにも出ない。
// 外部の Terraform のモジュールは展開せず呼び出しのノードとして残し、Helm のテンプレートは描画しない。
package infra

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/repofs"
)

// skipDirs は降りないディレクトリ。.terraform は terraform init が取得したモジュールとプロバイダを置く。
var skipDirs = map[string]bool{"vendor": true, "testdata": true, "node_modules": true, ".terraform": true}

// Analyze は repoRoot の IaC の定義を読み、g にノードと辺を足す。outDir（repowiki の出力先）の下は読まない。
func Analyze(repoRoot, outDir string, g *graph.Graph, warn func(string)) error {
	if warn == nil {
		warn = func(string) {}
	}
	var tfFiles, tfvars, yamls []string
	charts := map[string]bool{}
	err := filepath.WalkDir(repoRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrPermission) || (p == repoRoot && errors.Is(err, fs.ErrNotExist)) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			if p == repoRoot {
				return nil
			}
			if name := d.Name(); skipDirs[name] || strings.HasPrefix(name, ".") || (outDir != "" && samePath(p, outDir)) {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(repoRoot, p)
		rel = filepath.ToSlash(rel)
		name := d.Name()
		switch {
		case strings.HasSuffix(name, ".tf"):
			tfFiles = append(tfFiles, rel)
		case strings.HasSuffix(name, ".tfvars"):
			tfvars = append(tfvars, rel)
		case name == "Chart.yaml":
			charts[path.Dir(rel)] = true
		case strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml"):
			yamls = append(yamls, rel)
		}
		return nil
	})
	if err != nil {
		return err
	}
	read := func(rel string) ([]byte, error) { return repofs.ReadFile(repoRoot, rel) }
	var nodes []graph.Node
	var edges []graph.Edge

	// Terraform：.tf を持つディレクトリごとに一つのモジュール
	byDir := map[string][]string{}
	for _, f := range tfFiles {
		byDir[path.Dir(f)] = append(byDir[path.Dir(f)], f)
	}
	varsByDir := map[string][]string{}
	for _, f := range tfvars {
		// いちばん近い祖先のモジュールの環境にする
		for dir := path.Dir(f); ; dir = path.Dir(dir) {
			if _, ok := byDir[dir]; ok {
				varsByDir[dir] = append(varsByDir[dir], f)
				break
			}
			if dir == "." || dir == "/" {
				break
			}
		}
	}
	for _, dir := range sortedKeys(byDir) {
		m, err := readTerraform(repoRoot, dir, byDir[dir], varsByDir[dir], warn)
		if err != nil {
			return err
		}
		addrs := map[string]string{}
		for _, r := range m.resources {
			nodes = append(nodes, r.node)
			addrs[r.node.Name] = r.node.ID
		}
		for _, c := range m.calls {
			nodes = append(nodes, c)
			addrs[c.Name] = c.ID
		}
		for _, r := range m.resources {
			for _, ref := range r.refs {
				if to, ok := addrs[ref]; ok && to != r.node.ID {
					edges = append(edges, graph.Edge{From: r.node.ID, To: to, Kind: graph.EdgeInfraRef})
				}
			}
		}
	}

	// Helm のチャート
	inChart := func(rel string) bool {
		for dir := path.Dir(rel); ; dir = path.Dir(dir) {
			if charts[dir] {
				return true
			}
			if dir == "." || dir == "/" {
				return false
			}
		}
	}
	for _, dir := range sortedKeys(charts) {
		chartYAML, _ := read(path.Join(dir, "Chart.yaml"))
		values, _ := read(path.Join(dir, "values.yaml"))
		templates := map[string][]byte{}
		for _, f := range yamls {
			if strings.HasPrefix(f, dir+"/templates/") {
				if data, err := read(f); err == nil {
					templates[f] = data
				}
			}
		}
		nodes = append(nodes, readChart(dir, chartYAML, values, templates))
	}

	// Compose と Kustomize
	var services []*composeService
	patchFiles := map[string]bool{}
	var overlays []*overlay
	var manifests []string
	for _, f := range yamls {
		if inChart(f) {
			continue
		}
		base := path.Base(f)
		data, err := read(f)
		if errors.Is(err, repofs.ErrOutside) {
			continue // 外を指すリンクは読まない。警告は cmd/repowiki がまとめて出す
		}
		if err != nil {
			return err
		}
		switch {
		case composeFiles[base]:
			s, err := readCompose(f, data)
			if err != nil {
				warn(fmt.Sprintf("%s: %v; the file is skipped", f, err))
				continue
			}
			services = append(services, s...)
		case isKustomization(base):
			patches, ov := readKustomization(path.Dir(f), data, read)
			for _, p := range patches {
				patchFiles[p] = true
			}
			if ov != nil {
				overlays = append(overlays, ov)
			}
		default:
			manifests = append(manifests, f)
		}
	}
	for _, s := range services {
		nodes = append(nodes, s.node)
		for _, dep := range s.dependsOn {
			edges = append(edges, graph.Edge{From: s.node.ID, To: graph.ComposeID(s.node.Location.File, dep), Kind: graph.EdgeInfraRef})
		}
	}

	// Kubernetes のマニフェスト
	var k8s []*k8sResource
	for _, f := range manifests {
		if patchFiles[f] {
			continue
		}
		data, err := read(f)
		if errors.Is(err, repofs.ErrOutside) {
			continue
		}
		if err != nil {
			return err
		}
		k8s = append(k8s, readManifests(f, data)...)
	}
	for _, ov := range overlays {
		ov.apply(k8s)
	}
	for _, r := range k8s {
		nodes = append(nodes, r.node)
	}
	ns := func(r *k8sResource) string {
		if r.data.Namespace == "" {
			return "default"
		}
		return r.data.Namespace
	}
	for _, svc := range k8s {
		if svc.data.Kind == "Service" && len(svc.selector) > 0 {
			for _, w := range k8s {
				if workloadKinds[w.data.Kind] && ns(w) == ns(svc) && matches(svc.selector, w.data.Labels) {
					edges = append(edges, graph.Edge{From: svc.node.ID, To: w.node.ID, Kind: graph.EdgeSelects})
				}
			}
		}
		if svc.data.Kind == "Ingress" {
			for _, name := range svc.backends {
				for _, s := range k8s {
					if s.data.Kind == "Service" && s.data.Name == name && ns(s) == ns(svc) {
						edges = append(edges, graph.Edge{From: svc.node.ID, To: s.node.ID, Kind: graph.EdgeInfraRef})
					}
				}
			}
		}
	}

	for _, n := range nodes {
		if err := g.AddNode(n); err != nil {
			warn(fmt.Sprintf("%s: %s is defined more than once; the first definition is used", n.Location.File, n.Name))
		}
	}
	for _, e := range edges {
		if _, ok := g.Node(e.To); ok {
			g.AddEdge(e)
		}
	}
	return nil
}

// matches はラベルが selector のすべてを含むかを返す。
func matches(selector, labels map[string]string) bool {
	for k, v := range selector {
		if labels[k] != v {
			return false
		}
	}
	return true
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func samePath(a, b string) bool {
	aa, err1 := filepath.Abs(a)
	bb, err2 := filepath.Abs(b)
	return err1 == nil && err2 == nil && strings.EqualFold(filepath.Clean(aa), filepath.Clean(bb))
}
