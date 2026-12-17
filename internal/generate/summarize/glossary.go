package summarize

import (
	"fmt"
	"strings"

	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/cache"
)

// Glossary は、機能、コンポーネント、ドメインの型の表示名の一覧。
// 使う人向けのページと設計書のプロンプトに渡し、同じ名前で書かせる。ファイル要約とパッケージ要約には渡さない。
type Glossary struct {
	Entries []GlossaryEntry
}

// GlossaryEntry は用語集の一項目。Kind は feature、component、domain のいずれか。
type GlossaryEntry struct {
	Kind, Slug, Title string
}

// NewGlossary は単位の一覧から用語集を作る。説明文は入れず、slug と title の対だけにする。
func NewGlossary(features, components []registry.Unit) Glossary {
	var g Glossary
	for _, u := range features {
		g.Entries = append(g.Entries, GlossaryEntry{"feature", u.Slug, u.Title})
	}
	for _, u := range components {
		g.Entries = append(g.Entries, GlossaryEntry{"component", u.Slug, u.Title})
	}
	return g
}

// Add は用語集に項目を足した写しを返す。
func (g Glossary) Add(kind string, units []registry.Unit) Glossary {
	out := Glossary{Entries: append([]GlossaryEntry(nil), g.Entries...)}
	for _, u := range units {
		out.Entries = append(out.Entries, GlossaryEntry{kind, u.Slug, u.Title})
	}
	return out
}

// Key は用語集のキャッシュキーの部品。表示名を一つ変えると変わる。
func (g Glossary) Key() string {
	parts := []string{"glossary"}
	for _, e := range g.Entries {
		parts = append(parts, e.Kind, e.Slug, e.Title)
	}
	return cache.Key(parts...)
}

// Text はプロンプトに入れる用語集の文。項目がなければ空。
func (g Glossary) Text() string {
	if len(g.Entries) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("\nGlossary (use these display names, not package or type names, when you refer to these features, components, and domain types):\n")
	for _, e := range g.Entries {
		fmt.Fprintf(&sb, "- %s %q (slug=%s)\n", e.Kind, e.Title, e.Slug)
	}
	return sb.String()
}
