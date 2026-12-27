package summarize

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// APISections は入出力の説明の節。
var APISections = []string{"io"}

// apiChunk は一回の呼び出しに入れるエンドポイントの数の上限。
const apiChunk = 20

// APIResult はエンドポイントの入出力の説明の結果。
type APIResult struct {
	// Keys はこの結果を作った呼び出しのキャッシュキー。プロダクト概要のキーの材料にする。
	Keys []string
	// Endpoints はエンドポイントのノード ID ごとの説明のブロック。
	Endpoints map[string][]llm.Block
	Cost      float64
	// Calls は claude を起動した回数（失敗した起動も数える）。Left は利用上限で止まって呼ばなかった回数。
	Calls, Left int
	Failed      []string
}

// UndefinedEndpoints は、入出力を LLM に説明させるエンドポイントを、登録した関数のパッケージごとに返す。
// API 定義と結ばれておらず、公開されないと判定した import による登録でもなく、ハンドラがリポジトリの宣言であるものに限る。
// 外部のハンドラは振る舞いを推測させないので渡さない。
func UndefinedEndpoints(g *graph.Graph) map[string][]graph.Node {
	out := map[string][]graph.Node{}
	for _, n := range g.NodesOfKind(graph.KindEndpoint) {
		d, ok := graph.Data[*graph.EndpointData](n)
		if !ok || d.ViaImport || len(g.Incoming(n.ID, graph.EdgeSpecifies)) > 0 {
			continue
		}
		handlers := repoHandlers(g, n.ID)
		if len(handlers) == 0 {
			continue
		}
		pkg, _, _ := strings.Cut(d.Registrar, "#")
		out[pkg] = append(out[pkg], n)
	}
	return out
}

func repoHandlers(g *graph.Graph, endpoint string) []graph.Node {
	var out []graph.Node
	for _, e := range g.Outgoing(endpoint, graph.EdgeHandles) {
		h, ok := g.Node(e.To)
		if !ok {
			return nil // 構造グラフにない外部のハンドラ
		}
		if _, ok := graph.Data[*graph.DeclData](h); !ok {
			return nil
		}
		// 型の値を登録したハンドラは、型の宣言ではなく ServeHTTP のメソッドが入出力を決める
		if h.Kind == graph.KindType {
			if m, ok := g.Node(h.ID + ".ServeHTTP"); ok {
				h = m
			}
		}
		out = append(out, h)
	}
	return out
}

// DescribeEndpoints は、API 定義と結ばれていないエンドポイントの入出力を、ハンドラのソースを根拠に説明させる。
// 登録した関数のパッケージごとに、エンドポイント 20 ごとに一回呼び、結果はキャッシュする。
// キャッシュキーは、共通の部品に、エンドポイントのノードとハンドラの内容ハッシュを加えて作る。
func DescribeEndpoints(ctx context.Context, opts Options, g *graph.Graph) APIResult {
	res := APIResult{Endpoints: map[string][]llm.Block{}}
	byPkg := UndefinedEndpoints(g)
	pkgs := make([]string, 0, len(byPkg))
	for p := range byPkg {
		pkgs = append(pkgs, p)
	}
	sort.Strings(pkgs)
	r := &Runner{opts: opts}
	for _, pkg := range pkgs {
		eps := byPkg[pkg]
		for start := 0; start < len(eps); start += apiChunk {
			chunk := eps[start:min(start+apiChunk, len(eps))]
			var sb strings.Builder
			sb.WriteString(r.header("Describe the input and output of each HTTP endpoint below: what the request carries (path parameters, query parameters, and body) and what the response returns, with its main status codes. "+
				"Base the description only on the handler source given below. Write one short block for each endpoint with `target` set to its id, and list the handler in `evidence`.", APISections))
			keyParts := []string{KindAPI, templateVersion(KindAPI), opts.Models.Page}
			keyParts = append(keyParts, opts.Common...)
			var targets, allowed []string
			handlersOf := map[string][]string{}
			for _, n := range chunk {
				d, _ := graph.Data[*graph.EndpointData](n)
				targets = append(targets, n.ID)
				allowed = append(allowed, n.ID)
				keyParts = append(keyParts, n.ID, graph.ContentHash(n))
				fmt.Fprintf(&sb, "\nEndpoint id=%s method=%s path=%q\n", n.ID, d.Method, d.Path)
				for _, h := range repoHandlers(g, n.ID) {
					dd, _ := graph.Data[*graph.DeclData](h)
					handlersOf[n.ID] = append(handlersOf[n.ID], h.ID)
					if !slices.Contains(allowed, h.ID) {
						allowed = append(allowed, h.ID)
					}
					keyParts = append(keyParts, h.ID, graph.ContentHash(h))
					fmt.Fprintf(&sb, "Handler id=%s\n", h.ID)
					sb.WriteString(repoInput("handler=\""+h.ID+"\"", dd.Source))
				}
			}
			key := cache.Key(keyParts...)
			res.Keys = append(res.Keys, key)
			split := func(blocks []llm.Block) {
				for _, b := range blocks {
					if b.Target == "" {
						continue
					}
					// 根拠にハンドラを必ず含める
					for _, h := range handlersOf[b.Target] {
						if !slices.Contains(b.Evidence, h) {
							b.Evidence = append(b.Evidence, h)
						}
					}
					res.Endpoints[b.Target] = append(res.Endpoints[b.Target], b)
				}
			}
			if e, ok, err := opts.Store.Get(key); err == nil && ok {
				split(e.Blocks)
				continue
			}
			if opts.Monitor.Stopped() {
				res.Left++
				continue
			}
			req := llm.Request{Stage: llm.StagePage, Model: opts.Models.Page, Prompt: sb.String(), Sections: APISections, Targets: targets, Allowed: allowed, Budget: opts.Budget}
			resp, err := opts.Client.Complete(ctx, req)
			res.Calls += 1 + resp.Retries
			res.Cost += resp.Cost
			if err != nil {
				if opts.Monitor.Stopped() && (errors.Is(err, llm.ErrRateLimited) || errors.Is(err, llm.ErrCreditsRequired)) {
					res.Left++
					continue
				}
				res.Failed = append(res.Failed, fmt.Sprintf("endpoints of %s: %v", pkg, err))
				continue
			}
			if err := opts.Store.Put(key, cache.Entry{Blocks: resp.Blocks, Cost: resp.Cost}); err != nil {
				res.Failed = append(res.Failed, fmt.Sprintf("endpoints of %s: %v", pkg, err))
			}
			split(resp.Blocks)
		}
	}
	return res
}

// APICalls は DescribeEndpoints が呼びうる回数の上限を返す。
func APICalls(g *graph.Graph) int {
	n := 0
	for _, eps := range UndefinedEndpoints(g) {
		n += (len(eps) + apiChunk - 1) / apiChunk
	}
	return n
}
