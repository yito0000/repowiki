// Package render は構造グラフからページを組み立て、Markdown と根拠の一覧 .evidence.json を書き出す。
package render

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	sqlanalyze "github.com/yito0000/repowiki/internal/analyze/sql"
	"github.com/yito0000/repowiki/internal/generate/designdoc"
	"github.com/yito0000/repowiki/internal/generate/reference"
	"github.com/yito0000/repowiki/internal/generate/testdesign"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/graph/registry"
	"github.com/yito0000/repowiki/internal/output/render/block"
	"github.com/yito0000/repowiki/internal/platform/llm"
	"github.com/yito0000/repowiki/internal/platform/vcs"
)

// Site はページの生成に必要な入力。
type Site struct {
	Graph *graph.Graph
	// RepoRoot と OutDir は絶対パス。ソースへの相対リンクの計算に使う。
	RepoRoot, OutDir string
	Pkgsite          PkgsiteOptions
	VCS              vcs.Info
	GOOS, GOARCH     string
	// Repowiki と GoVersion は .evidence.json に記録する版。
	Repowiki, GoVersion string
	// Summaries は LLM の要約。nil なら事実だけのページを書く。
	Summaries *Summaries
	// FilePages は独立したページにするファイルの ID。
	FilePages []string
	// Components はコンポーネントの一覧。nil ならアーキテクチャ設計で束ねを使わない。
	Components *registry.Registry
	// ComponentDescriptions はコンポーネントの slug ごとの説明。
	ComponentDescriptions map[string][]llm.Block
	// BuildDeployDescriptions はジョブのノード ID ごとの、ジョブが作るものと出す先の説明。
	BuildDeployDescriptions map[string][]llm.Block
	// DBSources はスキーマの出どころ。SplitDatabases は前回テーブルごとのページに分けた出どころ。
	DBSources      []sqlanalyze.Source
	SplitDatabases []string
	// Frozen は --frozen の指定。記録にない出どころをテーブルごとのページに分けない。
	Frozen bool
	// InferForeignKeys は推定の外部キーを ER 図に点線で描くことを示す。
	InferForeignKeys bool
	// TableDescriptions はテーブルのノード ID ごとの用途の説明。
	TableDescriptions map[string][]llm.Block
	// InfraDescriptions は IaC のリソースのノード ID ごとの説明。nil なら説明の列を載せない。
	InfraDescriptions map[string][]llm.Block
	// MaxNodes は図のノードの数の上限。0 なら既定値。
	MaxNodes int
	// Features はパッケージの ID を展開した機能の一覧。nil なら（--no-llm）機能別リファレンスを作らない。
	Features *registry.Registry
	// FeatureDescriptions は機能の slug ごとの LLM のブロック。
	FeatureDescriptions map[string][]llm.Block
	// UnsortedFeatures は --frozen で機能の一覧に足さなかった対象のノード ID。
	UnsortedFeatures []string
	// ReferenceSplit は機能別リファレンスの分け方。
	ReferenceSplit reference.Split
	// Domain はドメインの型の一覧。nil なら（--no-llm）ドメインモデルのページを作らない。DomainDescriptions は型のノード ID ごとの説明。
	Domain             *registry.Registry
	DomainDescriptions map[string][]llm.Block
	// SequenceDepth はユースケースのシーケンス図の深さの上限。CHA は呼び出しグラフを CHA で作ったこと。
	SequenceDepth int
	CHA           bool
	// UseCaseDescriptions はユースケースの ID ごとの流れの説明。Rules は規則に選ばれた関数の ID ごとの説明。nil なら（--no-llm）説明を載せない。
	UseCaseDescriptions map[string][]llm.Block
	Rules               map[string][]llm.Block
	// TestJudgments はテスト関数のノード ID ごとのケースと分岐の判断。nil なら（--no-llm）載せない。
	TestJudgments map[string][]llm.Block
	// Coverage は --with-coverage で測ったパッケージの ID ごとのカバレッジ。nil なら載せない。
	Coverage map[string]testdesign.Coverage
	// APIDescriptions は、API 定義と結ばれていないエンドポイントのノード ID ごとの入出力の説明。nil なら入出力の列を空にする。
	APIDescriptions map[string][]llm.Block
	// Overview はプロダクト概要の目的と入口の説明。nil なら（--no-llm）載せない。
	Overview []llm.Block
}

// page は組み立て中のページ。
type page struct {
	path   string
	blocks []block.Block
}

func (p *page) heading(level int, text string) {
	p.blocks = append(p.blocks, block.Block{Kind: block.Heading, Level: level, Text: text})
}

func (p *page) header(cells ...string) {
	p.blocks = append(p.blocks, block.Block{Kind: block.Row, Header: true, Cells: cells})
}

func (p *page) fact(b block.Block, evidence ...string) {
	b.Basis = block.Fact
	b.Evidence = evidence
	p.blocks = append(p.blocks, b)
}

func (p *page) para(text string, evidence ...string) {
	p.fact(block.Block{Kind: block.Paragraph, Text: text}, evidence...)
}

func (p *page) row(cells []string, evidence ...string) {
	p.fact(block.Block{Kind: block.Row, Cells: cells}, evidence...)
}

func (p *page) item(text string, evidence ...string) {
	p.fact(block.Block{Kind: block.Item, Text: text}, evidence...)
}

// Build はすべてのページと .evidence.json を組み立て、出力先からのパスと内容の対応を返す。
// プロダクト概要（index.md）は、ほかのページを組み立てた後に、実際に作られたページの一覧から組み立てる。
func (s *Site) Build() (map[string][]byte, error) {
	l := linker{repoRoot: s.RepoRoot, outDir: s.OutDir}
	pages := s.finalPages(l)
	ov := s.overviewPage(l, pageInfos(pages))
	ov.blocks = s.finalize(ov.blocks)
	block.AssignSections(ov.blocks)
	pages = append(pages, ov)

	files := map[string][]byte{}
	ev := &Evidence{Version: 1, Repowiki: s.Repowiki, GoVersion: s.GoVersion}
	dg := &Diagrams{Version: 1}
	for _, p := range pages {
		files[p.path] = []byte(block.Write(p.blocks))
		for _, b := range p.blocks {
			if b.Kind == block.Code && b.Diagram != nil {
				dg.Diagrams = append(dg.Diagrams, DiagramRecord{Page: p.path, Hash: b.Hash(), Diagram: *b.Diagram})
			}
			eb := EvidenceBlock{Page: p.path, Hash: b.Hash(), Basis: string(b.Basis)}
			for _, id := range b.Evidence {
				n, _ := s.Graph.Node(id)
				eb.Evidence = append(eb.Evidence, Ref{ID: id, Version: graph.ContentHash(n), File: n.Location.File, Line: n.Location.StartLine})
			}
			ev.Blocks = append(ev.Blocks, eb)
		}
	}
	data, err := ev.Marshal()
	if err != nil {
		return nil, err
	}
	files[EvidenceFileName] = data
	if files[DiagramsFileName], err = dg.Marshal(); err != nil {
		return nil, err
	}
	return files, nil
}

// Pages は、プロダクト概要を除くページを組み立て、目次と LLM の入力に使う情報をパスの順に返す。
// プロダクト概要の説明を LLM に書かせる前に、作られるページを決めるために使う。
func (s *Site) Pages() []PageInfo {
	return pageInfos(s.finalPages(linker{repoRoot: s.RepoRoot, outDir: s.OutDir}))
}

// finalPages はプロダクト概要を除くページを組み立て、書き出す形（finalize と節の割り当てをしたもの）にする。
func (s *Site) finalPages(l linker) []*page {
	pages := s.buildPages(l)
	for _, p := range pages {
		p.blocks = s.finalize(p.blocks)
		block.AssignSections(p.blocks)
	}
	return pages
}

// buildPages はプロダクト概要を除くページを組み立てる。
func (s *Site) buildPages(l linker) []*page {
	var pages []*page
	for _, m := range s.Graph.NodesOfKind(graph.KindModule) {
		pages = append(pages, s.modulePage(l, m))
		for _, e := range s.Graph.Outgoing(m.ID, graph.EdgeContains) {
			n, ok := s.Graph.Node(e.To)
			if !ok || n.Kind != graph.KindPackage {
				continue
			}
			if pd, _ := graph.Data[*graph.PackageData](n); pd == nil || pd.XTest {
				continue
			}
			pages = append(pages, s.packagePage(l, m, n))
			for _, f := range s.packageFiles(n) {
				if s.isFilePage(f.ID) {
					pages = append(pages, s.filePage(l, m, n, f))
				}
			}
		}
	}

	if ap := designdoc.Architecture(designdoc.ArchitectureInput{
		Graph: s.Graph, Links: l, Components: s.Components, Descriptions: s.ComponentDescriptions, MaxNodes: s.MaxNodes,
		PackagePage: func(n graph.Node) string {
			pd, _ := graph.Data[*graph.PackageData](n)
			return PackagePagePath(pd.Module, pd.ImportPath)
		},
		LLMBlock: func(from string, b llm.Block) block.Block { return s.llmBlock(l, from, b) },
	}); ap != nil {
		pages = append(pages, &page{path: ap.Path, blocks: ap.Blocks})
	}
	if dp := designdoc.BuildDeploy(designdoc.BuildDeployInput{
		Graph: s.Graph, Links: l, Descriptions: s.BuildDeployDescriptions,
		LLMBlock: func(from string, b llm.Block) block.Block { return s.llmBlock(l, from, b) },
	}); dp != nil {
		pages = append(pages, &page{path: dp.Path, blocks: dp.Blocks})
	}

	dbPages, _ := designdoc.Database(designdoc.DatabaseInput{
		Graph: s.Graph, Links: l, Sources: s.DBSources, Split: s.SplitDatabases, Frozen: s.Frozen, MaxNodes: s.MaxNodes,
		InferForeignKeys: s.InferForeignKeys, Descriptions: s.TableDescriptions,
		LLMBlock: func(from string, b llm.Block) block.Block { return s.llmBlock(l, from, b) },
	})
	tablePages := map[string]string{}
	for _, dp := range dbPages {
		pages = append(pages, &page{path: dp.Path, blocks: dp.Blocks})
		for _, b := range dp.Blocks {
			for _, id := range b.Evidence {
				if n, ok := s.Graph.Node(id); ok && n.Kind == graph.KindTable {
					// テーブルごとのページがあればそちらを、なければ最初に載ったページを使う
					if td, _ := graph.Data[*graph.TableData](n); tablePages[id] == "" || (td != nil && strings.HasSuffix(dp.Path, "/"+td.QualifiedName()+".md")) {
						tablePages[id] = dp.Path
					}
				}
			}
		}
	}
	if dp := designdoc.Domain(designdoc.DomainInput{
		Graph: s.Graph, Links: l, Domain: s.Domain, Descriptions: s.DomainDescriptions, MaxNodes: s.MaxNodes,
		LLMBlock:  func(from string, b llm.Block) block.Block { return s.llmBlock(l, from, b) },
		TablePage: func(id string) string { return tablePages[id] },
		PackagePage: func(id string) string {
			n, ok := s.Graph.Node(id)
			pd, _ := graph.Data[*graph.PackageData](n)
			if !ok || pd == nil {
				return ""
			}
			return PackagePagePath(pd.Module, pd.ImportPath)
		},
	}); dp != nil {
		pages = append(pages, &page{path: dp.Path, blocks: dp.Blocks})
	}
	if ip := designdoc.Infrastructure(designdoc.InfrastructureInput{
		Graph: s.Graph, Links: l, MaxNodes: s.MaxNodes, Descriptions: s.InfraDescriptions,
		LLMBlock: func(from string, b llm.Block) block.Block { return s.llmBlock(l, from, b) },
	}); ip != nil {
		pages = append(pages, &page{path: ip.Path, blocks: ip.Blocks})
	}
	for _, rp := range reference.Pages(reference.Input{
		Graph: s.Graph, RepoRoot: s.RepoRoot, Links: l, Features: s.Features, Descriptions: s.FeatureDescriptions,
		Unsorted: s.UnsortedFeatures, Split: s.ReferenceSplit,
		LLMBlock: func(from string, b llm.Block) block.Block { return s.llmBlock(l, from, b) },
		PackagePage: func(n graph.Node) string {
			pd, _ := graph.Data[*graph.PackageData](n)
			return PackagePagePath(pd.Module, pd.ImportPath)
		},
	}) {
		pages = append(pages, &page{path: rp.Path, blocks: rp.Blocks})
	}
	if up := designdoc.UseCasesPage(designdoc.UseCasesInput{
		Graph: s.Graph, Links: l, Depth: s.SequenceDepth, CHA: s.CHA, Descriptions: s.UseCaseDescriptions,
		LLMBlock: func(from string, b llm.Block) block.Block { return s.llmBlock(l, from, b) },
	}); up != nil {
		pages = append(pages, &page{path: up.Path, blocks: up.Blocks})
	}
	if bp := designdoc.BusinessLogic(designdoc.BusinessLogicInput{
		Graph: s.Graph, Links: l, Depth: s.SequenceDepth, DomainTypes: designdoc.DomainTypes(s.Graph, s.Domain), Rules: s.Rules,
		LLMBlock: func(from string, b llm.Block) block.Block { return s.llmBlock(l, from, b) },
	}); bp != nil {
		pages = append(pages, &page{path: bp.Path, blocks: bp.Blocks})
	}
	if ap := designdoc.API(designdoc.APIInput{Graph: s.Graph, Links: l, Descriptions: s.APIDescriptions}); ap != nil {
		pages = append(pages, &page{path: ap.Path, blocks: ap.Blocks})
	}
	if tb := testdesign.Page(testdesign.PageInput{Graph: s.Graph, Links: l, Coverage: s.Coverage}); tb != nil {
		pages = append(pages, &page{path: testdesign.PagePath, blocks: tb})
	}
	if rp := designdoc.Release(s.Graph, l); rp != nil {
		pages = append(pages, &page{path: rp.Path, blocks: rp.Blocks})
	}
	return pages
}

func (s *Site) isFilePage(id string) bool {
	for _, f := range s.FilePages {
		if f == id {
			return true
		}
	}
	return false
}

// finalize は根拠を検査し、書き出すブロックだけを残す。
//   - 根拠の ID のうちグラフに実在しないものは落とし、実在する根拠を一つも持たないブロック（事実も LLM のものも）は書かない
//   - データの行が続かない表の見出しの行は書かない
//   - 中身のブロックが一つも残らなかった節は、見出しごと書かない
func (s *Site) finalize(in []block.Block) []block.Block {
	var kept []block.Block
	for _, b := range in {
		if len(b.Evidence) > 0 || b.Basis != "" {
			var ids []string
			seen := map[string]bool{}
			for _, id := range b.Evidence {
				if _, ok := s.Graph.Node(id); ok && !seen[id] {
					seen[id] = true
					ids = append(ids, id)
				}
			}
			sort.Strings(ids)
			if b.Basis != "" && len(ids) == 0 {
				continue
			}
			b.Evidence = ids
		}
		kept = append(kept, b)
	}

	var rows []block.Block
	for i, b := range kept {
		if b.Kind == block.Row && b.Header && (i+1 >= len(kept) || kept[i+1].Kind != block.Row || kept[i+1].Header) {
			continue
		}
		rows = append(rows, b)
	}

	// 次の同じ深さ以浅の見出しまでに中身のブロックがない節は、見出しごと落とす（ページの題の h1 は残す）
	var out []block.Block
	for i, b := range rows {
		if b.Kind == block.Heading && b.Level > 1 && !sectionHasContent(rows, i) {
			continue
		}
		out = append(out, b)
	}
	return out
}

func sectionHasContent(blocks []block.Block, i int) bool {
	level := blocks[i].Level
	for _, b := range blocks[i+1:] {
		if b.Kind == block.Heading {
			if b.Level <= level {
				return false
			}
			continue
		}
		return true
	}
	return false
}

// Write は Build の結果を出力先に書き出す。
// 前回の .evidence.json に記録されていて今回は作らなかったページは消す。内容が同じファイルは書き直さない。
func Write(outDir string, files map[string][]byte) error {
	prev, err := readEvidence(filepath.Join(outDir, EvidenceFileName))
	if err != nil {
		return err
	}
	if prev != nil {
		for _, p := range prev.Pages() {
			if _, ok := files[p]; ok {
				continue
			}
			full := filepath.Join(outDir, filepath.FromSlash(p))
			if err := os.Remove(full); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			removeEmptyDirs(outDir, filepath.Dir(full))
		}
	}
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		full := filepath.Join(outDir, filepath.FromSlash(p))
		if old, err := os.ReadFile(full); err == nil && bytes.Equal(old, files[p]) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, files[p], 0o644); err != nil {
			return err
		}
	}
	return nil
}

func readEvidence(path string) (*Evidence, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ev Evidence
	if err := json.Unmarshal(data, &ev); err != nil {
		return nil, nil // 読めない一覧は無視し、古いページを消さない
	}
	return &ev, nil
}

// removeEmptyDirs は dir から root の手前まで、空になったディレクトリを消す。
func removeEmptyDirs(root, dir string) {
	for {
		rel, err := filepath.Rel(root, dir)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return
		}
		if err := os.Remove(dir); err != nil { // 空でなければ失敗する
			return
		}
		dir = filepath.Dir(dir)
	}
}
