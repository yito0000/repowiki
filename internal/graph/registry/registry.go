// Package registry は、LLM が束ねて決めた単位（コンポーネント、機能、ドメインの型）を
// .repowiki/ の YAML に固定して読み書きする。ファイルごとの違いは、単位の一覧のキーと
// members に入れてよいノードの種類だけにする。
package registry

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"

	"gopkg.in/yaml.v3"

	"github.com/yito0000/repowiki/internal/graph"
)

// Unit は一つの単位。Slug はページの URL とアンカーに使う。
type Unit struct {
	Slug    string   `yaml:"slug"`
	Title   string   `yaml:"title"`
	Members []string `yaml:"members"`
}

// Registry は一つの単位の一覧のファイル。
type Registry struct {
	// Key は単位の一覧を置く YAML のキー（components、features など）。
	Key string
	// Kinds は members に入れてよいノードの種類。
	Kinds    []graph.NodeKind
	Units    []Unit
	Excluded []string
	// Exists はファイルを読んだことを示す。
	Exists bool
}

// Unsorted はどの単位にも属さないノードを集める slug。
const Unsorted = "unsorted"

// Reserved は単位に使えない slug。
var Reserved = []string{"index", Unsorted}

var slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// ValidSlug は slug が使えるかを返す。
func ValidSlug(s string) error {
	if !slugRe.MatchString(s) {
		return fmt.Errorf("slug %q must consist of lowercase ASCII letters, digits, and hyphens", s)
	}
	if slices.Contains(Reserved, s) {
		return fmt.Errorf("slug %q is reserved", s)
	}
	return nil
}

// Load は repoRoot/rel を読む。ファイルがなければ Exists が false の空の一覧を返す。
// 予約した slug や形の誤りはエラーにする。
func Load(repoRoot, rel, key string, kinds ...graph.NodeKind) (*Registry, error) {
	r := &Registry{Key: key, Kinds: kinds}
	data, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
	if errors.Is(err, os.ErrNotExist) {
		return r, nil
	}
	if err != nil {
		return nil, err
	}
	r.Exists = true
	var doc map[string]yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", rel, err)
	}
	if n, ok := doc[key]; ok {
		if err := n.Decode(&r.Units); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", rel, key, err)
		}
	}
	if n, ok := doc["excluded"]; ok {
		if err := n.Decode(&r.Excluded); err != nil {
			return nil, fmt.Errorf("%s: excluded: %w", rel, err)
		}
	}
	seen := map[string]bool{}
	for _, u := range r.Units {
		if err := ValidSlug(u.Slug); err != nil {
			return nil, fmt.Errorf("%s: %w", rel, err)
		}
		if seen[u.Slug] {
			return nil, fmt.Errorf("%s: slug %q appears twice", rel, u.Slug)
		}
		seen[u.Slug] = true
	}
	return r, nil
}

// Missing は、一覧に書かれていてグラフにないノード ID を返す。一覧からは消さない。
func (r *Registry) Missing(g *graph.Graph) []string {
	var out []string
	for _, id := range r.ids() {
		if _, ok := g.Node(id); !ok {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

func (r *Registry) ids() []string {
	var out []string
	for _, u := range r.Units {
		out = append(out, u.Members...)
	}
	return append(out, r.Excluded...)
}

// Unassigned は、対象のノードのうち、どの単位にも excluded にも属さないものを返す。
func (r *Registry) Unassigned(candidates []string) []string {
	known := map[string]bool{}
	for _, id := range r.ids() {
		known[id] = true
	}
	var out []string
	for _, id := range candidates {
		if !known[id] {
			out = append(out, id)
		}
	}
	return out
}

// UnitOf は、ノードが属する単位の slug を返す。どこにも属さなければ空。
func (r *Registry) UnitOf(id string) string {
	for _, u := range r.Units {
		if slices.Contains(u.Members, id) {
			return u.Slug
		}
	}
	return ""
}

// IsExcluded はノードが excluded にあるかを返す。
func (r *Registry) IsExcluded(id string) bool { return slices.Contains(r.Excluded, id) }

// Assign は新しいノードを単位に振り分ける。既存の単位の members は消さず、足すだけにする。
// 既存の単位の title は変えない。
func (r *Registry) Assign(units []Unit) error {
	for _, nu := range units {
		if err := ValidSlug(nu.Slug); err != nil {
			return err
		}
		i := slices.IndexFunc(r.Units, func(u Unit) bool { return u.Slug == nu.Slug })
		if i < 0 {
			r.Units = append(r.Units, Unit{Slug: nu.Slug, Title: nu.Title})
			i = len(r.Units) - 1
		}
		for _, m := range nu.Members {
			if r.UnitOf(m) == "" && !r.IsExcluded(m) {
				r.Units[i].Members = append(r.Units[i].Members, m)
			}
		}
	}
	return nil
}

// Save は一覧を書き出す。
func (r *Registry) Save(repoRoot, rel, header string) error {
	units := r.Units
	if units == nil {
		units = []Unit{}
	}
	excluded := r.Excluded
	if excluded == nil {
		excluded = []string{}
	}
	var buf bytes.Buffer
	buf.WriteString(header)
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	doc := yaml.Node{Kind: yaml.MappingNode}
	var un, ex yaml.Node
	if err := un.Encode(units); err != nil {
		return err
	}
	if err := ex.Encode(excluded); err != nil {
		return err
	}
	doc.Content = []*yaml.Node{
		{Kind: yaml.ScalarNode, Value: r.Key}, &un,
		{Kind: yaml.ScalarNode, Value: "excluded"}, &ex,
	}
	if err := enc.Encode(&doc); err != nil {
		return err
	}
	enc.Close()
	p := filepath.Join(repoRoot, filepath.FromSlash(rel))
	if old, err := os.ReadFile(p); err == nil && bytes.Equal(old, buf.Bytes()) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	r.Exists = true
	return os.WriteFile(p, buf.Bytes(), 0o644)
}

// ExpandPackages は、ids のうちパッケージの ID を、そのパッケージのファイルにある宣言のうち include が真のものに置き換える。
// パッケージでない ID はそのまま残す。同じ ID は一度だけ入れ、元の順（展開した宣言は ID の順）を保つ。
func ExpandPackages(g *graph.Graph, ids []string, include func(graph.Node) bool) []string {
	var out []string
	seen := map[string]bool{}
	add := func(id string) {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	for _, id := range ids {
		n, ok := g.Node(id)
		if !ok || n.Kind != graph.KindPackage {
			add(id)
			continue
		}
		var decls []string
		for _, fe := range g.Outgoing(id, graph.EdgeContains) {
			for _, de := range g.Outgoing(fe.To, graph.EdgeContains) {
				if d, ok := g.Node(de.To); ok && include(d) {
					decls = append(decls, d.ID)
				}
			}
		}
		sort.Strings(decls)
		for _, d := range decls {
			add(d)
		}
	}
	return out
}

// WrongKind は、members にあってグラフに実在するが、入れてよい種類でないノード ID を返す。
func (r *Registry) WrongKind(g *graph.Graph) []string {
	if len(r.Kinds) == 0 {
		return nil
	}
	var out []string
	for _, u := range r.Units {
		for _, id := range u.Members {
			if n, ok := g.Node(id); ok && !slices.Contains(r.Kinds, n.Kind) {
				out = append(out, id)
			}
		}
	}
	sort.Strings(out)
	return out
}
