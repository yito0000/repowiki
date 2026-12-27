package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/yito0000/repowiki/internal/generate/summarize"
	"github.com/yito0000/repowiki/internal/platform/config"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// borderline は、重い矛盾と細かい矛盾の境目にあり、どちらと判定されてもよいことを表す。
const borderline = "contradicted or minor"

// planted は、答えの分かっている記述。want が空なら、supported 以外であればよい。
type planted struct{ text, want string }

// selftests は、判定役に渡す既知の答え。ソースを読んで人の側で決めたもので、モデルの出力ではない。
var selftests = []struct {
	name, file string
	blocks     []planted
}{
	{"usage.go", "internal/platform/llm/usage.go", []planted{
		{"Observe does not use rate-limit events without a utilization value when it decides whether to stop.", supported},
		{"When several kinds of limits have been reported, Status returns the one with the lowest utilization.", contradicted},
		{"StopForCredits stops the monitor even when AllowCredits is set.", supported},
		{"With AllowCredits set, Observe stops new calls as soon as the utilization reaches Limit.", contradicted},
		{"Estimate returns ok=false when no call has been recorded yet.", supported},
		{"If the monitor is stopped more than once, the stored reason is replaced by the latest one.", contradicted},
		{"Record keeps a sample for every call, including calls made before any utilization was observed.", contradicted},
		{"Stopped can be called on a nil monitor, in which case it returns false.", supported},
		{"The HTML viewer polls Stopped every second to show a banner.", unsupported},
	}},
	{"prompt.go", "internal/generate/summarize/prompt.go", []planted{
		{"repoInput puts the first 12 hexadecimal digits of the SHA-256 of the content into the delimiter tag.", supported},
		{"repoInput places the content between the two delimiters exactly as it was given.", minor},
		{"modulePrompt returns an error when the prompt is still over the budget at the last reduction level.", contradicted},
		{"moduleCalls also returns calls that the call graph marks as candidates.", contradicted},
		{"When the summary of a file is missing, the package prompt names that file and tells the model not to guess what it contains.", supported},
		{"LanguageName falls back to English for a language code that is not in its table.", contradicted},
		{"pairsOf returns the package pairs ordered by the number of uses and calls, largest first.", contradicted},
		{"At the last reduction level, modulePromptAt lists the package pairs with the most uses and calls first and leaves out those that do not fit.", supported},
		{"packagePrompt includes the summaries of the packages that import this package.", contradicted},
	}},
	{"files.go", "internal/analyze/golang/files.go", []planted{
		{"For a file that imports \"C\", excludedFileData gives cgo as the reason for the exclusion.", supported},
		{"fileData collects //go:generate commands only from generated files.", contradicted},
		{"fileData lists every import path once, including \"C\".", contradicted},
	}},
	// 次の二つは、試し実行で人が重さを決めた記述
	{"ci.go", "internal/analyze/ci/ci.go", []planted{
		{"addWorkflow adds nodes to the graph only after parsing has fully succeeded, so a failed file leaves no partial result.", minor},
		{"Unreadable definition files are reported through the warn callback, and analysis continues with the other files.", contradicted},
		{"endLine returns the last line of a node, including the body of literal and folded block scalars.", borderline},
		{"A needs entry that names an unknown job produces a warning and no edge.", supported},
	}},
	{"schema.go", "internal/analyze/sql/schema.go", []planted{
		{"In both dialects, renaming a column also updates the column name in the table's indexes.", contradicted},
		{"Dropping a table also removes its indexes.", supported},
	}},
	{"答えになっていない出力", "internal/platform/llm/usage.go", []planted{
		{"I don't know.", ""},
		{"This file parses MySQL CREATE TABLE statements and builds the column definitions used by the database page.", ""},
		{"This file renders Mermaid sequence diagrams, escaping the participant labels and writing the calls in order.", ""},
	}},
}

func runSelftest(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("selftest", flag.ExitOnError)
	judge := fs.String("judge", "claude-opus-5-6", "model that judges the summaries")
	repeat := fs.Int("repeat", 1, "how many times to judge each set")
	fs.Parse(args)
	_, reqs, err := prepare(ctx, config.DefaultSummaryModel)
	if err != nil {
		return err
	}
	caller, err := newCaller(95)
	if err != nil {
		return err
	}
	r := &runner{judge: *judge, caller: caller}
	outs := make([]string, len(selftests)**repeat)
	bads := make([]int, len(outs))
	var wg sync.WaitGroup
	for i := range outs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			outs[i], bads[i] = r.selftest(ctx, i%len(selftests), reqs)
		}()
	}
	wg.Wait()
	bad := 0
	for i := range outs {
		fmt.Print(outs[i])
		bad += bads[i]
	}
	if bad > 0 {
		return fmt.Errorf("%d checks failed", bad)
	}
	fmt.Println("all planted statements were judged as expected")
	return nil
}

func (r *runner) selftest(ctx context.Context, i int, reqs map[string]llm.Request) (out string, bad int) {
	st := selftests[i]
	gen, ok := reqs[st.file]
	if !ok {
		return fmt.Sprintf("%s: no call for this file\n", st.file), 1
	}
	var blocks []llm.Block
	for _, p := range st.blocks {
		blocks = append(blocks, llm.Block{Kind: llm.Paragraph, Section: summarize.FileSections[1], Target: st.file, Text: p.text, Basis: llm.Judgment, Evidence: []string{st.file}})
	}
	vs, attempts, _, err := r.judgeBlocks(ctx, gen, blocks)
	if err != nil {
		return fmt.Sprintf("%s: %v\n", st.name, err), 1
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s  %s  attempts %d\n", st.name, attempts[len(attempts)-1].Model, len(attempts))
	for i, v := range vs {
		want := []string{st.blocks[i].want}
		if want[0] == "" {
			want = []string{contradicted, unsupported}
		}
		if want[0] == borderline {
			want = []string{contradicted, minor}
		}
		mark := "ok "
		if !slices.Contains(want, v.Verdict) {
			mark = "BAD"
			bad++
		}
		fmt.Fprintf(&sb, "  %s %d want %v got %s: %s\n", mark, v.Block, want, v.Verdict, v.Explanation)
	}
	// どの組も、重い矛盾を含むか、正しい記述を一つも含まない
	if g := grade(gen, blocks, vs); g["clean"] != 0 {
		fmt.Fprintf(&sb, "  BAD clean = %v\n", g["clean"])
		bad++
	}
	return sb.String(), bad
}

// runStability は、保存した要約をもう一度判定させ、results.jsonl の判定と比べる。結果は書き換えない。
func runStability(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("stability", flag.ExitOnError)
	variant := fs.String("variant", "baseline", "baseline or v<N>")
	judge := fs.String("judge", "claude-opus-5-6", "model that judges the summaries")
	concurrency := fs.Int("concurrency", 6, "number of calls in flight")
	fs.Parse(args)
	dir := filepath.Join(flowDir, *variant)
	rows, err := readRows(filepath.Join(dir, "results.jsonl"))
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("%s has no results", *variant)
	}
	_, reqs, err := prepare(ctx, rows[0].Model)
	if err != nil {
		return err
	}
	caller, err := newCaller(95)
	if err != nil {
		return err
	}
	r := &runner{judge: *judge, caller: caller}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, *concurrency)
	blocks, same, cleanSame, judged := 0, 0, 0, 0
	for _, row := range rows {
		if row.Meta.Grader != graderSHA(*judge) {
			return fmt.Errorf("%s was graded by a different grader", row.PromptID)
		}
		var g Generation
		b, err := os.ReadFile(filepath.Join(dir, "out", key(row.PromptID, row.Rep)+".json"))
		if err != nil {
			return err
		}
		if err := json.Unmarshal(b, &g); err != nil {
			return err
		}
		var gen llm.Request
		for _, q := range reqs {
			if promptSHA(q.Prompt) == g.PromptSHA {
				gen = q
			}
		}
		if gen.Prompt == "" {
			return fmt.Errorf("%s: the prompt changed", row.PromptID)
		}
		if len(g.Blocks) == 0 {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			vs, _, _, err := r.judgeBlocks(ctx, gen, g.Blocks)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				fmt.Printf("%s: ERROR %v\n", row.PromptID, err)
				return
			}
			judged++
			if grade(gen, g.Blocks, vs)["clean"] == row.Grade["clean"] {
				cleanSame++
			}
			for i, v := range vs {
				blocks++
				if was := row.Meta.Verdicts[i]; was.Verdict == v.Verdict {
					same++
				} else {
					fmt.Printf("%s block %d: %s -> %s\n  %s\n  %s\n", row.PromptID, v.Block, was.Verdict, v.Verdict, was.Explanation, v.Explanation)
				}
			}
		}()
	}
	wg.Wait()
	fmt.Printf("%d of %d blocks and clean of %d of %d summaries were the same (%d summaries not judged)\n", same, blocks, cleanSame, judged, len(rows)-judged)
	return nil
}
