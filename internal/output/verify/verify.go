// Package verify は生成済みの文書を、現在のリポジトリの構造グラフと根拠の一覧（.evidence.json）に照らして検査する。
// LLM は使わず、同じ入力からは毎回同じ報告を出す。
package verify

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/generate/reference"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/output/render"

	"github.com/yito0000/repowiki/internal/platform/workspace"
)

// Kind は報告の種類。利用者が取る行動が種類ごとに決まる。
type Kind string

const (
	// MissingEvidence は根拠のノードが実在しないこと。文書を直すか generate し直す。
	MissingEvidence Kind = "missing-evidence"
	// Stale は根拠のノードの内容が生成時から変わったこと。generate し直す。
	Stale Kind = "stale"
	// LineShift は根拠の内容は同じで、位置だけがずれたこと。generate すればリンクだけが直る。終了コードには効かない。
	LineShift Kind = "line-shift"
	// UnknownIdentifier は本文中の識別子が、根拠のノードの近くに見つからないこと。
	UnknownIdentifier Kind = "unknown-identifier"
	// Rewritten は一覧にあってページにない記述（手で書き換えたか消した）。
	Rewritten Kind = "rewritten"
	// Unlisted はページにあって一覧にない記述（手で書き足した）。
	Unlisted Kind = "unlisted"
	// NotOnAnyPage は、入口、設定のキー、公開 API の宣言のうち、どのページの根拠にもなっていないもの。generate し直す。
	NotOnAnyPage Kind = "not-on-any-page"
)

var kindLabel = map[Kind]string{
	MissingEvidence:   "evidence does not exist",
	Stale:             "may be outdated",
	LineShift:         "link line moved",
	UnknownIdentifier: "identifier in the text not found",
	Rewritten:         "rewritten or removed",
	Unlisted:          "not in .evidence.json",
	NotOnAnyPage:      "not on any page",
}

// Report は一件の報告。
type Report struct {
	Page    string   `json:"page"`
	Kind    Kind     `json:"kind"`
	Excerpt string   `json:"excerpt"`
	IDs     []string `json:"ids,omitempty"`
	Detail  string   `json:"detail,omitempty"`
}

// Result は検査の結果。
type Result struct {
	// GoVersionNote は生成時と手元で Go の版が違うときの説明。同じなら空。
	GoVersionNote string   `json:"goVersionNote,omitempty"`
	Reports       []Report `json:"reports"`
}

// Failed は終了コードを 1 にする報告があるかを返す。行のずれだけなら false。
func (r *Result) Failed() bool {
	for _, rep := range r.Reports {
		if rep.Kind != LineShift {
			return true
		}
	}
	return false
}

// ErrNoTags は、タグを根拠にする記述があるのにクローンにタグがないことを示す。
var ErrNoTags = errors.New("the output has statements based on git tags, but this clone has no tags; fetch them first (actions/checkout with fetch-depth: 0, or git fetch --tags)")

// Input は検査の入力。
type Input struct {
	Evidence *render.Evidence
	// Pages はページのパスと内容。ファイルがないページは入れない。
	Pages map[string]string
	Graph *graph.Graph
	// GoVersion は手元の Go の版。
	GoVersion string
	// HasTags はクローンにタグがあるか。
	HasTags bool
	// Excluded は features.yaml の excluded を展開したノード ID。どのページにも載っていなくても報告しない。
	Excluded []string
}

const tagPrefix = "git:tag/"

// Check は検査する。
func Check(in Input) (*Result, error) {
	res := &Result{}
	if !in.HasTags {
		for _, b := range in.Evidence.Blocks {
			for _, r := range b.Evidence {
				if strings.HasPrefix(r.ID, tagPrefix) {
					return nil, ErrNoTags
				}
			}
		}
	}
	if in.Evidence.GoVersion != "" && in.GoVersion != "" && in.Evidence.GoVersion != in.GoVersion {
		res.GoVersionNote = fmt.Sprintf("the output was generated with %s but this environment has %s; statements based on the standard library may be reported as outdated", in.Evidence.GoVersion, in.GoVersion)
	}
	nb := newNeighbors(in.Graph)

	byPage := map[string][]render.EvidenceBlock{}
	for _, b := range in.Evidence.Blocks {
		byPage[b.Page] = append(byPage[b.Page], b)
	}
	pages := make([]string, 0, len(byPage))
	for p := range byPage {
		pages = append(pages, p)
	}
	sort.Strings(pages)
	for _, p := range pages {
		recorded := byPage[p]
		var parsed []block.Block
		if md, ok := in.Pages[p]; ok {
			parsed = block.Parse(md)
		}
		// 本文のハッシュを個数で突き合わせる。位置ではなく個数で見るので、段落を足しても後ろはずれない
		left := map[string][]render.EvidenceBlock{}
		for _, b := range recorded {
			left[b.Hash] = append(left[b.Hash], b)
		}
		for _, pb := range parsed {
			h := pb.Hash()
			if q := left[h]; len(q) > 0 {
				eb := q[0]
				left[h] = q[1:]
				res.Reports = append(res.Reports, checkEvidence(in.Graph, nb, p, pb, eb)...)
				continue
			}
			res.Reports = append(res.Reports, Report{Page: p, Kind: Unlisted, Excerpt: excerpt(pb)})
		}
		var gone []render.EvidenceBlock
		for _, q := range left {
			gone = append(gone, q...)
		}
		sort.Slice(gone, func(i, j int) bool { return gone[i].Hash < gone[j].Hash })
		for _, eb := range gone {
			var ids []string
			for _, r := range eb.Evidence {
				ids = append(ids, r.ID)
			}
			res.Reports = append(res.Reports, Report{Page: p, Kind: Rewritten, Excerpt: eb.Hash, IDs: ids})
		}
	}
	res.Reports = append(res.Reports, notOnAnyPage(in)...)
	sort.SliceStable(res.Reports, func(i, j int) bool {
		a, b := res.Reports[i], res.Reports[j]
		if a.Page != b.Page {
			return a.Page < b.Page
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.Excerpt < b.Excerpt
	})
	return res, nil
}

// notOnAnyPage は、入口、設定のキー、公開 API の宣言のうち、どのブロックの根拠にもなっていないものを報告する。
// 機能別リファレンスのページ（reference/ の下）がない出力では、入口を載せるページがないので検査しない。
func notOnAnyPage(in Input) []Report {
	listed := map[string]bool{}
	hasReference := false
	for _, b := range in.Evidence.Blocks {
		if strings.HasPrefix(b.Page, reference.Dir+"/") {
			hasReference = true
		}
		for _, r := range b.Evidence {
			listed[r.ID] = true
		}
	}
	if !hasReference {
		return nil
	}
	excluded := map[string]bool{}
	for _, id := range in.Excluded {
		excluded[id] = true
	}
	var out []Report
	for _, id := range reference.Targets(in.Graph) {
		if !listed[id] && !excluded[id] {
			out = append(out, Report{Kind: NotOnAnyPage, Excerpt: id, IDs: []string{id}})
		}
	}
	return out
}

func checkEvidence(g *graph.Graph, nb *neighbors, page string, pb block.Block, eb render.EvidenceBlock) []Report {
	var out []Report
	var missing, stale, moved []string
	for _, r := range eb.Evidence {
		n, ok := g.Node(r.ID)
		switch {
		case !ok:
			missing = append(missing, r.ID)
		case graph.ContentHash(n) != r.Version:
			stale = append(stale, r.ID)
		case n.Location.File != r.File || n.Location.StartLine != r.Line:
			moved = append(moved, r.ID)
		}
	}
	add := func(k Kind, ids []string) {
		if len(ids) > 0 {
			out = append(out, Report{Page: page, Kind: k, Excerpt: excerpt(pb), IDs: ids})
		}
	}
	add(MissingEvidence, missing)
	add(Stale, stale)
	add(LineShift, moved)

	// 本文中の識別子は LLM のブロックだけを検査する。事実のブロックは render が構造グラフから書いたものである
	if eb.Basis == string(block.Judgment) || eb.Basis == string(block.Doc) {
		var ids []string
		for _, r := range eb.Evidence {
			ids = append(ids, r.ID)
		}
		names := nb.names(ids)
		var unknown []string
		for _, ident := range Identifiers(pb.Text) {
			if !matches(ident, names) {
				unknown = append(unknown, ident)
			}
		}
		if len(unknown) > 0 {
			out = append(out, Report{Page: page, Kind: UnknownIdentifier, Excerpt: excerpt(pb), IDs: ids, Detail: strings.Join(unknown, ", ")})
		}
	}
	return out
}

func excerpt(b block.Block) string {
	s := strings.TrimSpace(b.Markdown())
	s = strings.ReplaceAll(s, "\n", " ")
	r := []rune(s)
	if len(r) > 60 {
		return string(r[:60]) + "…"
	}
	return s
}

// linkRe はリンクの行き先（"(...)"）を取り除くためのもの。行き先はパスで、識別子ではない。
var linkRe = regexp.MustCompile(`\]\([^)]*\)`)

// Identifiers は本文のバッククォートで囲んだ範囲から識別子を取り出す。空白を含む範囲（コマンドや式）は識別子とみなさない。
// Go のパッケージのパターン（"..." を含むもの）と、英字を含まないもの（数値など）は、名前、設定のキー、パスのいずれでもないので外す。
// `_` で始まるもの（外部テストパッケージの接尾辞 `_test` などの名前の断片や、空白識別子）も、それだけでは何も指さないので外す。
func Identifiers(text string) []string {
	text = linkRe.ReplaceAllString(text, "]")
	var out []string
	seen := map[string]bool{}
	for _, span := range codeSpans(text) {
		s := strings.TrimSpace(span)
		s = strings.TrimSuffix(s, "()")
		if s == "" || strings.ContainsAny(s, " 	") || strings.Contains(s, "...") || strings.HasPrefix(s, "_") || !hasLetter(s) || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

// codeSpans は Markdown のコードスパンの中身を返す。開きと同じ数のバッククォートの並びで閉じる。
func codeSpans(text string) []string {
	var out []string
	run := func(i int) int {
		j := i
		for j < len(text) && text[j] == '`' {
			j++
		}
		return j - i
	}
	for i := 0; i < len(text); {
		if text[i] != '`' {
			i++
			continue
		}
		n := run(i)
		start := i + n
		closed := false
		for j := start; j < len(text); {
			if text[j] != '`' {
				j++
				continue
			}
			m := run(j)
			if m == n {
				out = append(out, text[start:j])
				i = j + m
				closed = true
				break
			}
			j += m
		}
		if !closed {
			i = start
		}
	}
	return out
}

// matches は識別子が名前の集合に一致するかを返す。`.` と `#` と `/` で区切った最後の要素も照合する。
func matches(ident string, names map[string]bool) bool {
	if names[ident] {
		return true
	}
	last := ident
	if i := strings.LastIndexAny(ident, ".#/"); i >= 0 && i+1 < len(ident) {
		last = ident[i+1:]
	}
	return names[last]
}

// neighbors は、ノードから一辺で辿れるノードを引く。
// メソッドとそのレシーバの型は、グラフでは同じファイルを介して二辺離れているが、ここでは一辺として扱う。
type neighbors struct {
	g   *graph.Graph
	adj map[string][]string
	// commands はファイルごとの、そこで定義された CLI のコマンドのノード ID。
	// flag のパッケージで書いたコマンドは、処理の関数と辺でつながらないため、同じファイルの宣言から引けるようにする
	commands map[string][]string
}

func newNeighbors(g *graph.Graph) *neighbors {
	nb := &neighbors{g: g, adj: map[string][]string{}, commands: map[string][]string{}}
	for _, n := range g.NodesOfKind(graph.KindCommand) {
		if n.Location.File != "" {
			nb.commands[n.Location.File] = append(nb.commands[n.Location.File], n.ID)
		}
	}
	link := func(a, b string) {
		nb.adj[a] = append(nb.adj[a], b)
		nb.adj[b] = append(nb.adj[b], a)
	}
	for _, e := range g.Edges() {
		link(e.From, e.To)
	}
	for _, n := range g.Nodes() {
		if dd, ok := graph.Data[*graph.DeclData](n); ok && dd != nil && dd.Receiver != "" {
			link(n.ID, graph.DeclID(dd.Package, dd.Receiver))
		}
	}
	return nb
}

// names は根拠のノードと、そこから一辺で辿れるノードの名前の集合を返す。
// 根拠のノードと同じファイルで定義された CLI のコマンドの名前も含める。
func (nb *neighbors) names(ids []string) map[string]bool {
	out := map[string]bool{}
	add := func(id string) {
		n, ok := nb.g.Node(id)
		if !ok {
			return
		}
		for _, s := range nodeNames(n) {
			if s != "" {
				out[s] = true
			}
		}
	}
	for _, id := range ids {
		add(id)
		for _, other := range nb.adj[id] {
			add(other)
		}
		if n, ok := nb.g.Node(id); ok && n.Kind != graph.KindCommand && n.Location.File != "" {
			for _, c := range nb.commands[n.Location.File] {
				add(c)
			}
		}
	}
	return out
}

func nodeNames(n graph.Node) []string {
	names := []string{n.ID, n.Name, n.Location.File, path.Base(n.ID)}
	if i := strings.LastIndex(n.ID, "#"); i >= 0 {
		names = append(names, n.ID[i+1:])
		if j := strings.LastIndex(n.ID[i+1:], "."); j >= 0 {
			names = append(names, n.ID[i+1+j+1:])
		}
	}
	if pd, ok := graph.Data[*graph.PackageData](n); ok && pd != nil {
		names = append(names, pd.Name, pd.Dir, pd.ImportPath)
	}
	// コマンドは、ルートからの名前の列（repowiki check）に加え、最後の語（check）も名前にする。本文はサブコマンドを単独の語で書く
	if cd, ok := graph.Data[*graph.CommandData](n); ok && cd != nil {
		names = append(names, cd.Path)
		if f := strings.Fields(cd.Path); len(f) > 0 {
			names = append(names, f[len(f)-1])
		}
	}
	if jd, ok := graph.Data[*graph.JobData](n); ok && jd != nil {
		names = append(names, jd.Key)
	}
	// 文書の節は、本文に書かれた識別子も近くの名前にする。文書の記載を引くブロックは、その本文の識別子をそのまま含むため
	if dd, ok := graph.Data[*graph.DocSectionData](n); ok && dd != nil {
		names = append(names, Identifiers(dd.Body)...)
		for _, cb := range dd.CodeBlocks {
			names = append(names, strings.Fields(cb.Text)...)
		}
	}
	return names
}

// WriteText は報告をテキストで書き出す。
func (r *Result) WriteText(w io.Writer) {
	if r.GoVersionNote != "" {
		fmt.Fprintf(w, "note: %s\n", r.GoVersionNote)
	}
	if n := r.count(NotOnAnyPage); n > 0 {
		fmt.Fprintf(w, "note: %d entry points, configuration keys, or public declarations are not on any page; run generate again, or add them to excluded in %s\n", n, workspace.Features)
	}
	for _, rep := range r.Reports {
		page := rep.Page
		if page == "" {
			page = "(no page)"
		}
		line := fmt.Sprintf("%s: %s: %s", page, kindLabel[rep.Kind], rep.Excerpt)
		if len(rep.IDs) > 0 {
			line += " [" + strings.Join(rep.IDs, ", ") + "]"
		}
		if rep.Detail != "" {
			line += " (" + rep.Detail + ")"
		}
		fmt.Fprintln(w, line)
	}
	if len(r.Reports) == 0 {
		fmt.Fprintln(w, "repowiki: no problems found")
	}
}

func (r *Result) count(k Kind) int {
	n := 0
	for _, rep := range r.Reports {
		if rep.Kind == k {
			n++
		}
	}
	return n
}

// WriteJSON は報告を JSON で書き出す。
func (r *Result) WriteJSON(w io.Writer) error {
	c := *r
	if c.Reports == nil {
		c.Reports = []Report{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(&c)
}
