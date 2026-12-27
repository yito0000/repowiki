package summarize

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// DomainSections はドメインの型の説明の節。
var DomainSections = []string{"role"}

func domainSchema(ids []string) json.RawMessage {
	s := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"domain": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"slug":    map[string]any{"type": "string", "pattern": "^[a-z0-9][a-z0-9-]*$"},
						"title":   map[string]any{"type": "string"},
						"members": map[string]any{"type": "array", "items": map[string]any{"type": "string", "enum": ids}},
					},
					"required":             []string{"slug", "title", "members"},
					"additionalProperties": false,
				},
			},
		},
		"required":             []string{"domain"},
		"additionalProperties": false,
	}
	b, _ := json.Marshal(s)
	return b
}

func typeLine(g *graph.Graph, id string) string {
	n, _ := g.Node(id)
	dd, _ := graph.Data[*graph.DeclData](n)
	if dd == nil {
		return "type id=" + id
	}
	var refs []string
	for _, e := range g.Outgoing(id, graph.EdgeTypeRef) {
		refs = append(refs, e.To)
	}
	return fmt.Sprintf("type id=%s signature=%q synopsis=%q methods=%d refers-to=[%s] referenced-by=%d maps-to-table=%v",
		id, dd.Signature, dd.Synopsis, countMethods(g, dd.Package, n.Name), strings.Join(refs, ", "),
		len(g.Incoming(id, graph.EdgeReferences))+len(g.Incoming(id, graph.EdgeTypeRef)), len(g.Outgoing(id, graph.EdgeMapsTo)) > 0)
}

func countMethods(g *graph.Graph, pkg, recv string) int {
	n := 0
	for _, m := range g.NodesOfKind(graph.KindMethod) {
		if dd, ok := graph.Data[*graph.DeclData](m); ok && dd.Package == pkg && dd.Receiver == recv {
			n++
		}
	}
	return n
}

// SelectDomain は、domain.yaml のどの単位にも excluded にもない候補の型だけを LLM に渡し、ドメインの中心の型を選ばせて reg に足す。
// 選ばれなかった候補は excluded に足し、次の回には渡さない。候補の外の ID は捨て、捨てたことを opts.Log に出す。
// 選択の結果は domain.yaml に固定するので、呼び出しはキャッシュしない。
func SelectDomain(ctx context.Context, opts Options, reg *registry.Registry, candidates []string, limit int) error {
	if len(candidates) == 0 {
		return nil
	}
	if limit > 0 && len(candidates) > limit {
		candidates = candidates[:limit]
	}
	g := opts.Graph
	r := &Runner{opts: opts}
	var sb strings.Builder
	sb.WriteString(r.header("Choose the central types of the business domain from the candidate types listed below, and group them into a few subject areas. "+
		"A domain type represents a concept of the problem the software solves (an order, a customer, an account), not a technical helper (a client, a handler, a cache, a configuration). "+
		"Use an existing subject area by its slug, or create a new one with a new slug (lowercase ASCII letters, digits, and hyphens) and a short title. "+
		"Returning no subject areas is a correct answer when the repository is a library or a tool without a business domain. Do not choose a type that is not listed below.", []string{"domain"}))
	sb.WriteString("\nExisting subject areas (fixed):\n")
	if len(reg.Units) == 0 {
		sb.WriteString("(none yet)\n")
	}
	for _, u := range reg.Units {
		fmt.Fprintf(&sb, "- slug=%s title=%q members=%s\n", u.Slug, u.Title, strings.Join(u.Members, ", "))
	}
	sb.WriteString("\nCandidate types:\n")
	for _, id := range candidates {
		sb.WriteString(typeLine(g, id) + "\n")
	}
	for _, s := range registry.Reserved {
		fmt.Fprintf(&sb, "\nDo not use the slug %q.", s)
	}
	sb.WriteString("\n")
	req := llm.Request{Stage: llm.StagePage, Model: opts.Models.Page, Prompt: sb.String(), Budget: opts.Budget, Schema: domainSchema(candidates)}
	resp, err := opts.Client.Complete(ctx, req)
	if err != nil {
		return err
	}
	var out struct {
		Domain []registry.Unit `json:"domain"`
	}
	if err := json.Unmarshal(resp.Raw, &out); err != nil {
		return fmt.Errorf("%w: %v", llm.ErrInvalidResponse, err)
	}
	var units []registry.Unit
	chosen := map[string]bool{}
	for _, u := range out.Domain {
		if registry.ValidSlug(u.Slug) != nil {
			continue
		}
		var members []string
		for _, m := range u.Members {
			if !slices.Contains(candidates, m) {
				if opts.Log != nil {
					opts.Log(fmt.Sprintf("the LLM chose %s as a domain type, but it is not a candidate; ignored", m))
				}
				continue
			}
			members = append(members, m)
			chosen[m] = true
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
	if err := reg.Assign(units); err != nil {
		return err
	}
	for _, id := range candidates {
		if !chosen[id] && reg.UnitOf(id) == "" && !reg.IsExcluded(id) {
			reg.Excluded = append(reg.Excluded, id)
		}
	}
	return nil
}

// DomainResult はドメインの型の説明の結果。
type DomainResult struct {
	// Keys はこの結果を作った呼び出しのキャッシュキー。プロダクト概要のキーの材料にする。
	Keys        []string
	Types       map[string][]llm.Block
	Cost        float64
	Calls, Left int
	Failed      []string
}

// DescribeDomain は、ドメインの型ごとの説明をページごとに一回の呼び出しで書かせる。結果はキャッシュする。
// キャッシュキーは、共通の部品、用語集、ドメインの型と type-ref の辺でつながる型の内容ハッシュから作る。
func DescribeDomain(ctx context.Context, opts Options, glossary Glossary, types []string) DomainResult {
	res := DomainResult{Types: map[string][]llm.Block{}}
	if len(types) == 0 {
		return res
	}
	g := opts.Graph
	r := &Runner{opts: opts}
	var sb strings.Builder
	sb.WriteString(r.header("Describe each domain type below: which concept of the business domain it represents, and how it relates to the other domain types. "+
		"Write one or two short blocks for each type with `target` set to its id. Do not list its fields.", DomainSections))
	sb.WriteString(glossary.Text())
	keyParts := []string{KindDomain, templateVersion(KindDomain), opts.Models.Page}
	keyParts = append(keyParts, opts.Common...)
	keyParts = append(keyParts, glossary.Key())
	allowed := slices.Clone(types)
	for _, id := range types {
		n, _ := g.Node(id)
		dd, _ := graph.Data[*graph.DeclData](n)
		keyParts = append(keyParts, id, graph.ContentHash(n))
		fmt.Fprintf(&sb, "\nDomain type id=%s\n", id)
		if dd != nil {
			sb.WriteString(repoInput("type=\""+id+"\"", dd.Source))
		}
		for _, e := range g.Outgoing(id, graph.EdgeTypeRef) {
			to, ok := g.Node(e.To)
			if !ok {
				continue
			}
			d, _ := graph.EdgeAttr[graph.TypeRefData](e)
			fmt.Fprintf(&sb, "refers to %s via %s %s\n", e.To, d.Via, d.Name)
			keyParts = append(keyParts, e.To, graph.ContentHash(to))
			allowed = append(allowed, e.To)
		}
	}
	key := cache.Key(keyParts...)
	res.Keys = append(res.Keys, key)
	split := func(blocks []llm.Block) {
		for _, b := range blocks {
			if b.Target != "" {
				res.Types[b.Target] = append(res.Types[b.Target], b)
			}
		}
	}
	if e, ok, err := opts.Store.Get(key); err == nil && ok {
		split(e.Blocks)
		return res
	}
	if opts.Monitor.Stopped() {
		res.Left++
		return res
	}
	req := llm.Request{Stage: llm.StagePage, Model: opts.Models.Page, Prompt: sb.String(), Sections: DomainSections, Targets: types, Allowed: allowed, Budget: opts.Budget}
	resp, err := opts.Client.Complete(ctx, req)
	res.Calls += 1 + resp.Retries
	res.Cost += resp.Cost
	if err != nil {
		if opts.Monitor.Stopped() && (errors.Is(err, llm.ErrRateLimited) || errors.Is(err, llm.ErrCreditsRequired)) {
			res.Left++
			return res
		}
		res.Failed = append(res.Failed, fmt.Sprintf("domain types: %v", err))
		return res
	}
	if err := opts.Store.Put(key, cache.Entry{Blocks: resp.Blocks, Cost: resp.Cost}); err != nil {
		res.Failed = append(res.Failed, fmt.Sprintf("domain types: %v", err))
	}
	split(resp.Blocks)
	return res
}
