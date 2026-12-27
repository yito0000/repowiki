package main

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/yito0000/repowiki/internal/platform/config"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// 採点に関わるファイル。ハッシュを各行に残し、採点の仕方が違う結果を混ぜないようにする。
//
//go:embed judge.go
var graderFiles embed.FS

func graderSHA(judge string) string {
	b, err := graderFiles.ReadFile("judge.go")
	if err != nil {
		panic(err)
	}
	h := sha256.Sum256([]byte(judge + "\n" + strings.ReplaceAll(string(b), "\r\n", "\n")))
	return hex.EncodeToString(h[:])[:12]
}

// Generation は生成の結果。採点とは別に保存し、採点の仕方を変えても生成し直さずに済むようにする。
type Generation struct {
	Model     string      `json:"model"`
	PromptSHA string      `json:"prompt_sha"`
	Blocks    []llm.Block `json:"blocks"`
	Attempts  []Attempt   `json:"attempts"`
}

// Row は results.jsonl の一行。
type Row struct {
	PromptID    string             `json:"prompt_id"`
	Rep         int                `json:"rep"`
	Prompt      string             `json:"prompt"`
	Tags        []string           `json:"tags"`
	Status      string             `json:"status"`
	StopReason  string             `json:"stop_reason"`
	Grade       map[string]float64 `json:"grade"`
	Explanation map[string]string  `json:"explanation,omitempty"`
	Model       string             `json:"model"`
	Usage       Usage              `json:"usage"`
	LatencyS    float64            `json:"latency_s"`
	JudgeModel  string             `json:"judge_model,omitempty"`
	JudgeUsage  *Usage             `json:"judge_usage,omitempty"`
	Meta        Meta               `json:"meta"`
}

// Meta は、レポートには出さない記録。
type Meta struct {
	Grader    string    `json:"grader"`
	PromptSHA string    `json:"prompt_sha"`
	Commit    string    `json:"commit"`
	Attempts  int       `json:"attempts"`
	Dropped   int       `json:"dropped_blocks"`
	Judge     int       `json:"judge_attempts"`
	Verdicts  []Verdict `json:"verdicts"`
	// ReportedCost は Claude Code が計算した生成の費用（USD）。
	ReportedCost float64 `json:"reported_cost_usd"`
}

type turn struct {
	Role    string `json:"role"`
	Name    string `json:"name,omitempty"`
	Content string `json:"content"`
}

var variantName = regexp.MustCompile(`^(baseline|v[1-9][0-9]*)$`)

type runner struct {
	dir, model, judge, commit string
	timeout                   time.Duration
	caller                    *Caller
	mu                        sync.Mutex
}

func loadCases() (CaseSet, error) {
	var cs CaseSet
	b, err := os.ReadFile(casesFile)
	if err != nil {
		return cs, err
	}
	return cs, json.Unmarshal(b, &cs)
}

// prepare は、入力の一覧と、いまのコードが作るプロンプトを返す。
func prepare(ctx context.Context, model string) (CaseSet, map[string]llm.Request, error) {
	cs, err := loadCases()
	if err != nil {
		return cs, nil, err
	}
	tmp, err := os.MkdirTemp("", "filesummary-src-")
	if err != nil {
		return cs, nil, err
	}
	defer os.RemoveAll(tmp)
	src := filepath.Join(tmp, "src")
	if err := checkout(ctx, ".", cs.Commit, src); err != nil {
		return cs, nil, err
	}
	reqs, err := Capture(ctx, src, model, cs.Language, filepath.Join(tmp, "store"))
	if err != nil {
		return cs, nil, err
	}
	for _, c := range cs.Cases {
		if r, ok := reqs[c.Files[0]]; !ok || !slices.Equal(r.Targets, c.Files) {
			return cs, nil, fmt.Errorf("case %s: the files of the call changed", c.ID)
		}
	}
	return cs, reqs, nil
}

func newCaller(limit int) (*Caller, error) {
	if os.Getenv("ANTHROPIC_API_KEY") != "" || os.Getenv("ANTHROPIC_AUTH_TOKEN") != "" {
		return nil, errors.New("ANTHROPIC_API_KEY or ANTHROPIC_AUTH_TOKEN is set; unset it so that the subscription login is used")
	}
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return &Caller{Self: self, Env: childEnv(os.Environ()), Monitor: &llm.UsageMonitor{Limit: float64(limit) / 100}}, nil
}

func runEval(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	variant := fs.String("variant", "baseline", "baseline or v<N>")
	model := fs.String("model", config.DefaultSummaryModel, "model that writes the summaries")
	judge := fs.String("judge", "claude-opus-5-6", "model that judges the summaries")
	reps := fs.Int("reps", 1, "number of repetitions per case")
	only := fs.String("only", "", "comma-separated case IDs (default: all)")
	concurrency := fs.Int("concurrency", 4, "number of cases in flight")
	limit := fs.Int("usage-limit", 95, "stop starting cases at this percentage of the subscription limit")
	timeout := fs.Duration("timeout", 20*time.Minute, "wall-clock ceiling per case")
	regrade := fs.Bool("regrade", false, "grade the saved summaries again when the grader changed")
	fs.Parse(args)
	if !variantName.MatchString(*variant) || *reps < 1 || *concurrency < 1 {
		return errors.New("-variant must be baseline or v<N>, and -reps and -concurrency must be positive")
	}
	if *model == *judge {
		return errors.New("the judge must not be the model under test")
	}
	cs, reqs, err := prepare(ctx, *model)
	if err != nil {
		return err
	}
	cases := cs.Cases
	if *only != "" {
		cases = nil
		for _, id := range strings.Split(*only, ",") {
			i := slices.IndexFunc(cs.Cases, func(c Case) bool { return c.ID == id })
			if i < 0 {
				return fmt.Errorf("no case %q", id)
			}
			cases = append(cases, cs.Cases[i])
		}
	}
	caller, err := newCaller(*limit)
	if err != nil {
		return err
	}
	r := &runner{dir: filepath.Join(flowDir, *variant), model: *model, judge: *judge, commit: cs.Commit, timeout: *timeout, caller: caller}
	for _, d := range []string{"traces", "out", "review"} {
		if err := os.MkdirAll(filepath.Join(r.dir, d), 0o755); err != nil {
			return err
		}
	}
	prompts := map[string]string{}
	for _, c := range cs.Cases {
		prompts[c.ID] = promptSHA(reqs[c.Files[0]].Prompt)
	}
	done, err := r.existing(prompts, *regrade)
	if err != nil {
		return err
	}
	type job struct {
		c   Case
		rep int
	}
	var jobs []job
	for rep := range *reps {
		for _, c := range cases {
			if !done[key(c.ID, rep)] {
				jobs = append(jobs, job{c, rep})
			}
		}
	}
	fmt.Printf("%s: %d to run, %d already done\n", *variant, len(jobs), len(cases)**reps-len(jobs))
	start := time.Now()
	sem := make(chan struct{}, *concurrency)
	var wg sync.WaitGroup
	var failed, skipped int
	for _, j := range jobs {
		sem <- struct{}{}
		if caller.Monitor.Stopped() || caller.Fatal() != nil || ctx.Err() != nil {
			skipped++
			<-sem
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			row, err := r.one(ctx, j.c, j.rep, reqs[j.c.Files[0]])
			if err != nil {
				r.mu.Lock()
				failed++
				r.mu.Unlock()
				fmt.Printf("%-40s rep %d  ERROR %v\n", j.c.ID, j.rep, err)
				return
			}
			fmt.Printf("%-40s rep %d  wrong %.0f  minor %.0f  unverified %.0f  of %.0f blocks  %.0fs\n", j.c.ID, j.rep, row.Grade["wrong"], row.Grade["minor"], row.Grade["unverified"], row.Grade["blocks"], row.LatencyS)
		}()
	}
	wg.Wait()
	fmt.Printf("finished in %s: %d failed, %d not started\n", time.Since(start).Round(time.Second), failed, skipped)
	if err := caller.Fatal(); err != nil {
		return fmt.Errorf("stopped: %w", err)
	}
	if caller.Monitor.Stopped() {
		reason, rl, _ := caller.Monitor.Status()
		return fmt.Errorf("stopped: %s (%.0f%%); run the same command again after %s", reason, rl.Utilization*100, rl.ResetsAt.Local().Format("01-02 15:04"))
	}
	if failed > 0 {
		return fmt.Errorf("%d cases failed; see %s and run the same command again", failed, filepath.Join(r.dir, "errors.jsonl"))
	}
	return nil
}

func key(id string, rep int) string { return fmt.Sprintf("%s_rep%d", id, rep) }

// readRows は results.jsonl を読む。書きかけの行があれば誤りにする。
func readRows(file string) ([]Row, error) {
	b, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rows []Row
	for i, l := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		var row Row
		if err := json.Unmarshal([]byte(l), &row); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", file, i+1, err)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// existing は、済んだ組を返す。モデル、プロンプト、採点の仕方のどれかが違う行があれば、混ぜずに誤りにする。
// prompts は、ケースの ID から、いまのプロンプトのハッシュへの対応。
func (r *runner) existing(prompts map[string]string, regrade bool) (map[string]bool, error) {
	file := filepath.Join(r.dir, "results.jsonl")
	rows, err := readRows(file)
	if err != nil {
		return nil, err
	}
	done := map[string]bool{}
	var keep []byte
	stale := 0
	for _, row := range rows {
		if row.Model != r.model {
			return nil, fmt.Errorf("%s holds results of %s; use another -variant for %s", r.dir, row.Model, r.model)
		}
		if row.Meta.PromptSHA != prompts[row.PromptID] {
			return nil, fmt.Errorf("%s holds a result of %s for another prompt; use another -variant", r.dir, row.PromptID)
		}
		if row.Meta.Grader != graderSHA(r.judge) {
			stale++
			continue
		}
		done[key(row.PromptID, row.Rep)] = true
		b, err := json.Marshal(row)
		if err != nil {
			return nil, err
		}
		keep = append(append(keep, b...), '\n')
	}
	if stale == 0 {
		return done, nil
	}
	if !regrade {
		return nil, fmt.Errorf("%d rows were graded by a different grader; pass -regrade to grade the saved summaries again", stale)
	}
	return done, os.WriteFile(file, keep, 0o644)
}

func (r *runner) appendLine(name string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	f, err := os.OpenFile(filepath.Join(r.dir, name), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(append(b, '\n'))
	return errors.Join(err, f.Close())
}

// failure は、採点できなかった回を errors.jsonl に残す。results.jsonl には入れない。
func (r *runner) failure(c Case, rep int, stage string, attempts []Attempt, err error) error {
	class := "harness"
	if errors.Is(err, context.DeadlineExceeded) {
		class = "timeout"
	} else if stage == "judge" {
		class = "grader"
	}
	model := r.model
	if stage == "judge" {
		model = r.judge
	}
	werr := r.appendLine("errors.jsonl", map[string]any{
		"prompt_id": c.ID, "rep": rep, "failure_class": class, "stage": stage, "error": err.Error(),
		"model": model, "usage": totalUsage(attempts), "attempts": attempts,
	})
	return errors.Join(err, werr)
}

func writeJSON(file string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(file, append(b, '\n'), 0o644)
}

func (r *runner) one(ctx context.Context, c Case, rep int, gen llm.Request) (Row, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	k := key(c.ID, rep)
	out := filepath.Join(r.dir, "out", k+".json")
	var g Generation
	if b, err := os.ReadFile(out); err == nil {
		if err := json.Unmarshal(b, &g); err != nil {
			return Row{}, err
		}
		if g.Model != r.model || g.PromptSHA != promptSHA(gen.Prompt) {
			return Row{}, r.failure(c, rep, "generate", nil, fmt.Errorf("%s was made by another model or prompt; use another -variant", out))
		}
	} else {
		resp, attempts, err := r.caller.Complete(ctx, gen)
		if err != nil {
			return Row{}, r.failure(c, rep, "generate", attempts, err)
		}
		g = Generation{Model: r.model, PromptSHA: promptSHA(gen.Prompt), Blocks: resp.Blocks, Attempts: attempts}
		if err := writeJSON(out, g); err != nil {
			return Row{}, err
		}
	}
	last := g.Attempts[len(g.Attempts)-1]
	row := Row{
		PromptID: c.ID, Rep: rep, Prompt: gen.Prompt, Tags: c.Tags, Status: "ok", StopReason: last.StopReason,
		Model: last.Model, Usage: totalUsage(g.Attempts), LatencyS: last.Seconds,
		Meta: Meta{Grader: graderSHA(r.judge), PromptSHA: g.PromptSHA, Commit: r.commit, Attempts: len(g.Attempts), Dropped: last.RawBlocks - len(g.Blocks)},
	}
	for _, a := range g.Attempts {
		row.Meta.ReportedCost += a.ReportedCost
	}
	if last.StopReason == "max_tokens" {
		row.Status = "truncated"
	}
	js, err := json.MarshalIndent(g.Blocks, "", "  ")
	if err != nil {
		return Row{}, err
	}
	trace := []turn{{Role: "user", Content: gen.Prompt}, {Role: "assistant", Content: "```json\n" + string(js) + "\n```"}}
	// 空の出力は、判定役を呼ばずに不合格にする
	if len(g.Blocks) > 0 {
		vs, attempts, prompt, err := r.judgeBlocks(ctx, gen, g.Blocks)
		if err != nil {
			return Row{}, r.failure(c, rep, "judge", attempts, err)
		}
		u := totalUsage(attempts)
		row.JudgeModel, row.JudgeUsage, row.Meta.Judge, row.Meta.Verdicts = r.judge, &u, len(attempts), vs
		vjs, err := json.MarshalIndent(vs, "", "  ")
		if err != nil {
			return Row{}, err
		}
		trace = append(trace, turn{Role: "tool_call", Name: "judge", Content: prompt}, turn{Role: "tool_result", Content: string(vjs)})
	}
	row.Grade = grade(gen, g.Blocks, row.Meta.Verdicts)
	row.Explanation = map[string]string{"wrong": explain(row.Meta.Verdicts, contradicted), "minor": explain(row.Meta.Verdicts, minor), "unverified": explain(row.Meta.Verdicts, unsupported)}
	if err := writeJSON(filepath.Join(r.dir, "traces", k+".json"), trace); err != nil {
		return Row{}, err
	}
	if err := writeReview(filepath.Join(r.dir, "review", k+".md"), c, rep, row, g.Blocks); err != nil {
		return Row{}, err
	}
	return row, r.appendLine("results.jsonl", row)
}

func (r *runner) judgeBlocks(ctx context.Context, gen llm.Request, blocks []llm.Block) ([]Verdict, []Attempt, string, error) {
	req, err := judgeRequest(r.judge, gen, blocks)
	if err != nil {
		return nil, nil, "", err
	}
	resp, attempts, err := r.caller.Complete(ctx, req)
	if err != nil {
		return nil, attempts, req.Prompt, err
	}
	vs, err := parseVerdicts(resp.Raw)
	return vs, attempts, req.Prompt, err
}

func explain(vs []Verdict, kind string) string {
	var out []string
	for _, v := range vs {
		if v.Verdict == kind {
			out = append(out, fmt.Sprintf("[%d] %s", v.Block, v.Explanation))
		}
	}
	return strings.Join(out, "\n")
}
