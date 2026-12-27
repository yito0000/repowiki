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

// DatabaseSections はテーブルと列の用途の説明の節。
var DatabaseSections = []string{"purpose"}

// DatabaseBatch は一回の呼び出しで説明させるテーブルの数の上限。
const DatabaseBatch = 50

// DatabaseResult は用途の説明の結果。
type DatabaseResult struct {
	// Keys はこの結果を作った呼び出しのキャッシュキー。プロダクト概要のキーの材料にする。
	Keys []string
	// Tables はテーブルのノード ID ごとの説明のブロック。Target はテーブルか列のノード ID。
	Tables map[string][]llm.Block
	Cost   float64
	// Calls は claude を起動した回数（失敗した起動も数える）。Left は利用上限で止まって呼ばなかった回数。
	Calls, Left int
	Failed      []string
}

// DescribeTables は、DDL のコメントがないテーブルと列の用途を、スキーマの出どころ（データベース）ごとに書かせる。
// テーブルが DatabaseBatch を超えたら分けて呼ぶ。コメントのある列とテーブルは渡さない。結果はキャッシュする。
// キャッシュキーは、共通の部品に、渡したテーブルと列のノードの内容ハッシュと、対応する型の内容ハッシュを加えて作る。
func DescribeTables(ctx context.Context, opts Options, g *graph.Graph, sources []string) DatabaseResult {
	res := DatabaseResult{Tables: map[string][]llm.Block{}}
	r := &Runner{opts: opts}
	bySource := map[string][]graph.Node{}
	for _, t := range g.NodesOfKind(graph.KindTable) {
		td, _ := graph.Data[*graph.TableData](t)
		bySource[td.Source] = append(bySource[td.Source], t)
	}
	tableOf := map[string]string{}
	for _, src := range sources {
		var pending []graph.Node
		for _, t := range bySource[src] {
			if len(undescribed(g, t)) > 0 {
				pending = append(pending, t)
			}
		}
		for start := 0; start < len(pending); start += DatabaseBatch {
			batch := pending[start:min(start+DatabaseBatch, len(pending))]
			prompt, targets, allowed, keyParts := databasePrompt(r, g, src, batch)
			for _, id := range targets {
				if n, ok := g.Node(id); ok && n.Kind == graph.KindColumn {
					cd, _ := graph.Data[*graph.ColumnData](n)
					tableOf[id] = cd.Table
				} else {
					tableOf[id] = id
				}
			}
			key := cache.Key(keyParts...)
			res.Keys = append(res.Keys, key)
			split := func(blocks []llm.Block) {
				for _, b := range blocks {
					if t, ok := tableOf[b.Target]; ok {
						res.Tables[t] = append(res.Tables[t], b)
					}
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
			req := llm.Request{Stage: llm.StagePage, Model: opts.Models.Page, Prompt: prompt, Sections: DatabaseSections, Targets: targets, Allowed: allowed, Budget: opts.Budget}
			resp, err := opts.Client.Complete(ctx, req)
			res.Calls += 1 + resp.Retries
			res.Cost += resp.Cost
			if err != nil {
				if opts.Monitor.Stopped() && (errors.Is(err, llm.ErrRateLimited) || errors.Is(err, llm.ErrCreditsRequired)) {
					res.Left++
					continue
				}
				res.Failed = append(res.Failed, fmt.Sprintf("table descriptions of %s: %v", src, err))
				continue
			}
			if err := opts.Store.Put(key, cache.Entry{Blocks: resp.Blocks, Cost: resp.Cost}); err != nil {
				res.Failed = append(res.Failed, fmt.Sprintf("table descriptions of %s: %v", src, err))
			}
			split(resp.Blocks)
		}
	}
	return res
}

// undescribed は、DDL のコメントがないので説明を書かせるテーブルと列のノードを返す。
func undescribed(g *graph.Graph, t graph.Node) []graph.Node {
	var out []graph.Node
	if td, _ := graph.Data[*graph.TableData](t); td.Comment == "" {
		out = append(out, t)
	}
	for _, e := range g.Outgoing(t.ID, graph.EdgeContains) {
		if c, ok := g.Node(e.To); ok && c.Kind == graph.KindColumn {
			if cd, _ := graph.Data[*graph.ColumnData](c); cd.Comment == "" {
				out = append(out, c)
			}
		}
	}
	return out
}

func databasePrompt(r *Runner, g *graph.Graph, source string, tables []graph.Node) (string, []string, []string, []string) {
	var sb strings.Builder
	sb.WriteString(r.header("Describe the purpose of the database tables and columns below: what each table records and what each column means. "+
		"Base the description on the names, the types, the constraints, and the Go types that read or write the table; do not guess business rules that are not visible there. "+
		"Write one short block for each given target, with `target` set to that target. Skip a target only when nothing can be said about it.", DatabaseSections))
	keyParts := []string{KindDatabase, templateVersion(KindDatabase), r.opts.Models.Page}
	keyParts = append(keyParts, r.opts.Common...)
	keyParts = append(keyParts, source)
	var targets, allowed []string
	for _, t := range tables {
		td, _ := graph.Data[*graph.TableData](t)
		allowed = append(allowed, t.ID)
		keyParts = append(keyParts, t.ID, graph.ContentHash(t))
		var tb strings.Builder
		fmt.Fprintf(&tb, "table %s\n", td.DisplayName())
		if td.Comment == "" {
			targets = append(targets, t.ID)
		}
		for _, c := range undescribed(g, t) {
			if c.Kind != graph.KindColumn {
				continue
			}
			cd, _ := graph.Data[*graph.ColumnData](c)
			targets = append(targets, c.ID)
			allowed = append(allowed, c.ID)
			keyParts = append(keyParts, c.ID, graph.ContentHash(c))
			fmt.Fprintf(&tb, "column id=%s name=%s type=%s notNull=%v default=%q primaryKey=%v", c.ID, cd.Name, cd.Type, cd.NotNull, cd.Default, cd.PrimaryKey)
			for _, e := range g.Outgoing(c.ID, graph.EdgeForeignKey) {
				fmt.Fprintf(&tb, " references=%s", e.To)
			}
			tb.WriteString("\n")
		}
		for _, con := range td.Constraints {
			fmt.Fprintf(&tb, "constraint %s %s columns=%v refTable=%s expr=%q\n", con.Kind, con.Name, con.Columns, con.RefTable, con.Expr)
		}
		fmt.Fprintf(&sb, "\nTable id=%s (target=%s)\n", t.ID, t.ID)
		sb.WriteString(repoInput("table=\""+t.ID+"\"", tb.String()))
		for _, e := range g.Incoming(t.ID, graph.EdgeMapsTo) {
			n, ok := g.Node(e.From)
			if !ok {
				continue
			}
			d, _ := graph.Data[*graph.DeclData](n)
			if d == nil {
				continue
			}
			allowed = append(allowed, n.ID)
			keyParts = append(keyParts, n.ID, graph.ContentHash(n))
			fmt.Fprintf(&sb, "Go type id=%s that reads or writes the table\n", n.ID)
			sb.WriteString(repoInput("type=\""+n.ID+"\"", d.Source))
		}
	}
	return sb.String(), targets, allowed, keyParts
}
