package summarize

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// FeatureSections は機能のページの LLM のブロックの節。ページの節の順に並べる。
// config の節のブロックは、設定のキーのノード ID を Target に持ち、設定項目の表の意味の列になる。
var FeatureSections = []string{"purpose", "usage", "config", "examples", "caveats"}

// FeatureTarget は機能のページのブロックの Target に入れる値。
func FeatureTarget(slug string) string { return "feature:" + slug }

// GroupFeatureLimit を超える数の対象を束ねるときは、公開 API の宣言をパッケージ単位にまとめて渡す。
const GroupFeatureLimit = 300

func featureGroupSchema(ids []string) json.RawMessage {
	s := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"features": map[string]any{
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
		"required":             []string{"features"},
		"additionalProperties": false,
	}
	b, _ := json.Marshal(s)
	return b
}

// collapseAPI は、対象が多すぎるときに公開 API の宣言を属するパッケージの ID にまとめる。入口と設定のキーはそのまま残す。
func collapseAPI(g *graph.Graph, ids []string) []string {
	if len(ids) <= GroupFeatureLimit {
		return ids
	}
	var out []string
	seen := map[string]bool{}
	for _, id := range ids {
		n, _ := g.Node(id)
		if dd, ok := graph.Data[*graph.DeclData](n); ok {
			id = dd.Package
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// TargetLine は束ねと機能のページのプロンプトに書く、対象のノードの一行の説明。
func TargetLine(g *graph.Graph, n graph.Node) string {
	switch d := n.Data.(type) {
	case *graph.CommandData:
		return fmt.Sprintf("command id=%s path=%q short=%q", n.ID, d.Path, d.Short)
	case *graph.FlagData:
		return fmt.Sprintf("flag id=%s name=--%s type=%s default=%q usage=%q", n.ID, d.Name, d.Type, d.Default, d.Usage)
	case *graph.EndpointData:
		return fmt.Sprintf("endpoint id=%s method=%s path=%q", n.ID, d.Method, d.Path)
	case *graph.ServiceData:
		return fmt.Sprintf("grpc-service id=%s name=%s", n.ID, d.Name)
	case *graph.ConfigKeyData:
		return fmt.Sprintf("config-key id=%s source=%s key=%q type=%s default=%q", n.ID, d.Source, d.Key, d.Type, d.Default)
	case *graph.DeclData:
		return fmt.Sprintf("public-api id=%s kind=%s signature=%q synopsis=%q", n.ID, n.Kind, d.Signature, d.Synopsis)
	case *graph.PackageData:
		return fmt.Sprintf("package id=%s (all public functions and types of the package)", n.ID)
	}
	return fmt.Sprintf("%s id=%s", n.Kind, n.ID)
}

// relatedPackages は、対象のノードの説明に使うパッケージの ID を返す。
// 宣言はそのパッケージ、エンドポイントは登録した関数とハンドラのパッケージ、フラグとコマンドと設定のキーは読む関数のパッケージ。
func relatedPackages(g *graph.Graph, ids []string) []string {
	set := map[string]bool{}
	pkgOf := func(id string) {
		n, ok := g.Node(id)
		if !ok {
			return
		}
		switch d := n.Data.(type) {
		case *graph.DeclData:
			set[d.Package] = true
		case *graph.PackageData:
			set[n.ID] = true
		}
	}
	for _, id := range ids {
		pkgOf(id)
		n, _ := g.Node(id)
		switch d := n.Data.(type) {
		case *graph.EndpointData:
			pkgOf(d.Registrar)
			for _, e := range g.Outgoing(id, graph.EdgeHandles) {
				pkgOf(e.To)
				if hd, ok := graph.EdgeAttr[graph.HandlesData](e); ok {
					pkgOf(hd.Interface) // 実装が決まらないと、辺の先はノードでない
				}
			}
		case *graph.ServiceData:
			for _, e := range g.Outgoing(id, graph.EdgeServes) {
				pkgOf(e.To)
			}
		}
		for _, e := range g.Incoming(id, graph.EdgeReads) {
			pkgOf(e.From)
		}
	}
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// GroupFeatures は、どの機能にも excluded にも属さない対象のノードだけを LLM に渡し、
// 既存の機能への振り分けか新しい機能の作成をさせて、reg に足す。既存の機能の slug と title は書き換えさせない。
// 束ねの結果は features.yaml に固定するので、呼び出しはキャッシュしない。
func GroupFeatures(ctx context.Context, opts Options, reg *registry.Registry, newIDs []string, packages, modules map[string][]llm.Block) error {
	if len(newIDs) == 0 {
		return nil
	}
	g := opts.Graph
	ids := collapseAPI(g, newIDs)
	r := &Runner{opts: opts}
	var sb strings.Builder
	sb.WriteString(r.header("Group the new items listed below (command-line commands and flags, HTTP endpoints, gRPC services, configuration keys, and public API declarations) into features as a user of the software sees them. "+
		"A feature is something a user wants to do, and its title must be a name a user would search for, not a package name. "+
		"Assign each new item to an existing feature by using its slug, or create a new feature with a new slug (lowercase ASCII letters, digits, and hyphens) and a short title. "+
		"As a guide, make at most one feature for every three entry points. Return only the new items as members; the existing features and their members are fixed.", []string{"features"}))
	sb.WriteString("\nExisting features (fixed):\n")
	if len(reg.Units) == 0 {
		sb.WriteString("(none yet)\n")
	}
	for _, u := range reg.Units {
		fmt.Fprintf(&sb, "- slug=%s title=%q members=%s\n", u.Slug, u.Title, strings.Join(u.Members, ", "))
	}
	sb.WriteString("\nNew items:\n")
	for _, id := range ids {
		n, _ := g.Node(id)
		sb.WriteString(TargetLine(g, n) + "\n")
	}
	if len(modules) > 0 {
		sb.WriteString("\nSummaries of the modules:\n")
		for _, id := range sortedBlockKeys(modules) {
			fmt.Fprintf(&sb, "Module id=%s\n", id)
			sb.WriteString(repoInputIfAny("summary=\""+id+"\"", summaryText(modules[id])))
		}
	}
	if pkgs := relatedPackages(g, ids); len(pkgs) > 0 {
		sb.WriteString("\nSummaries of the related packages:\n")
		for _, id := range pkgs {
			fmt.Fprintf(&sb, "Package id=%s\n", id)
			sb.WriteString(repoInputIfAny("summary=\""+id+"\"", summaryText(packages[id])))
		}
	}
	for _, s := range registry.Reserved {
		fmt.Fprintf(&sb, "\nDo not use the slug %q.", s)
	}
	sb.WriteString("\n")
	req := llm.Request{Stage: llm.StagePage, Model: opts.Models.Page, Prompt: sb.String(), Budget: opts.Budget, Schema: featureGroupSchema(ids)}
	resp, err := opts.Client.Complete(ctx, req)
	if err != nil {
		return err
	}
	var out struct {
		Features []registry.Unit `json:"features"`
	}
	if err := json.Unmarshal(resp.Raw, &out); err != nil {
		return fmt.Errorf("%w: %v", llm.ErrInvalidResponse, err)
	}
	var units []registry.Unit
	for _, u := range out.Features {
		if registry.ValidSlug(u.Slug) != nil {
			continue // 使えない slug の機能は捨て、その対象は次の回にもう一度渡す
		}
		var members []string
		for _, m := range u.Members {
			if slices.Contains(ids, m) {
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

func sortedBlockKeys(m map[string][]llm.Block) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// FeatureInput は一つの機能のページの呼び出しの入力。
type FeatureInput struct {
	Unit registry.Unit
	// Members はパッケージの ID を展開した members。
	Members []string
	// Examples は例の節に事実として載せるコード（Example 関数のソース、設定ファイル、文書のコードブロック）の説明。
	// 一つが一つのコードで、Evidence はそのコードの根拠のノード ID。
	Examples []FeatureExample
}

// FeatureExample は例の節に載せる一つのコード。
type FeatureExample struct {
	Label    string
	Code     string
	Evidence string
}

// FeatureResult は機能のページの LLM のブロックの結果。
type FeatureResult struct {
	// Keys はこの結果を作った呼び出しのキャッシュキー。プロダクト概要のキーの材料にする。
	Keys []string
	// Features は機能の slug ごとのブロック。
	Features map[string][]llm.Block
	Cost     float64
	// Calls は claude を起動した回数（失敗した起動も数える）。Left は利用上限で止まって呼ばなかった回数。
	Calls, Left int
	Failed      []string
}

// FeatureKey は機能のページのキャッシュキー。
// 共通の部品、用語集、その機能の項目（slug、title、members）、members のノードの内容、例のコード、関係する要約から作る。
func FeatureKey(opts Options, glossary Glossary, in FeatureInput, packages map[string][]llm.Block) string {
	g := opts.Graph
	parts := []string{KindFeature, templateVersion(KindFeature), opts.Models.Page}
	parts = append(parts, opts.Common...)
	parts = append(parts, glossary.Key(), in.Unit.Slug, in.Unit.Title)
	for _, id := range in.Members {
		n, _ := g.Node(id)
		parts = append(parts, id, graph.ContentHash(n))
	}
	for _, ex := range in.Examples {
		parts = append(parts, ex.Label, ex.Code)
	}
	for _, p := range relatedPackages(g, in.Members) {
		b, _ := json.Marshal(packages[p])
		parts = append(parts, p, string(b))
	}
	return cache.Key(parts...)
}

// DescribeFeatures は、機能ごとに一回、機能のページの目的、使い方、設定項目の意味、例の説明、注意点を書かせる。結果はキャッシュする。
func DescribeFeatures(ctx context.Context, opts Options, glossary Glossary, inputs []FeatureInput, packages map[string][]llm.Block) FeatureResult {
	res := FeatureResult{Features: map[string][]llm.Block{}}
	var mu sync.Mutex
	sem := make(chan struct{}, max(1, opts.Concurrency))
	var wg sync.WaitGroup
	for _, in := range inputs {
		wg.Add(1)
		go func(in FeatureInput) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			blocks, cost, calls, left, err := describeFeature(ctx, opts, glossary, in, packages)
			mu.Lock()
			defer mu.Unlock()
			res.Cost += cost
			res.Calls += calls
			if left {
				res.Left++
			}
			if err != nil {
				res.Failed = append(res.Failed, fmt.Sprintf("feature %s: %v", in.Unit.Slug, err))
				return
			}
			if blocks != nil {
				res.Features[in.Unit.Slug] = blocks
			}
		}(in)
	}
	wg.Wait()
	for _, in := range inputs {
		res.Keys = append(res.Keys, FeatureKey(opts, glossary, in, packages))
	}
	sort.Strings(res.Failed)
	return res
}

func describeFeature(ctx context.Context, opts Options, glossary Glossary, in FeatureInput, packages map[string][]llm.Block) ([]llm.Block, float64, int, bool, error) {
	key := FeatureKey(opts, glossary, in, packages)
	if e, ok, err := opts.Store.Get(key); err == nil && ok {
		return e.Blocks, 0, 0, false, nil
	}
	if opts.Monitor.Stopped() {
		return nil, 0, 0, true, nil
	}
	prompt, targets, allowed := FeaturePrompt(opts, glossary, in, packages)
	req := llm.Request{Stage: llm.StagePage, Model: opts.Models.Page, Prompt: prompt, Sections: FeatureSections, Targets: targets, Allowed: allowed, Budget: opts.Budget}
	resp, err := opts.Client.Complete(ctx, req)
	calls := 1 + resp.Retries
	if err != nil {
		if opts.Monitor.Stopped() && (errors.Is(err, llm.ErrRateLimited) || errors.Is(err, llm.ErrCreditsRequired)) {
			return nil, resp.Cost, calls, true, nil
		}
		return nil, resp.Cost, calls, false, err
	}
	if err := opts.Store.Put(key, cache.Entry{Blocks: resp.Blocks, Cost: resp.Cost}); err != nil {
		return resp.Blocks, resp.Cost, calls, false, err
	}
	return resp.Blocks, resp.Cost, calls, false, nil
}

// FeaturePrompt は機能のページのプロンプトと、Target と根拠に使ってよいノード ID を返す。
func FeaturePrompt(opts Options, glossary Glossary, in FeatureInput, packages map[string][]llm.Block) (string, []string, []string) {
	g := opts.Graph
	r := &Runner{opts: opts}
	ft := FeatureTarget(in.Unit.Slug)
	var sb strings.Builder
	sb.WriteString(r.header(fmt.Sprintf("Write the reference page of the feature %q for the people who use the software, not for its developers. "+
		"In `purpose`, explain what the feature is for. In `usage`, explain the flow of using it: which commands, endpoints, or public functions to use in which order. "+
		"In `config`, write one short block for each configuration key that explains what it means, with `target` set to the id of the key; its name, type, and default are already shown as facts, so do not repeat them. "+
		"In `examples`, explain the example code listed below; the code itself is shown as it is, so do not copy it. In `caveats`, write what a user must watch out for, only when the input supports it. "+
		"Set `target` to %s for every block except the `config` blocks. "+
		"Do not write package names or names of unexported types in the text; refer to features and components by the display names in the glossary. "+
		"Do not list the fields or methods of public types; mention the type only as part of the flow of using it. Skip a section when the input does not support it.", in.Unit.Title, ft), FeatureSections))
	sb.WriteString(glossary.Text())
	targets := []string{ft}
	allowed := slices.Clone(in.Members)
	fmt.Fprintf(&sb, "\nFeature %q (slug=%s, target=%s)\n", in.Unit.Title, in.Unit.Slug, ft)
	sb.WriteString("\nItems of the feature:\n")
	for _, id := range in.Members {
		n, ok := g.Node(id)
		if !ok {
			continue
		}
		sb.WriteString(TargetLine(g, n) + "\n")
		if n.Kind == graph.KindConfigKey {
			targets = append(targets, id)
		}
	}
	if len(in.Examples) > 0 {
		sb.WriteString("\nExample code shown on the page:\n")
		for _, ex := range in.Examples {
			fmt.Fprintf(&sb, "Example %q (evidence id=%s)\n", ex.Label, ex.Evidence)
			sb.WriteString(repoInput("example=\""+ex.Label+"\"", ex.Code))
			allowed = append(allowed, ex.Evidence)
		}
	}
	if pkgs := relatedPackages(g, in.Members); len(pkgs) > 0 {
		sb.WriteString("\nSummaries of the related packages (each line lists its evidence IDs):\n")
		for _, id := range pkgs {
			allowed = append(allowed, id)
			fmt.Fprintf(&sb, "Package id=%s\n", id)
			sb.WriteString(repoInputIfAny("summary=\""+id+"\"", summaryText(packages[id])))
			allowed = append(allowed, evidenceOf(packages[id])...)
		}
	}
	return sb.String(), targets, allowed
}
