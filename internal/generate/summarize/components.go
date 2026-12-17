package summarize

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// ComponentSections はコンポーネントの説明の節。
var ComponentSections = []string{"role"}

// ComponentTarget はコンポーネントの説明のブロックの Target に入れる値。
func ComponentTarget(slug string) string { return "component:" + slug }

func groupSchema(newIDs []string) json.RawMessage {
	s := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"components": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"slug":    map[string]any{"type": "string", "pattern": "^[a-z0-9][a-z0-9-]*$"},
						"title":   map[string]any{"type": "string"},
						"members": map[string]any{"type": "array", "items": map[string]any{"type": "string", "enum": newIDs}},
					},
					"required":             []string{"slug", "title", "members"},
					"additionalProperties": false,
				},
			},
		},
		"required":             []string{"components"},
		"additionalProperties": false,
	}
	b, _ := json.Marshal(s)
	return b
}

// GroupPackages は、どのコンポーネントにも属さない新しいパッケージだけを LLM に渡し、
// 既存のコンポーネントへの振り分けか新しいコンポーネントの作成をさせて、reg に足す。
// 既存のコンポーネントの members は LLM に組み替えさせない。
func GroupPackages(ctx context.Context, opts Options, reg *registry.Registry, newPkgs []string, summaries map[string][]llm.Block) error {
	if len(newPkgs) == 0 {
		return nil
	}
	r := &Runner{opts: opts}
	var sb strings.Builder
	sb.WriteString(r.header("Group the new packages listed below into the components (layers or subsystems) of the repository's architecture. Assign each new package to an existing component by using its slug, or create a new component with a new slug (lowercase ASCII letters, digits, and hyphens) and a short title. Return only the new packages as members; the existing members are fixed.", []string{"components"}))
	sb.WriteString("\nExisting components (fixed):\n")
	if len(reg.Units) == 0 {
		sb.WriteString("(none yet)\n")
	}
	for _, u := range reg.Units {
		fmt.Fprintf(&sb, "- slug=%s title=%q members=%s\n", u.Slug, u.Title, strings.Join(u.Members, ", "))
	}
	sb.WriteString("\nNew packages:\n")
	for _, id := range newPkgs {
		fmt.Fprintf(&sb, "Package id=%s\n", id)
		sb.WriteString(repoInputIfAny("summary=\""+id+"\"", summaryText(summaries[id])))
	}
	for _, s := range registry.Reserved {
		fmt.Fprintf(&sb, "\nDo not use the slug %q.", s)
	}
	sb.WriteString("\n")
	req := llm.Request{Stage: llm.StagePage, Model: opts.Models.Page, Prompt: sb.String(), Budget: opts.Budget, Schema: groupSchema(newPkgs)}
	resp, err := opts.Client.Complete(ctx, req)
	if err != nil {
		return err
	}
	var out struct {
		Components []registry.Unit `json:"components"`
	}
	if err := json.Unmarshal(resp.Raw, &out); err != nil {
		return fmt.Errorf("%w: %v", llm.ErrInvalidResponse, err)
	}
	var units []registry.Unit
	for _, u := range out.Components {
		if registry.ValidSlug(u.Slug) != nil {
			continue // 使えない slug の単位は捨て、そのパッケージは次の回にもう一度渡す
		}
		var members []string
		for _, m := range u.Members {
			if slices.Contains(newPkgs, m) {
				members = append(members, m)
			}
		}
		if len(members) == 0 {
			continue
		}
		if u.Title == "" {
			u.Title = u.Slug
		}
		u.Members = members
		units = append(units, u)
	}
	return reg.Assign(units)
}

// ComponentsKey はコンポーネントの説明のキャッシュキー。
// 共通の部品、用語集、コンポーネント（slug、title）と、その members のパッケージの要約から作る。
func ComponentsKey(opts Options, units []registry.Unit, summaries map[string][]llm.Block, glossary Glossary) string {
	keyParts := []string{KindComponents, templateVersion(KindComponents), opts.Models.Page}
	keyParts = append(keyParts, opts.Common...)
	keyParts = append(keyParts, glossary.Key())
	sorted := slices.Clone(units)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Slug < sorted[j].Slug })
	for _, u := range sorted {
		keyParts = append(keyParts, u.Slug, u.Title)
		for _, m := range u.Members {
			b, _ := json.Marshal(summaries[m])
			keyParts = append(keyParts, m, string(b))
		}
	}
	return cache.Key(keyParts...)
}

// DescribeComponents はコンポーネントごとの役割の説明を一回の呼び出しで書かせる。結果はキャッシュする。
// 返す値は slug ごとのブロック。
// glossary は機能とコンポーネントの表示名で、説明の中で同じ名前を使わせる。
func DescribeComponents(ctx context.Context, opts Options, units []registry.Unit, summaries map[string][]llm.Block, glossary Glossary) (map[string][]llm.Block, float64, error) {
	if len(units) == 0 {
		return nil, 0, nil
	}
	r := &Runner{opts: opts}
	var sb strings.Builder
	sb.WriteString(r.header("Describe the role of each component of the repository's architecture below: what it is responsible for and how it depends on the other components. Write the blocks of each component with `target` set to the given target of that component.", ComponentSections))
	sb.WriteString(glossary.Text())
	var targets, allowed []string
	sorted := slices.Clone(units)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Slug < sorted[j].Slug })
	for _, u := range sorted {
		t := ComponentTarget(u.Slug)
		targets = append(targets, t)
		fmt.Fprintf(&sb, "\nComponent %q (target=%s)\n", u.Title, t)
		for _, m := range u.Members {
			allowed = append(allowed, m)
			fmt.Fprintf(&sb, "Package id=%s\n", m)
			sb.WriteString(repoInputIfAny("summary=\""+m+"\"", summaryText(summaries[m])))
			allowed = append(allowed, evidenceOf(summaries[m])...)
		}
	}
	key := ComponentsKey(opts, units, summaries, glossary)
	split := func(blocks []llm.Block) map[string][]llm.Block {
		out := map[string][]llm.Block{}
		for _, b := range blocks {
			out[strings.TrimPrefix(b.Target, "component:")] = append(out[strings.TrimPrefix(b.Target, "component:")], b)
		}
		return out
	}
	if e, ok, err := opts.Store.Get(key); err == nil && ok {
		return split(e.Blocks), 0, nil
	}
	if opts.Monitor.Stopped() {
		return nil, 0, nil
	}
	req := llm.Request{Stage: llm.StagePage, Model: opts.Models.Page, Prompt: sb.String(), Sections: ComponentSections, Targets: targets, Allowed: allowed, Budget: opts.Budget}
	resp, err := opts.Client.Complete(ctx, req)
	if err != nil {
		return nil, resp.Cost, err
	}
	if err := opts.Store.Put(key, cache.Entry{Blocks: resp.Blocks, Cost: resp.Cost}); err != nil {
		return nil, resp.Cost, err
	}
	return split(resp.Blocks), resp.Cost, nil
}
