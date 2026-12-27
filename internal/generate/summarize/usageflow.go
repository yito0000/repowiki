package summarize

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/yito0000/repowiki/internal/generate/designdoc"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// usageFlowLimit は利用の流れの数の上限。代表的なものだけを読めるように、少なくする。
const usageFlowLimit = 5

// usageFlowBudget は利用の流れの入力の上限（トークン）。テストで小さくする。
var usageFlowBudget = UseCaseInputBudget

// UsageFlowResult は利用の流れの結果。
type UsageFlowResult struct {
	// Keys はこの結果を作った呼び出しのキャッシュキー。プロダクト概要のキーの材料にする。
	Keys        []string
	Flows       []designdoc.UsageFlow
	Cost        float64
	Calls, Left int
	Failed      []string
}

// UsageFlowCalls は DescribeUsageFlows が呼びうる回数を返す。入口が一つでは順がないので呼ばない。
func UsageFlowCalls(entries []designdoc.UsageEntry) int {
	if len(entries) < 2 {
		return 0
	}
	return 1
}

// DescribeUsageFlows は、利用者が一つの用を済ませるために複数の入口を使う順を、一回の呼び出しで書かせる。結果はキャッシュする。
// 入力は、入口の一覧、順が書かれていそうなテストと文書、DescribeUseCases が書いた流れの説明（useCases、ユースケースの ID ごと）である。
// キャッシュキーには、共通の部品とプロンプトの全文を入れる。どの入力が変わっても作り直すためである。
func DescribeUsageFlows(ctx context.Context, opts Options, glossary Glossary, entries []designdoc.UsageEntry, useCases map[string][]llm.Block) UsageFlowResult {
	var res UsageFlowResult
	if UsageFlowCalls(entries) == 0 {
		return res
	}
	prompt, clues := usageFlowPrompt(opts, glossary, entries, useCases)
	parts := append([]string{KindUsageFlow, templateVersion(KindUsageFlow), opts.Models.Page}, opts.Common...)
	key := cache.Key(append(parts, prompt)...)
	res.Keys = []string{key}
	if e, ok, err := opts.Store.Get(key); err == nil && ok {
		if flows, err := decodeUsageFlows(e.Raw, entries, clues); err == nil {
			res.Flows = flows
			return res
		}
	}
	if opts.Monitor.Stopped() {
		res.Left++
		return res
	}
	fail := func(err error) UsageFlowResult {
		res.Failed = append(res.Failed, fmt.Sprintf("usage flows: %v", err))
		return res
	}
	check := func(raw json.RawMessage) error {
		_, err := decodeUsageFlows(raw, entries, clues)
		return err
	}
	resp, err := opts.Client.Complete(ctx, llm.Request{Stage: llm.StagePage, Model: opts.Models.Page, Prompt: prompt, Budget: opts.Budget, Schema: usageFlowSchema(entries, clues), Check: check})
	res.Calls += 1 + resp.Retries
	res.Cost += resp.Cost
	if err != nil {
		if opts.Monitor.Stopped() && (errors.Is(err, llm.ErrRateLimited) || errors.Is(err, llm.ErrCreditsRequired)) {
			res.Left++
			return res
		}
		return fail(err)
	}
	if res.Flows, err = decodeUsageFlows(resp.Raw, entries, clues); err != nil {
		return fail(fmt.Errorf("%w: %v", llm.ErrInvalidResponse, err))
	}
	if err := opts.Store.Put(key, cache.Entry{Raw: resp.Raw, Cost: resp.Cost}); err != nil {
		return fail(err)
	}
	return res
}

// decodeUsageFlows は応答から流れを取り出す。渡していない入口と手掛かり、文のない段は捨てる。題か目的がないものと、二段に満たないものは、流れごと捨てる。
// llm.MaxTextLen より長い文があれば、ブロックの応答と同じく、応答の全体を誤りにする。
func decodeUsageFlows(raw json.RawMessage, entries []designdoc.UsageEntry, clues []string) ([]designdoc.UsageFlow, error) {
	var out struct {
		Flows []designdoc.UsageFlow `json:"flows"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	var flows []designdoc.UsageFlow
	for i, f := range out.Flows {
		texts := []string{f.Title, f.Purpose}
		for _, s := range f.Steps {
			texts = append(texts, s.Text)
		}
		if slices.ContainsFunc(texts, func(s string) bool { return utf8.RuneCountInString(s) > llm.MaxTextLen }) {
			return nil, fmt.Errorf("flow %d has a text longer than %d characters", i, llm.MaxTextLen)
		}
		f.Clues = slices.DeleteFunc(f.Clues, func(id string) bool { return !slices.Contains(clues, id) })
		f.Steps = slices.DeleteFunc(f.Steps, func(s designdoc.UsageStep) bool {
			return strings.TrimSpace(s.Text) == "" || !slices.ContainsFunc(entries, func(e designdoc.UsageEntry) bool { return e.ID == s.Entry })
		})
		if strings.TrimSpace(f.Title) != "" && strings.TrimSpace(f.Purpose) != "" && len(f.Steps) >= 2 && len(flows) < usageFlowLimit {
			flows = append(flows, f)
		}
	}
	return flows, nil
}

func usageFlowSchema(entries []designdoc.UsageEntry, clues []string) json.RawMessage {
	var entryIDs []string
	for _, e := range entries {
		entryIDs = append(entryIDs, e.ID)
	}
	oneOf := func(ids []string) map[string]any {
		s := map[string]any{"type": "string"}
		if len(ids) > 0 && len(ids) <= llm.EnumLimit {
			s["enum"] = ids
		}
		return s
	}
	text := map[string]any{"type": "string", "maxLength": llm.MaxTextLen}
	object := func(props map[string]any, required ...string) map[string]any {
		return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
	}
	step := object(map[string]any{"entry": oneOf(entryIDs), "text": text}, "entry", "text")
	flow := object(map[string]any{
		"title":   text,
		"purpose": text,
		"clues":   map[string]any{"type": "array", "items": oneOf(clues)},
		"steps":   map[string]any{"type": "array", "items": step},
	}, "title", "purpose", "clues", "steps")
	b, _ := json.Marshal(object(map[string]any{"flows": map[string]any{"type": "array", "items": flow, "maxItems": usageFlowLimit}}, "flows"))
	return b
}

// usageFlowPrompt は利用の流れのプロンプトと、載せた手掛かりの ID を返す。
// 上限を超えるときも入口は省かない。手掛かり、流れの説明の順に収まるだけ載せ、省いた数を書く。
func usageFlowPrompt(opts Options, glossary Glossary, entries []designdoc.UsageEntry, useCases map[string][]llm.Block) (string, []string) {
	g := opts.Graph
	r := &Runner{opts: opts}
	var sb strings.Builder
	sb.WriteString(r.headerFor("Describe the typical orders in which someone uses this application: flows that use several of the entry points below, one after another, to get one thing done. "+
		"Examples of such flows are to look at a list, create an item, and open its page; or to register a product, upload its image, and open its page.",
		fmt.Sprintf("- Return only the JSON that matches the given schema: an object whose `flows` is an array of at most %d flows. Choose the flows that a newcomer should learn first.\n", usageFlowLimit)+
			"- Each flow is one thing that a user wants to get done. `title` is a short name for it, and `purpose` says in one or two sentences who does it and what they have in the end. Use the words of the user in both, not names from the code.\n"+
			"- `steps` has at least two steps, in the order in which they happen. `entry` is the ID of one of the entry points below. Never use anything else as a step.\n"+
			"- `text` says in one or two sentences what the user does and gets in that step, and what the next step needs from it, such as the ID of the item that was created.\n"+
			"- Prefer the orders that the tests and documents below show, and list the IDs of the ones that show the order in `clues`. A test or document that only mentions the entry points does not show an order.\n"+
			"- If nothing below shows an order, infer one only when an entry point needs something that another one produces, and leave `clues` empty.\n"+
			"- Returning no flows is a correct answer when the entry points are independent of each other.\n"+
			"- Do not write code blocks, tables, diagrams, headings, or line numbers.\n"))
	sb.WriteString(glossary.Text())
	var list strings.Builder
	for _, e := range entries {
		fmt.Fprintf(&list, "- id=%s title=%q", e.ID, e.Title)
		if d := entryDescription(g, e.ID); d != "" {
			list.WriteString(": " + d)
		}
		list.WriteString("\n")
	}
	sb.WriteString("\nEntry points:\n" + repoInput("entries", list.String()))

	// fits は、収まるなら part を足す
	fits := func(part string) bool {
		if estimateTokens(sb.String())+estimateTokens(part) > usageFlowBudget {
			return false
		}
		sb.WriteString(part)
		return true
	}
	var clues []string
	omitted := 0
	for _, c := range usageClues(g, entries) {
		if fits(fmt.Sprintf("\nClue id=%s (%s that mentions %s)\n", c.id, c.kind, strings.Join(c.entries, ", ")) + repoInput("clue=\""+c.id+"\"", c.text)) {
			clues = append(clues, c.id)
		} else {
			omitted++
		}
	}
	if omitted > 0 {
		fmt.Fprintf(&sb, "\n(%d more tests and documents were omitted to fit the input limit)\n", omitted)
	}
	omitted = 0
	for _, e := range entries {
		if text := blocksText(useCases[e.ID]); text != "" && !fits("\nWhat happens inside id="+e.ID+"\n"+repoInput("usecase=\""+e.ID+"\"", text)) {
			omitted++
		}
	}
	if omitted > 0 {
		fmt.Fprintf(&sb, "\n(%d more descriptions of entry points were omitted to fit the input limit)\n", omitted)
	}
	return sb.String(), clues
}

// entryDescription は、入口を作った人が書いた一行の説明を返す。コマンドの短い説明、OpenAPI 定義の要約か説明、.proto のコメントから取る。
func entryDescription(g *graph.Graph, id string) string {
	n, _ := g.Node(id)
	text := ""
	switch d := n.Data.(type) {
	case *graph.CommandData:
		text = d.Short
	case *graph.EndpointData:
		for _, e := range g.Incoming(id, graph.EdgeSpecifies) {
			op, _ := g.Node(e.From)
			if od, ok := graph.Data[*graph.APIOperationData](op); ok && text == "" {
				if text = od.Summary; text == "" {
					text = od.Description
				}
			}
		}
	case *graph.DeclData: // gRPC のサービスの実装のメソッド
		for _, s := range g.Incoming(d.Package+"#"+d.Receiver, graph.EdgeServes) {
			for _, e := range g.Incoming(s.From, graph.EdgeSpecifies) {
				rpc, _ := g.Node(e.From)
				if rd, ok := graph.Data[*graph.RPCMethodData](rpc); ok && d.Receiver+"."+rd.Method == n.Name {
					text = rd.Comment
				}
			}
		}
	}
	return strings.Join(strings.Fields(text), " ")
}

// blocksText はブロックの本文だけを並べる。根拠の ID を使わせない入力に使う。
func blocksText(blocks []llm.Block) string {
	var texts []string
	for _, b := range blocks {
		texts = append(texts, strings.Join(strings.Fields(b.Text), " "))
	}
	return strings.Join(texts, "\n")
}
