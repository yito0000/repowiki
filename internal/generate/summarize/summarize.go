// Package summarize はファイル、パッケージ、モジュールの要約を、依存の下流から順に LLM に書かせる。
//
// 要約は DAG の頂点として持ち、入力がそろったものから並列度の枠で実行する。
// 各頂点のキャッシュキーは入力から決まり、キャッシュにあれば LLM を呼ばない。
// 失敗が確定した要約は欠けたものとして扱い、上位はそれを抜いて作る。
package summarize

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/cache"
	"github.com/yito0000/repowiki/internal/platform/llm"
	"github.com/yito0000/repowiki/internal/platform/repofs"
)

// 節の識別子。ページの種類ごとに決め、応答のスキーマの enum で縛る。
var (
	FileSections    = []string{"overview", "details"}
	PackageSections = []string{"overview", "structure", "usage"}
	ModuleSections  = []string{"overview", "packages"}
)

// 小さなファイルをまとめる行数。
const (
	SmallFileLines = 100
	GroupMaxLines  = 400
)

// Models は段階ごとのモデル名。
type Models struct {
	Summary string
	Page    string
}

// Options は要約の実行の設定。
type Options struct {
	Graph    *graph.Graph
	RepoRoot string
	// Client は再試行と応答の検査を済ませた Client（llm.Retrying）。
	Client llm.Client
	Store  *cache.Store
	Models Models
	// Common はすべてのキーに入れる部品（ビルド構成、Go のマイナー版、生成の指示、言語、--user-settings の有無など）。
	// repowiki の版は入れない。プロンプトの変更は種類ごとのテンプレートの版（templates.go）で判定する。
	Common []string
	// Language は出力の言語（en、ja など）。
	Language string
	// Instructions は .repowiki/config.yaml の生成の指示。
	Instructions string
	Concurrency  int
	// Monitor は利用上限の監視役。nil なら判定しない。
	Monitor *llm.UsageMonitor
	// Budget は一回の呼び出しの費用の上限（USD）。
	Budget float64
	Log    func(string)
}

// Result は要約の結果。
type Result struct {
	// Files、Packages、Modules はノード ID ごとの要約のブロック。
	Files    map[string][]llm.Block
	Packages map[string][]llm.Block
	Modules  map[string][]llm.Block
	// ModuleKeys はモジュールのノード ID ごとの、モジュール要約のキャッシュキー。
	ModuleKeys map[string]string
	// Missing は要約が欠けたノード ID。
	Missing map[string]bool
	// Failed は失敗が確定した呼び出しの説明。
	Failed []string
	// Stopped は利用上限で止まったことを示す。
	Stopped bool
	// Remaining は止まったときに実行されなかった呼び出しの数。
	Remaining int
	// Calls は claude を起動した回数（失敗した起動も数える）。Cost はその費用の合計（USD）。
	Calls int
	Cost  float64
}

// Plan は実行の前に数えた呼び出し。
type Plan struct {
	// Misses はキャッシュにない呼び出しの数。Tokens はその入力のトークン数の見積もり。
	Misses, Tokens int
	// Invalidated は、入力が前回と同じなのに設定やモデルの変更でキャッシュが使えなくなった呼び出しの数。
	Invalidated int
	Total       int
}

type taskKind int

const (
	fileTask taskKind = iota
	packageTask
	moduleTask
)

// name は呼び出しの種類の名前（templates.go の表の見出し）を返す。
func (k taskKind) name() string {
	switch k {
	case fileTask:
		return KindFile
	case packageTask:
		return KindPackage
	default:
		return KindModule
	}
}

type task struct {
	id    string
	kind  taskKind
	stage llm.Stage
	// files はファイル要約の組のファイル。pkg はパッケージ、mod はモジュールのノード。
	files []graph.Node
	pkg   graph.Node
	mod   graph.Node
	deps  []*task
	// input は共通の部品とモデルを除いた入力のハッシュ。baseKey は下位が欠けていないときのキー。
	input   string
	baseKey string
	tokens  int

	done    chan struct{}
	key     string
	missing bool // 失敗したか、下位が止まって実行できなかった
	skipped bool // 利用上限で止まって実行しなかった
}

// Runner は要約を実行する。
type Runner struct {
	opts  Options
	tasks []*task
	byPkg map[string]*task
	res   *Result
	mu    sync.Mutex
	// left と leftTokens はまだ終わっていない、キャッシュにない呼び出しの数と入力のトークン数。
	left, leftTokens int
}

// New は要約の DAG を作り、キーを計算する。
func New(opts Options) (*Runner, error) {
	if opts.Concurrency < 1 {
		opts.Concurrency = 1
	}
	if opts.Log == nil {
		opts.Log = func(string) {}
	}
	r := &Runner{opts: opts, byPkg: map[string]*task{}}
	if err := r.build(); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *Runner) model(s llm.Stage) string {
	if s == llm.StageSummary {
		return r.opts.Models.Summary
	}
	return r.opts.Models.Page
}

func (r *Runner) keyOf(t *task, input string) string {
	parts := append([]string{"repowiki-summary", templateVersion(t.kind.name()), string(t.stage), r.model(t.stage)}, r.opts.Common...)
	return cache.Key(append(parts, input)...)
}

// SummaryPackages は要約の対象のパッケージ（外部テストパッケージを除く）を、依存の下流から順に返す。
func SummaryPackages(g *graph.Graph) []graph.Node {
	var pkgs []graph.Node
	in := map[string]bool{}
	for _, n := range g.NodesOfKind(graph.KindPackage) {
		if pd, _ := graph.Data[*graph.PackageData](n); pd != nil && !pd.XTest {
			pkgs = append(pkgs, n)
			in[n.ID] = true
		}
	}
	// トポロジカル順。同じ深さでは ID の順にする
	var order []graph.Node
	state := map[string]int{}
	var visit func(n graph.Node)
	visit = func(n graph.Node) {
		if state[n.ID] != 0 {
			return
		}
		state[n.ID] = 1
		for _, e := range g.Outgoing(n.ID, graph.EdgeImports) {
			if in[e.To] {
				dep, _ := g.Node(e.To)
				visit(dep)
			}
		}
		state[n.ID] = 2
		order = append(order, n)
	}
	for _, n := range pkgs {
		visit(n)
	}
	return order
}

// summaryFiles はパッケージの、要約の対象のファイル（ビルドに含まれ、テストでも生成コードでもないもの）を名前の順に返す。
func summaryFiles(g *graph.Graph, pkg graph.Node) []graph.Node {
	var out []graph.Node
	for _, e := range g.Outgoing(pkg.ID, graph.EdgeContains) {
		n, ok := g.Node(e.To)
		fd, _ := graph.Data[*graph.FileData](n)
		if !ok || fd == nil || fd.Excluded != "" || fd.Test || fd.Generated {
			continue
		}
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Groups は要約の対象のファイルを、一回の呼び出しで要約する組に分ける。
// 100 行未満のファイルは名前の順に合計 400 行を超えない範囲でまとめ、それ以外は一つずつにする。
func Groups(files []graph.Node) [][]graph.Node {
	var out [][]graph.Node
	var cur []graph.Node
	lines := 0
	for _, f := range files {
		n := f.Location.EndLine
		if n >= SmallFileLines {
			out = append(out, []graph.Node{f})
			continue
		}
		if len(cur) > 0 && lines+n > GroupMaxLines {
			out = append(out, cur)
			cur, lines = nil, 0
		}
		cur = append(cur, f)
		lines += n
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i][0].ID < out[j][0].ID })
	return out
}

func (r *Runner) build() error {
	g := r.opts.Graph
	pkgs := SummaryPackages(g)
	modTasks := map[string]*task{}
	for _, m := range g.NodesOfKind(graph.KindModule) {
		modTasks[m.ID] = &task{id: "module:" + m.ID, kind: moduleTask, stage: llm.StagePage, mod: m}
	}
	for _, pkg := range pkgs {
		pt := &task{id: "package:" + pkg.ID, kind: packageTask, stage: llm.StageSummary, pkg: pkg}
		for _, grp := range Groups(summaryFiles(g, pkg)) {
			ft := &task{id: "files:" + grp[0].ID, kind: fileTask, stage: llm.StageSummary, pkg: pkg, files: grp}
			prompt, err := r.filePrompt(ft)
			if err != nil {
				return err
			}
			ft.input = cache.Key("files", prompt)
			ft.tokens = len(prompt) / 4
			r.tasks = append(r.tasks, ft)
			pt.deps = append(pt.deps, ft)
		}
		for _, e := range g.Outgoing(pkg.ID, graph.EdgeImports) {
			if dep := r.byPkg[e.To]; dep != nil {
				pt.deps = append(pt.deps, dep)
			}
		}
		r.byPkg[pkg.ID] = pt
		r.tasks = append(r.tasks, pt)
		pd, _ := graph.Data[*graph.PackageData](pkg)
		if mt := modTasks[graph.ModuleID(pd.Module)]; mt != nil {
			mt.deps = append(mt.deps, pt)
		}
	}
	for _, m := range g.NodesOfKind(graph.KindModule) {
		r.tasks = append(r.tasks, modTasks[m.ID])
	}

	// キーは下位のキーから決まるので、順に計算できる
	for _, t := range r.tasks {
		switch t.kind {
		case packageTask:
			parts := []string{"package", t.pkg.ID, graph.ContentHash(t.pkg), declListText(g, t.pkg)}
			for _, d := range t.deps {
				parts = append(parts, d.id, d.input)
			}
			t.input = cache.Key(parts...)
			t.tokens = 400*len(t.deps) + len(declListText(g, t.pkg))/4
		case moduleTask:
			// 入力の上限の値で縮め方が変わるので、キーに入れる
			parts := []string{"module", t.mod.ID, graph.ContentHash(t.mod), "budget=" + strconv.Itoa(moduleBudget)}
			for _, d := range t.deps {
				parts = append(parts, d.id, d.input)
			}
			// 見積もりは、パッケージ要約を一つあたり 600 トークンとし、参照と呼び出しの一覧の長さを足して、上限で抑える
			listBytes := 0
			for _, ref := range moduleRefs(g, t.mod) {
				n, _ := g.Node(ref.decl)
				parts = append(parts, ref.from, ref.decl, graph.ContentHash(n))
				listBytes += len(ref.from) + len(ref.fromPkg) + len(ref.decl) + 24
			}
			for _, c := range moduleCalls(g, t.mod) {
				parts = append(parts, "call", c.from, c.to)
				listBytes += len(c.from) + len(c.to) + 12
			}
			t.input = cache.Key(parts...)
			t.tokens = min(600*len(t.deps)+(listBytes+2)/3, moduleBudget)
		}
		var deps []string
		for _, d := range t.deps {
			deps = append(deps, d.baseKey)
		}
		t.baseKey = r.taskKey(t, deps)
	}
	return nil
}

// taskKey は、入力のハッシュと下位の要約のキーからキーを作る。
// 下位のキーを入れるので、モデルの変更や下位の欠けは上位のキーにも伝わる。
func (r *Runner) taskKey(t *task, depKeys []string) string {
	return r.keyOf(t, cache.Key(append([]string{t.input}, depKeys...)...))
}

// fileKey はファイル要約の組のキーから、一つのファイルの要約を保存するキーを作る。
func fileKey(groupKey, fileID string) string { return cache.Key(groupKey, fileID) }

func (r *Runner) cached(t *task, key string) bool {
	if t.kind == fileTask {
		for _, f := range t.files {
			if !r.opts.Store.Has(fileKey(key, f.ID)) {
				return false
			}
		}
		return true
	}
	return r.opts.Store.Has(key)
}

// Plan はキャッシュにない呼び出しを数える。前回の記録と比べ、設定やモデルの変更で使えなくなった呼び出しも数える。
func (r *Runner) Plan() Plan {
	prev := r.opts.Store.ReadManifest()
	var p Plan
	for _, t := range r.tasks {
		p.Total++
		if r.cached(t, t.baseKey) {
			continue
		}
		p.Misses++
		p.Tokens += t.tokens
		if prev != nil && prev.Tasks[t.id] == t.input {
			p.Invalidated++
		}
	}
	return p
}

// Run は要約を実行する。
func (r *Runner) Run(ctx context.Context) *Result {
	r.res = &Result{Files: map[string][]llm.Block{}, Packages: map[string][]llm.Block{}, Modules: map[string][]llm.Block{}, ModuleKeys: map[string]string{}, Missing: map[string]bool{}}
	for _, t := range r.tasks {
		t.done = make(chan struct{})
	}
	plan := r.Plan()
	r.left, r.leftTokens = plan.Misses, plan.Tokens
	sem := make(chan struct{}, r.opts.Concurrency)
	var wg sync.WaitGroup
	for _, t := range r.tasks {
		wg.Add(1)
		go func(t *task) {
			defer wg.Done()
			defer close(t.done)
			for _, d := range t.deps {
				<-d.done
			}
			sem <- struct{}{}
			defer func() { <-sem }()
			r.runTask(ctx, t)
		}(t)
	}
	wg.Wait()

	manifest := &cache.Manifest{Common: cache.Key(append([]string{r.opts.Models.Summary, r.opts.Models.Page}, r.opts.Common...)...), Tasks: map[string]string{}}
	if prev := r.opts.Store.ReadManifest(); prev != nil {
		for id, in := range prev.Tasks {
			manifest.Tasks[id] = in
		}
	}
	for _, t := range r.tasks {
		if t.skipped {
			r.res.Remaining++
			continue
		}
		if !t.missing {
			manifest.Tasks[t.id] = t.input
		}
	}
	r.res.Stopped = r.opts.Monitor.Stopped()
	if err := r.opts.Store.WriteManifest(manifest); err != nil {
		r.opts.Log(fmt.Sprintf("cannot write the cache manifest: %v", err))
	}
	sort.Strings(r.res.Failed)
	return r.res
}

func (r *Runner) runTask(ctx context.Context, t *task) {
	var depKeys []string
	for _, d := range t.deps {
		if d.skipped {
			t.skipped = true
			return
		}
		if d.missing {
			depKeys = append(depKeys, cache.Missing+":"+d.id)
			continue
		}
		depKeys = append(depKeys, d.key)
	}
	t.key = r.taskKey(t, depKeys)

	if r.cached(t, t.key) {
		if err := r.load(t); err == nil {
			return
		}
	}
	if r.opts.Monitor.Stopped() || ctx.Err() != nil {
		t.skipped = true
		return
	}
	req, err := r.request(t)
	if err != nil {
		r.fail(t, err)
		return
	}
	resp, err := r.opts.Client.Complete(ctx, req)
	r.mu.Lock()
	r.res.Calls += 1 + resp.Retries
	r.res.Cost += resp.Cost
	r.mu.Unlock()
	if r.opts.Monitor != nil {
		r.opts.Monitor.Record(len(req.Prompt) / 4)
		r.logEstimate(t)
	}
	if errors.Is(err, llm.ErrCreditsRequired) {
		if r.opts.Monitor != nil {
			r.opts.Monitor.StopForCredits()
		}
		t.skipped = true
		return
	}
	if err != nil && r.opts.Monitor.Stopped() {
		t.skipped = true // 次の回に呼び直すので、失敗ではなく残りに数える
		return
	}
	if err != nil {
		r.fail(t, err)
		return
	}
	if err := r.store(t, resp); err != nil {
		r.fail(t, err)
		return
	}
	r.load(t)
}

// logEstimate は、使用率の伸びから閾値までに残っている呼び出しの数を見積もり、残りの呼び出しの数と並べてログに出す。
func (r *Runner) logEstimate(t *task) {
	r.mu.Lock()
	if r.left > 0 {
		r.left--
		r.leftTokens = max(0, r.leftTokens-t.tokens)
	}
	left, tokens := r.left, r.leftTokens
	r.mu.Unlock()
	if left == 0 {
		return
	}
	if n, ok := r.opts.Monitor.Estimate(float64(tokens) / float64(left)); ok {
		r.opts.Log(fmt.Sprintf("%d LLM calls left; about %d more fit before the usage limit", left, n))
	}
}

func (r *Runner) fail(t *task, err error) {
	t.missing = true
	r.mu.Lock()
	defer r.mu.Unlock()
	r.res.Failed = append(r.res.Failed, t.id+": "+err.Error())
	for _, id := range t.outputs() {
		r.res.Missing[id] = true
	}
}

func (t *task) outputs() []string {
	switch t.kind {
	case fileTask:
		var ids []string
		for _, f := range t.files {
			ids = append(ids, f.ID)
		}
		return ids
	case packageTask:
		return []string{t.pkg.ID}
	default:
		return []string{t.mod.ID}
	}
}

// store は応答を、応答を受け取った時点でキャッシュに保存する。ファイル要約の組はファイルごとに分けて保存する。
func (r *Runner) store(t *task, resp llm.Response) error {
	if t.kind != fileTask {
		return r.opts.Store.Put(t.key, cache.Entry{Blocks: resp.Blocks, Cost: resp.Cost})
	}
	for _, f := range t.files {
		var blocks []llm.Block
		for _, b := range resp.Blocks {
			if b.Target == f.ID {
				blocks = append(blocks, b)
			}
		}
		if err := r.opts.Store.Put(fileKey(t.key, f.ID), cache.Entry{Blocks: blocks}); err != nil {
			return err
		}
	}
	return nil
}

func (r *Runner) load(t *task) error {
	get := func(key string) ([]llm.Block, error) {
		e, ok, err := r.opts.Store.Get(key)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("cache entry %s disappeared", key)
		}
		return e.Blocks, nil
	}
	results := map[string][]llm.Block{}
	if t.kind == fileTask {
		for _, f := range t.files {
			b, err := get(fileKey(t.key, f.ID))
			if err != nil {
				return err
			}
			results[f.ID] = b
		}
	} else {
		b, err := get(t.key)
		if err != nil {
			return err
		}
		results[t.outputs()[0]] = b
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, b := range results {
		switch t.kind {
		case fileTask:
			r.res.Files[id] = b
		case packageTask:
			r.res.Packages[id] = b
		default:
			r.res.Modules[id] = b
			r.res.ModuleKeys[id] = t.key
		}
	}
	return nil
}

// blocksOf は終わった下位の要約のブロックを返す。
func (r *Runner) blocksOf(id string, kind taskKind) []llm.Block {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch kind {
	case fileTask:
		return r.res.Files[id]
	case packageTask:
		return r.res.Packages[id]
	}
	return r.res.Modules[id]
}

func (r *Runner) request(t *task) (llm.Request, error) {
	req := llm.Request{Stage: t.stage, Model: r.model(t.stage), Budget: r.opts.Budget}
	var err error
	switch t.kind {
	case fileTask:
		req.Prompt, err = r.filePrompt(t)
		req.Sections = FileSections
		for _, f := range t.files {
			req.Targets = append(req.Targets, f.ID)
		}
		req.Allowed = r.fileAllowed(t)
	case packageTask:
		req.Prompt, req.Allowed = r.packagePrompt(t)
		req.Sections = PackageSections
	default:
		req.Prompt, req.Allowed = r.modulePrompt(t)
		req.Sections = ModuleSections
	}
	return req, err
}

// packageDecls はパッケージの宣言（テストを除くビルドに含まれたファイルのもの）を ID の順に返す。
func packageDecls(g *graph.Graph, pkg graph.Node) []graph.Node {
	var out []graph.Node
	for _, e := range g.Outgoing(pkg.ID, graph.EdgeContains) {
		f, ok := g.Node(e.To)
		fd, _ := graph.Data[*graph.FileData](f)
		if !ok || fd == nil || fd.Excluded != "" || fd.Test {
			continue
		}
		for _, de := range g.Outgoing(f.ID, graph.EdgeContains) {
			if n, ok := g.Node(de.To); ok {
				out = append(out, n)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func declListText(g *graph.Graph, pkg graph.Node) string {
	var sb strings.Builder
	for _, n := range packageDecls(g, pkg) {
		dd, _ := graph.Data[*graph.DeclData](n)
		sig := ""
		if dd != nil {
			sig = dd.Signature
		}
		fmt.Fprintf(&sb, "- id=%s file=%s signature=%s\n", n.ID, n.Location.File, sig)
	}
	return sb.String()
}

func (r *Runner) fileAllowed(t *task) []string {
	g := r.opts.Graph
	ids := []string{t.pkg.ID}
	for _, f := range t.files {
		ids = append(ids, f.ID)
	}
	for _, n := range packageDecls(g, t.pkg) {
		ids = append(ids, n.ID)
	}
	return ids
}

// readSource はソースファイルを読む。実体がリポジトリの外にあるファイル（外を指すリンク）は、中身を空として扱う。
func readSource(root, rel string) (string, error) {
	data, err := repofs.ReadFile(root, rel)
	if errors.Is(err, repofs.ErrOutside) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n"), nil
}

// summaryText は下位の要約を、ブロックごとに根拠の ID を添えた文字列にする。
func summaryText(blocks []llm.Block) string {
	var sb strings.Builder
	for _, b := range blocks {
		fmt.Fprintf(&sb, "- [%s] %s (evidence: %s)\n", b.Section, b.Text, strings.Join(b.Evidence, ", "))
	}
	return sb.String()
}

func evidenceOf(blocks []llm.Block) []string {
	var out []string
	for _, b := range blocks {
		out = append(out, b.Evidence...)
	}
	return out
}
