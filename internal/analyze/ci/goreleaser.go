package ci

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/yito0000/repowiki/internal/graph"
)

// GoReleaser は GoReleaser を表す ReleaseTargetData.Tool の値。
const GoReleaser = "goreleaser"

// goreleaserFiles は GoReleaser が既定で読む設定ファイルの名前。
var goreleaserFiles = []string{".goreleaser.yaml", ".goreleaser.yml", "goreleaser.yaml", "goreleaser.yml"}

func isGoReleaserConfig(name string) bool { return contains(goreleaserFiles, name) }

// parseGoReleaser は GoReleaser の設定から、ビルドの対象、成果物の形式、配布先を読む。
// 書かれていない項目は空のままにし、GoReleaser の既定値で補わない。
func parseGoReleaser(rel string, data []byte) (graph.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return graph.Node{}, fmt.Errorf("invalid YAML: %w", err)
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return graph.Node{}, fmt.Errorf("top level must be a mapping")
	}
	root := doc.Content[0]
	d := &graph.ReleaseTargetData{File: rel, Tool: GoReleaser}
	add := func(dst *[]string, vs ...string) {
		for _, v := range vs {
			if v != "" && !contains(*dst, v) {
				*dst = append(*dst, v)
			}
		}
	}
	dest := func(kind, target string) {
		for _, x := range d.Destinations {
			if x.Kind == kind && x.Target == target {
				return
			}
		}
		d.Destinations = append(d.Destinations, graph.ReleaseDestination{Kind: kind, Target: target})
	}

	for _, b := range items(lookup(root, "builds")) {
		if skip := lookup(b, "skip"); skip != nil && skip.Value == "true" {
			continue
		}
		add(&d.GOOS, stringList(orEmpty(lookup(b, "goos")))...)
		add(&d.GOARCH, stringList(orEmpty(lookup(b, "goarch")))...)
		if n := lookup(b, "binary"); n != nil {
			add(&d.Binaries, n.Value)
		} else if n := lookup(b, "main"); n != nil {
			add(&d.Binaries, n.Value)
		}
	}
	for _, a := range items(lookup(root, "archives")) {
		for _, key := range []string{"format", "formats"} {
			add(&d.Formats, stringList(orEmpty(lookup(a, key)))...)
		}
		for _, o := range items(lookup(a, "format_overrides")) {
			for _, key := range []string{"format", "formats"} {
				add(&d.Formats, stringList(orEmpty(lookup(o, key)))...)
			}
		}
	}
	for _, n := range items(lookup(root, "nfpms")) {
		formats := stringList(orEmpty(lookup(n, "formats")))
		add(&d.Formats, formats...)
		dest("nfpm", strings.Join(formats, ", "))
	}
	if r := lookup(root, "release"); r != nil {
		if dis := lookup(r, "disable"); dis == nil || dis.Value != "true" {
			target := ""
			for _, host := range []string{"github", "gitlab", "gitea"} {
				if h := lookup(r, host); h != nil {
					target = host + ":" + ownerName(h)
				}
			}
			dest("release", target)
		}
	}
	for _, key := range []string{"brews", "homebrew_casks"} {
		for _, b := range items(lookup(root, key)) {
			repo := lookup(b, "repository")
			if repo == nil {
				repo = lookup(b, "tap")
			}
			dest("brew", ownerName(repo))
		}
	}
	for _, s := range items(lookup(root, "scoops")) {
		repo := lookup(s, "repository")
		if repo == nil {
			repo = lookup(s, "bucket")
		}
		dest("scoop", ownerName(repo))
	}
	for _, key := range []string{"dockers", "dockers_v2", "docker_manifests"} {
		for _, dk := range items(lookup(root, key)) {
			for _, key := range []string{"image_templates", "images", "name_template"} {
				for _, img := range stringList(orEmpty(lookup(dk, key))) {
					dest("docker", img)
				}
			}
		}
	}
	for _, k := range items(lookup(root, "kos")) {
		for _, r := range stringList(orEmpty(lookup(k, "repositories"))) {
			dest("docker", r)
		}
		if r := lookup(k, "repository"); r != nil {
			dest("docker", r.Value)
		}
	}
	for _, b := range items(lookup(root, "blobs")) {
		target := ""
		if p := lookup(b, "provider"); p != nil {
			target = p.Value
		}
		if bk := lookup(b, "bucket"); bk != nil {
			target += "://" + bk.Value
		}
		dest("blob", target)
	}
	for _, s := range items(lookup(root, "snapcrafts")) {
		target := ""
		if n := lookup(s, "name"); n != nil {
			target = n.Value
		}
		dest("snapcraft", target)
	}
	for _, key := range []string{"publishers", "uploads", "artifactories"} {
		for _, p := range items(lookup(root, key)) {
			target := ""
			if n := lookup(p, "name"); n != nil {
				target = n.Value
			}
			dest(strings.TrimSuffix(key, "s"), target)
		}
	}
	lines := strings.Count(string(data), "\n")
	return graph.Node{ID: graph.ReleaseTargetID(rel), Kind: graph.KindReleaseTarget, Name: GoReleaser, Location: graph.Location{File: rel, StartLine: 1, EndLine: max(lines, 1)}, Data: d}, nil
}

// items はシーケンスの要素を返す。シーケンスでなければ nil。
func items(n *yaml.Node) []*yaml.Node {
	if n == nil || n.Kind != yaml.SequenceNode {
		return nil
	}
	return n.Content
}

func orEmpty(n *yaml.Node) *yaml.Node {
	if n == nil {
		return &yaml.Node{Kind: yaml.ScalarNode}
	}
	return n
}

// ownerName は {owner, name} のマッピングを owner/name にする。
func ownerName(n *yaml.Node) string {
	if n == nil {
		return ""
	}
	var parts []string
	for _, k := range []string{"owner", "name"} {
		if v := lookup(n, k); v != nil && v.Value != "" {
			parts = append(parts, v.Value)
		}
	}
	return strings.Join(parts, "/")
}
