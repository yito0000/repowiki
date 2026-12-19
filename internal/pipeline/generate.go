package pipeline

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/analyze/golang/tests"
	"github.com/yito0000/repowiki/internal/generate/designdoc"
	"github.com/yito0000/repowiki/internal/generate/reference"
	"github.com/yito0000/repowiki/internal/generate/testdesign"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/output/render"
	"github.com/yito0000/repowiki/internal/platform/config"
	"github.com/yito0000/repowiki/internal/platform/i18n"
	"github.com/yito0000/repowiki/internal/platform/llm"
	"github.com/yito0000/repowiki/internal/platform/vcs"
	"github.com/yito0000/repowiki/internal/platform/workspace"
)

// GenerateRequest は generate の入力である。
type GenerateRequest struct {
	// Repo と Out は、利用者が指定したままのリポジトリと wiki の出力先のパス。
	Repo, Out string

	NoLLM, DryRun, Frozen, WithCoverage, UserSettings, AllowCredits bool

	// 以下は、指定されていれば設定ファイルの値より優先する。nil は指定なしで、設定ファイルの値、なければ既定値を使う。
	GOOS, GOARCH, Pkgsite, CallGraph *string
	Concurrency, UsageLimit          *int

	// Version は .evidence.json に書く repowiki の版。
	Version string
	// NewClient は LLM の Client を作る。nil なら Claude Code を子プロセスとして呼ぶ。
	NewClient func(userSettings bool, mon *llm.UsageMonitor) llm.Client

	// Log は進み具合を、Warn は警告を伝える。
	Log, Warn func(string)
}

// GenerateResult は generate の結果である。
type GenerateResult struct {
	// DryRun は、見積もりだけを出してページを書き出さなかったこと。
	DryRun bool
	// Pages は書き出したページの数。.evidence.json と .diagrams.json は数えない。
	Pages int
	// Partial は、失敗した LLM の呼び出しがあったが、ページは書き出したこと。失敗した部分は次の実行で呼び直す。
	Partial bool
}

// Validate はフラグの値を確かめる。
func (r GenerateRequest) Validate() error {
	if r.DryRun && r.NoLLM {
		return &UsageError{Err: errors.New("--dry-run and --no-llm cannot be used together; --dry-run estimates the LLM calls, and --no-llm makes none")}
	}
	for _, v := range []struct {
		flag     string
		val      *int
		validate func(int) error
	}{{"concurrency", r.Concurrency, config.ValidateConcurrency}, {"usage-limit", r.UsageLimit, config.ValidateUsageLimit}} {
		if v.val != nil {
			if err := v.validate(*v.val); err != nil {
				return &UsageError{Flag: v.flag, Err: err}
			}
		}
	}
	for _, v := range []struct {
		flag     string
		val      *string
		validate func(string) error
	}{{"callgraph", r.CallGraph, config.ValidateCallGraph}, {"goos", r.GOOS, config.ValidateGOOS}, {"goarch", r.GOARCH, config.ValidateGOARCH}, {"pkgsite", r.Pkgsite, config.ValidatePkgsite}} {
		if v.val != nil {
			if err := v.validate(*v.val); err != nil {
				return &UsageError{Flag: v.flag, Err: err}
			}
		}
	}
	return nil
}

// settings は、設定ファイルにフラグの指定を重ねた値である。
type settings struct {
	// cfg は設定ファイルの値に --goos、--goarch、--pkgsite を重ねたもの。llm はそれに既定値を入れたもの。
	cfg, llm    config.Config
	callGraph   golang.CallGraphMode
	concurrency int
	usageLimit  int
}

// lang は、ページと .repowiki/ の一覧に書く固定の文言の言語を返す。設定になければ、LLM の本文と同じ既定の言語にする。
func (s settings) lang() i18n.Lang { return i18n.Of(s.llm.Language) }

// loadSettings は .repowiki/config.yaml を読み、フラグの指定を重ねる。
func loadSettings(req GenerateRequest, repo string) (settings, error) {
	cfg, warns, err := config.Load(repo)
	if err != nil {
		return settings{}, &UsageError{Err: err}
	}
	for _, w := range warns {
		req.Warn(w)
	}
	// コマンドラインの指定を設定ファイルより優先する
	for _, o := range []struct {
		flag *string
		dst  *string
	}{{req.GOOS, &cfg.GOOS}, {req.GOARCH, &cfg.GOARCH}, {req.Pkgsite, &cfg.Pkgsite}} {
		if o.flag != nil {
			*o.dst = *o.flag
		}
	}
	s := settings{cfg: cfg, llm: cfg.WithDefaults()}
	s.callGraph = golang.CallGraphMode(pick(req.CallGraph, cfg.CallGraph, DefaultCallGraph))
	s.concurrency = pick(req.Concurrency, cfg.Concurrency, DefaultConcurrency)
	s.usageLimit = pick(req.UsageLimit, cfg.UsageLimit, DefaultUsageLimit)
	return s, nil
}

// pick は、フラグの指定、設定ファイルの値、既定値の順に、最初にあるものを返す。設定ファイルのゼロ値は書かれていないことを表す。
func pick[T comparable](flag *T, file, def T) T {
	var zero T
	switch {
	case flag != nil:
		return *flag
	case file != zero:
		return file
	}
	return def
}

// units は、LLM が束ねた単位の一覧（.repowiki/ の components.yaml、features.yaml、domain.yaml）である。
type units struct {
	comps, feats, domain *registry.Registry
}

// loadUnits は単位の一覧を読む。予約した slug などの誤りがあれば、解析の前に止める。
func loadUnits(repo string) (units, error) {
	var u units
	var err error
	if u.comps, err = registry.Load(repo, workspace.Components, "components", graph.KindPackage); err != nil {
		return u, &UsageError{Err: err}
	}
	if u.feats, err = reference.Load(repo); err != nil {
		return u, &UsageError{Err: err}
	}
	if u.domain, err = registry.Load(repo, workspace.Domain, designdoc.DomainKey, graph.KindType, graph.KindInterface); err != nil {
		return u, &UsageError{Err: err}
	}
	return u, nil
}

// Generate は、リポジトリを解析して wiki を書き出す。工程 1 から 10 までを順に呼ぶ。
func Generate(ctx context.Context, req GenerateRequest) (GenerateResult, error) {
	if err := req.Validate(); err != nil {
		return GenerateResult{}, err
	}
	repo, out, err := absPaths(req.Repo, req.Out)
	if err != nil {
		return GenerateResult{}, err
	}
	if st, err := os.Stat(repo); err != nil || !st.IsDir() {
		return GenerateResult{}, &UsageError{Err: fmt.Errorf("%s is not a directory", req.Repo)}
	}
	s, err := loadSettings(req, repo)
	if err != nil {
		return GenerateResult{}, err
	}
	var u units
	if !req.NoLLM {
		if u, err = loadUnits(repo); err != nil {
			return GenerateResult{}, err
		}
	}

	// 工程 1：解析
	an, err := analyze(ctx, repo, out, s.cfg, s.callGraph, req.Warn)
	if err != nil {
		return GenerateResult{}, err
	}
	for _, w := range releaseTargetWarnings(an.Graph, an.GOOS, an.GOARCH) {
		req.Warn(w)
	}
	if s.callGraph == golang.CallGraphCHA {
		req.Log("call graph built with CHA (--callgraph=cha)")
	}
	if req.DryRun {
		// 見積もりだけを出して戻る。ページの組み立て、一覧と pages.yaml の保存、カバレッジの実行、.repowiki/ の作成はすべてこの後にある
		return GenerateResult{DryRun: true}, estimateLLM(req, s, repo, an, u)
	}

	site, layout, err := assemble(ctx, req, s, repo, out, an)
	if err != nil {
		return GenerateResult{}, err
	}
	partial := false
	if !req.NoLLM {
		// 工程 2〜9：要約、束ね、機能別リファレンスと設計書の説明
		lo, err := summarizeRepo(ctx, req, s, repo, an, u)
		if err != nil {
			return GenerateResult{}, err
		}
		partial = lo.failed
		site.LLM = lo.out
		if err := splitReference(req, s, repo, an, site); err != nil {
			return GenerateResult{}, err
		}
		if !req.Frozen {
			if err := layout.save(repo, s.lang()); err != nil {
				return GenerateResult{}, err
			}
		}
		// 工程 10：プロダクト概要。ほかのすべての要約とページを決めた後に書かせる
		failed, err := describeOverview(ctx, req, s, lo, site)
		if err != nil {
			return GenerateResult{}, err
		}
		partial = partial || failed
	}

	files, err := site.Build()
	if err != nil {
		return GenerateResult{}, err
	}
	if err := render.Write(out, files); err != nil {
		return GenerateResult{}, err
	}
	// .evidence.json と .diagrams.json はページに数えない
	return GenerateResult{Pages: len(files) - 2, Partial: partial}, nil
}

// pageLayout は、ファイルとデータベースのページを分けるかの決定である。--frozen でなければ .repowiki/pages.yaml に記録する。
type pageLayout struct {
	filePages, splitDB []string
}

func (l pageLayout) save(repo string, lang i18n.Lang) error {
	if err := render.SaveFilePages(repo, l.filePages, lang); err != nil {
		return err
	}
	return render.SaveSplitDatabases(repo, l.splitDB, lang)
}

// assemble は、解析の事実だけでページを組み立てる準備をする。ファイルとデータベースのページの分け方を決め、--with-coverage ならカバレッジを測る。
func assemble(ctx context.Context, req GenerateRequest, s settings, repo, out string, an *analysis) (*render.Site, pageLayout, error) {
	recorded, err := render.LoadFilePages(repo)
	if err != nil {
		return nil, pageLayout{}, fmt.Errorf("%s: %w", workspace.Pages, err)
	}
	filePages := render.DecideFilePages(an.Graph, recorded, s.llm.FilePageLines, s.llm.FilePageDecls)
	if req.Frozen {
		// 記録にある分け方のまま書き、新たに条件を満たしたファイルは警告だけにする
		var kept []string
		for _, id := range filePages {
			if slices.Contains(recorded, id) {
				kept = append(kept, id)
			} else {
				req.Warn(fmt.Sprintf("--frozen: %s exceeds the threshold for its own page but is not in %s; it stays in the package page", id, workspace.Pages))
			}
		}
		filePages = kept
	}
	recordedDB, err := render.LoadSplitDatabases(repo)
	if err != nil {
		return nil, pageLayout{}, fmt.Errorf("%s: %w", workspace.Pages, err)
	}
	splitDB, heldDB := designdoc.DecideSplit(an.Graph, an.Schema.Sources, recordedDB, req.Frozen)
	for _, id := range heldDB {
		req.Warn(fmt.Sprintf("--frozen: the database %s has more than %d tables but is not in %s; its tables stay in one page", id, designdoc.SplitTables, workspace.Pages))
	}
	site := &render.Site{
		Facts: render.Facts{
			Graph:     an.Graph,
			RepoRoot:  repo,
			VCS:       vcs.Read(ctx, repo),
			GOOS:      an.GOOS,
			GOARCH:    an.GOARCH,
			GoVersion: an.GoVersion,
			CHA:       an.CallGraph == golang.CallGraphCHA,
			DBSources: an.Schema.Sources,
		},
		Options: render.Options{
			OutDir:           out,
			Language:         string(s.lang()),
			Repowiki:         req.Version,
			Pkgsite:          render.PkgsiteOptions{Mode: s.cfg.Pkgsite, PseudoVersion: s.cfg.PkgsitePseudoVersion},
			FilePages:        filePages,
			SplitDatabases:   splitDB,
			Frozen:           req.Frozen,
			InferForeignKeys: s.cfg.InferForeignKeys,
			MaxNodes:         s.llm.DiagramMaxNodes,
			// ユースケースのシーケンス図は --no-llm でも描く
			SequenceDepth: s.llm.SequenceMaxDepth,
		},
	}
	if req.WithCoverage {
		site.Coverage = coverage(ctx, repo, an, req.Warn)
	}
	return site, pageLayout{filePages: filePages, splitDB: splitDB}, nil
}

// splitReference は、機能別リファレンスをモジュールごとに分けるかを決める。--frozen でなければ .repowiki/pages.yaml に記録する。
func splitReference(req GenerateRequest, s settings, repo string, an *analysis, site *render.Site) error {
	recorded, err := render.LoadSplitReference(repo)
	if err != nil {
		return fmt.Errorf("%s: %w", workspace.Pages, err)
	}
	split := reference.DecideSplit(an.Graph, recorded)
	if split.ByModule && !recorded {
		if req.Frozen {
			req.Warn(fmt.Sprintf("--frozen: the modules are released with independent versions, but the reference is not split because %s has no split_reference", workspace.Pages))
			split = reference.Split{}
		} else {
			for _, m := range referenceMoves(an.Graph, site.LLM.Features, split) {
				req.Log("the reference is split by module; moved " + m)
			}
		}
	}
	site.ReferenceSplit = split
	if req.Frozen {
		return nil
	}
	return render.SaveSplitReference(repo, split.ByModule, s.lang())
}

// coverage は --with-coverage のとき、モジュールごとに解析対象のテストを go test -coverprofile で実行し、パッケージごとの文単位のカバレッジを返す。
// テストを実行する環境と解析のビルド構成が違うか、テストが失敗したら、警告してカバレッジを載せない。
func coverage(ctx context.Context, repo string, an *analysis, warn func(string)) map[string]testdesign.Coverage {
	if an.GOOS != runtime.GOOS || an.GOARCH != runtime.GOARCH {
		warn(fmt.Sprintf("--with-coverage: the tests cannot run for %s/%s on this %s/%s machine; set --goos and --goarch to the machine to measure the coverage", an.GOOS, an.GOARCH, runtime.GOOS, runtime.GOARCH))
		return nil
	}
	out := map[string]testdesign.Coverage{}
	for _, m := range an.Graph.NodesOfKind(graph.KindModule) {
		md, _ := graph.Data[*graph.ModuleData](m)
		if md == nil {
			continue
		}
		cov, err := tests.RunCoverage(ctx, filepath.Join(repo, filepath.FromSlash(md.Dir)), golang.TestEnv(repo, an.GOOS, an.GOARCH))
		if err != nil {
			warn("--with-coverage: the coverage is not shown: " + err.Error())
			return nil
		}
		for p, c := range cov {
			out[p] = testdesign.Coverage{Statements: c.Statements, Covered: c.Covered}
		}
	}
	return out
}

// referenceMoves は、機能別リファレンスをモジュールごとに分けたことで URL が変わった機能のページを「前 -> 後」の形で返す。
func referenceMoves(g *graph.Graph, feats *registry.Registry, split reference.Split) []string {
	if feats == nil || !split.ByModule {
		return nil
	}
	mods := reference.FeatureModules(g, feats, split)
	var out []string
	for _, u := range feats.Units {
		out = append(out, reference.FeaturePath("", u.Slug)+" -> "+reference.FeaturePath(mods[u.Slug], u.Slug))
	}
	return out
}

// releaseTargetWarnings は、リリース自動化の設定のビルドの対象に、解析に使ったビルド構成が含まれていないときの警告を返す。
// 対象が書かれていない設定は判定しない。
func releaseTargetWarnings(g *graph.Graph, goos, goarch string) []string {
	var out []string
	for _, n := range g.NodesOfKind(graph.KindReleaseTarget) {
		d, ok := graph.Data[*graph.ReleaseTargetData](n)
		if !ok {
			continue
		}
		if len(d.GOOS) > 0 && !slices.Contains(d.GOOS, goos) {
			out = append(out, fmt.Sprintf("%s builds for %s but the analysis uses GOOS=%s; files for those targets may be excluded. Set --goos or goos in %s to one of: %s",
				d.File, strings.Join(d.GOOS, ", "), goos, workspace.Config, strings.Join(d.GOOS, ", ")))
		}
		if len(d.GOARCH) > 0 && !slices.Contains(d.GOARCH, goarch) {
			out = append(out, fmt.Sprintf("%s builds for %s but the analysis uses GOARCH=%s. Set --goarch or goarch in %s to one of: %s",
				d.File, strings.Join(d.GOARCH, ", "), goarch, workspace.Config, strings.Join(d.GOARCH, ", ")))
		}
	}
	return out
}
