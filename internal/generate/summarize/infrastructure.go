package summarize

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// InfrastructureSections はリソースの説明の節。
var InfrastructureSections = []string{"role"}

// InfrastructureResult はリソースの説明の結果。
type InfrastructureResult struct {
	// Keys はこの結果を作った呼び出しのキャッシュキー。プロダクト概要のキーの材料にする。
	Keys []string
	// Resources はリソース（とモジュールの呼び出し）のノード ID ごとの説明のブロック。
	Resources map[string][]llm.Block
	Cost      float64
	// Calls は claude を起動した回数（失敗した起動も数える）。Left は利用上限で止まって呼ばなかった回数。
	Calls, Left int
	Failed      []string
}

// DescribeInfrastructure は、インフラ構成のページのリソースの説明の列を一回の呼び出しで書かせる。結果はキャッシュする。
// 環境ごとに図を分けても呼び出しは一回にする。キャッシュキーは、共通の部品に、リソースとモジュールの呼び出しのノードの内容ハッシュを加えて作る。
func DescribeInfrastructure(ctx context.Context, opts Options, g *graph.Graph) InfrastructureResult {
	res := InfrastructureResult{Resources: map[string][]llm.Block{}}
	nodes := append(g.NodesOfKind(graph.KindInfraResource), g.NodesOfKind(graph.KindInfraModuleCall)...)
	if len(nodes) == 0 {
		return res
	}
	r := &Runner{opts: opts}
	var sb strings.Builder
	sb.WriteString(r.header("Describe the role of the main infrastructure resources below, defined as infrastructure as code: what each one provides in the system and how it relates to the others. "+
		"Base the description only on the definitions and the references given below; this is the intended configuration, not the live state. "+
		"Write at most one short block for each resource that plays a visible role, with `target` set to its id; skip trivial resources.", InfrastructureSections))
	keyParts := []string{KindInfrastructure, templateVersion(KindInfrastructure), opts.Models.Page}
	keyParts = append(keyParts, opts.Common...)
	var targets []string
	for _, n := range nodes {
		targets = append(targets, n.ID)
		keyParts = append(keyParts, n.ID, graph.ContentHash(n))
		b, _ := graph.Marshal(n)
		fmt.Fprintf(&sb, "\nResource id=%s\n", n.ID)
		var refs []string
		for _, k := range []graph.EdgeKind{graph.EdgeInfraRef, graph.EdgeSelects} {
			for _, e := range g.Outgoing(n.ID, k) {
				refs = append(refs, string(k)+" "+e.To)
				keyParts = append(keyParts, string(k), e.From, e.To)
			}
		}
		sb.WriteString(repoInput("resource=\""+n.ID+"\"", string(b)+"\n"+strings.Join(refs, "\n")))
	}
	key := cache.Key(keyParts...)
	res.Keys = append(res.Keys, key)
	split := func(blocks []llm.Block) {
		for _, b := range blocks {
			if b.Target != "" {
				res.Resources[b.Target] = append(res.Resources[b.Target], b)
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
	req := llm.Request{Stage: llm.StagePage, Model: opts.Models.Page, Prompt: sb.String(), Sections: InfrastructureSections, Targets: targets, Allowed: targets, Budget: opts.Budget}
	resp, err := opts.Client.Complete(ctx, req)
	res.Calls += 1 + resp.Retries
	res.Cost += resp.Cost
	if err != nil {
		if opts.Monitor.Stopped() && (errors.Is(err, llm.ErrRateLimited) || errors.Is(err, llm.ErrCreditsRequired)) {
			res.Left++
			return res
		}
		res.Failed = append(res.Failed, fmt.Sprintf("infrastructure descriptions: %v", err))
		return res
	}
	if err := opts.Store.Put(key, cache.Entry{Blocks: resp.Blocks, Cost: resp.Cost}); err != nil {
		res.Failed = append(res.Failed, fmt.Sprintf("infrastructure descriptions: %v", err))
	}
	split(resp.Blocks)
	return res
}
