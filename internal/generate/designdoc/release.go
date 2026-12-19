package designdoc

import (
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/mod/semver"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
)

// ReleasePath は設計書「構成管理とリリース」のページのパス。
const ReleasePath = "design/release.md"

// maxListed はタグや CHANGELOG の見出しをページに並べる件数の上限。残りは件数だけを書く。
const maxListed = 5

// releaseActions はリリースを自動化するアクション。
var releaseActions = map[string]bool{
	"goreleaser/goreleaser-action":                true,
	"googleapis/release-please-action":            true,
	"google-github-actions/release-please-action": true,
	"softprops/action-gh-release":                 true,
	"ncipollo/release-action":                     true,
	"cycjimmy/semantic-release-action":            true,
	"changesets/action":                           true,
}

// 文書の記載を探す言葉。見出しか本文に含む節を出典として挙げる。
var (
	branchStrategyNames = []string{"GitHub Flow", "Git Flow", "git-flow", "GitLab Flow", "trunk-based", "Trunk Based", "トランクベース"}
	releaseWords        = []string{"リリース", "release", "releasing"}
	compatibilityWords  = []string{"互換性", "compatibility", "semver", "semantic versioning", "セマンティックバージョニング", "後方互換", "breaking change"}
	majorPath           = regexp.MustCompile(`/v([2-9]|[1-9][0-9]+)$`)
)

// Release は CI のトリガー、git のタグ、リリース自動化の設定、CHANGELOG、文書の記載から構成管理とリリースのページを組み立てる。
// どれもなければ nil を返す。ブランチ戦略の名前や手作業の手順は、文書に書かれている場合だけ、その節を出典にして載せる。
func Release(g *graph.Graph, l Links) *Page {
	workflows := g.NodesOfKind(graph.KindWorkflow)
	tags := g.NodesOfKind(graph.KindTag)
	releases := g.NodesOfKind(graph.KindReleaseTarget)
	var policyDocs, changelog []graph.Node
	for _, n := range g.NodesOfKind(graph.KindDocSection) {
		switch {
		case isChangelog(n.Location.File):
			changelog = append(changelog, n)
		case isPolicyDoc(n.Location.File):
			policyDocs = append(policyDocs, n)
		}
	}
	branchDocs := mentioning(policyDocs, branchStrategyNames, true)
	releaseDocs := headingMentions(policyDocs, releaseWords)
	compatDocs := mentioning(policyDocs, compatibilityWords, false)

	var triggered []graph.Node
	for _, w := range workflows {
		if wd, _ := graph.Data[*graph.WorkflowData](w); wd != nil && len(wd.Triggers) > 0 {
			triggered = append(triggered, w)
		}
	}
	if len(triggered)+len(tags)+len(releases)+len(changelog)+len(branchDocs)+len(releaseDocs)+len(compatDocs) == 0 {
		return nil
	}

	p := &Page{Path: ReleasePath}
	lang := l.Lang()
	p.heading(1, lang.T("構成管理とリリース"))
	var all []string
	for _, ns := range [][]graph.Node{triggered, releases} {
		for _, n := range ns {
			all = append(all, n.ID)
		}
	}
	if len(tags) > 0 {
		all = append(all, tags[0].ID)
	}
	modules := g.NodesOfKind(graph.KindModule)
	for _, m := range modules {
		all = append(all, m.ID)
	}
	p.para(lang.T("ブランチの運用、リリースの手順、バージョニングを、CI の定義、git のタグ、リリースの設定から読み取れる事実と、リポジトリ内の文書の記載に分けて示す。"+
		"ブランチ戦略の名前と手作業の手順は、文書に書かれている場合だけ載せる。"), all...)

	// ブランチの運用
	p.heading(2, lang.T("ブランチの運用"))
	p.header(lang.T("ワークフロー"), lang.T("イベント"), lang.Plural("ブランチ"), lang.T("デプロイするジョブ"))
	for _, w := range triggered {
		wd, _ := graph.Data[*graph.WorkflowData](w)
		deploys, ev := deployJobs(lang, g, w.ID)
		for _, t := range wd.Triggers {
			if len(t.Branches) == 0 && len(t.BranchesIgnore) == 0 {
				continue
			}
			var branches []string
			if len(t.Branches) > 0 {
				branches = append(branches, codes(lang, t.Branches))
			}
			if len(t.BranchesIgnore) > 0 {
				branches = append(branches, lang.F("除く %s", codes(lang, t.BranchesIgnore)))
			}
			p.row([]string{mdLink(w.Name, l.Source(p.Path, wd.Path, 0)), code(t.Event), strings.Join(branches, lang.T("；")), deploys}, append([]string{w.ID}, ev...)...)
		}
	}
	for _, c := range branchDocs {
		p.item(lang.F("%s の%sの節がブランチ戦略の名前（%s）に触れている", code(c.node.Location.File), sectionLink(p, l, c.node), lang.Join(c.words)), c.node.ID)
	}

	// リリースの手順
	p.heading(2, lang.T("リリースの手順"))
	p.header(lang.T("ワークフロー"), lang.T("きっかけ"), lang.T("リリースを行うステップ"))
	for _, w := range triggered {
		wd, _ := graph.Data[*graph.WorkflowData](w)
		var when []string
		for _, t := range wd.Triggers {
			switch {
			case len(t.Tags) > 0:
				when = append(when, lang.F("%s のタグ %s", code(t.Event), codes(lang, t.Tags)))
			case t.Event == "release" && len(t.Types) > 0:
				when = append(when, lang.F("%s の %s", code(t.Event), codes(lang, t.Types)))
			case t.Event == "release":
				when = append(when, code(t.Event))
			}
		}
		steps, ev := releaseSteps(lang, g, w.ID)
		if len(when) == 0 && len(steps) == 0 {
			continue
		}
		p.row([]string{mdLink(w.Name, l.Source(p.Path, wd.Path, 0)), lang.Join(when), lang.Join(steps)}, append([]string{w.ID}, ev...)...)
	}
	for _, r := range releases {
		d, _ := graph.Data[*graph.ReleaseTargetData](r)
		var dests []string
		for _, dst := range d.Destinations {
			dests = append(dests, destinationLabel(lang, dst))
		}
		config := mdLink(code(d.File), l.Source(p.Path, d.File, 0))
		details := mdLink(lang.T("ビルドとデプロイ"), l.Page(p.Path, BuildDeployPath))
		if len(dests) > 0 {
			p.item(lang.F("GoReleaser の設定 %s がリリースの成果物を作る。配布先：%s（詳細は%s）", config, lang.Join(dests), details), r.ID)
		} else {
			p.item(lang.F("GoReleaser の設定 %s がリリースの成果物を作る（詳細は%s）", config, details), r.ID)
		}
	}
	for _, c := range releaseDocs {
		p.item(lang.F("%s の%sの節にリリースについての記載がある", code(c.node.Location.File), sectionLink(p, l, c.node)), c.node.ID)
	}

	// バージョニング
	p.heading(2, lang.T("バージョニング"))
	var modIDs []string
	for _, m := range modules {
		modIDs = append(modIDs, m.ID)
	}
	if len(tags) == 0 {
		p.para(lang.T("クローンにタグが一つもないため、タグの形式を判定できなかった。"+
			"浅いクローン（`actions/checkout` の既定）ではタグが取得されないので、`fetch-depth: 0` で取得してから生成するとタグの形式が載る。"), modIDs...)
	} else {
		tagForms(lang, p, tags, modules)
	}
	for _, m := range modules {
		md, _ := graph.Data[*graph.ModuleData](m)
		if md == nil {
			continue
		}
		if mm := majorPath.FindStringSubmatch(md.Path); mm != nil {
			p.item(lang.F("モジュール %s のパスはメジャーバージョンの %s で終わる", code(md.Path), code("/v"+mm[1])), m.ID)
		} else {
			p.item(lang.F("モジュール %s のパスはメジャーバージョンの接尾辞（`/v2` など）を持たない", code(md.Path)), m.ID)
		}
	}
	changelogHeadings(p, l, changelog)
	for _, c := range compatDocs {
		p.item(lang.F("%s の%sの節が互換性の方針に関わる言葉（%s）に触れている", code(c.node.Location.File), sectionLink(p, l, c.node), lang.Join(c.words)), c.node.ID)
	}
	return p
}

// deployJobs は、ワークフローのうちデプロイ先（environment）を持つジョブを返す。
func deployJobs(lang i18n.Lang, g *graph.Graph, wf string) (string, []string) {
	var out, ev []string
	for _, j := range jobsOf(g, wf) {
		jd, _ := graph.Data[*graph.JobData](j)
		if jd.Environment != "" {
			out = append(out, lang.F("%s（%s）", code(jd.Key), code(jd.Environment)))
			ev = append(ev, j.ID)
		}
	}
	return lang.Join(out), ev
}

// releaseSteps は、ワークフローのうち、リリースを自動化するアクションを使うか、リリースの設定を呼ぶステップを返す。
func releaseSteps(lang i18n.Lang, g *graph.Graph, wf string) ([]string, []string) {
	var out, ev []string
	for _, j := range jobsOf(g, wf) {
		jd, _ := graph.Data[*graph.JobData](j)
		for _, s := range stepsOf(g, j.ID) {
			sd, _ := graph.Data[*graph.StepData](s)
			label := ""
			if releaseActions[sd.Uses] {
				label = code(sd.Uses)
			}
			for _, e := range g.Outgoing(s.ID, graph.EdgeInvokes) {
				if n, ok := g.Node(e.To); ok && n.Kind == graph.KindReleaseTarget {
					ev = append(ev, n.ID)
					if label == "" {
						label = "GoReleaser"
					}
				}
			}
			if label != "" {
				out = append(out, lang.F("ジョブ %s の %s", code(jd.Key), label))
				ev = append(ev, j.ID, s.ID)
			}
		}
	}
	return out, ev
}

// changelogHeadings は CHANGELOG の見出し（二段めまで）を新しいものから並べる。
func changelogHeadings(p *Page, l Links, sections []graph.Node) {
	lang := l.Lang()
	byFile := map[string][]graph.Node{}
	var files []string
	for _, n := range sections {
		d, _ := graph.Data[*graph.DocSectionData](n)
		if d == nil || d.Level > 2 || len(d.Headings) > 2 {
			continue
		}
		if _, ok := byFile[d.File]; !ok {
			files = append(files, d.File)
		}
		byFile[d.File] = append(byFile[d.File], n)
	}
	sort.Strings(files)
	for _, f := range files {
		ns := byFile[f]
		// 文書の中の順（上が新しいことが多いが、並びは書かれたままにする）
		sort.SliceStable(ns, func(i, j int) bool { return ns[i].Location.StartLine < ns[j].Location.StartLine })
		var listed []string
		var ev []string
		for _, n := range ns[:min(maxListed, len(ns))] {
			listed = append(listed, mdLink(n.Name, l.Source(p.Path, n.Location.File, n.Location.StartLine)))
			ev = append(ev, n.ID)
		}
		file := mdLink(code(f), l.Source(p.Path, f, 0))
		if more := len(ns) - len(listed); more > 0 {
			p.item(lang.F("%s の見出し：%s ほか %d 件", file, lang.Join(listed), more), ev...)
		} else {
			p.item(lang.F("%s の見出し：%s", file, lang.Join(listed)), ev...)
		}
	}
}

type docMention struct {
	node  graph.Node
	words []string
}

// mentioning は、見出しか本文に言葉を含む節を返す。caseSensitive でなければ大文字と小文字を区別しない。
func mentioning(sections []graph.Node, words []string, caseSensitive bool) []docMention {
	var out []docMention
	for _, n := range sections {
		d, _ := graph.Data[*graph.DocSectionData](n)
		if d == nil {
			continue
		}
		text := d.Heading() + "\n" + d.Body
		if !caseSensitive {
			text = strings.ToLower(text)
		}
		var found []string
		for _, w := range words {
			ww := w
			if !caseSensitive {
				ww = strings.ToLower(w)
			}
			if containsWord(text, ww) {
				found = append(found, w)
			}
		}
		if len(found) > 0 {
			out = append(out, docMention{node: n, words: found})
		}
	}
	return out
}

// headingMentions は、見出しに言葉を含む節を返す。
func headingMentions(sections []graph.Node, words []string) []docMention {
	var out []docMention
	for _, n := range sections {
		d, _ := graph.Data[*graph.DocSectionData](n)
		if d == nil {
			continue
		}
		h := strings.ToLower(d.Heading())
		for _, w := range words {
			if containsWord(h, strings.ToLower(w)) {
				out = append(out, docMention{node: n, words: []string{w}})
				break
			}
		}
	}
	return out
}

// containsWord は text が w を含むかを返す。英数字の語は、前後が英数字、ハイフン、下線でない位置に現れるときだけ当てる。
// 「build-and-release」の release や「pre-release」のように、別の語の一部として現れるものを当てないため。日本語の語はそのまま探す。
func containsWord(text, w string) bool {
	if !isASCIIWord(w) {
		return strings.Contains(text, w)
	}
	for i := 0; ; {
		j := strings.Index(text[i:], w)
		if j < 0 {
			return false
		}
		start, end := i+j, i+j+len(w)
		if (start == 0 || !wordByte(text[start-1])) && (end == len(text) || !wordByte(text[end])) {
			return true
		}
		i = start + 1
	}
}

func isASCIIWord(w string) bool {
	for i := 0; i < len(w); i++ {
		if w[i] >= 0x80 {
			return false
		}
	}
	return w != ""
}

func wordByte(b byte) bool {
	return b == '-' || b == '_' || ('0' <= b && b <= '9') || ('a' <= b && b <= 'z') || ('A' <= b && b <= 'Z')
}

// sectionLink は文書の節へのリンクを、見出しの文字列で作る。
func sectionLink(p *Page, l Links, n graph.Node) string {
	return mdLink(l.Lang().F("「%s」", n.Name), l.Source(p.Path, n.Location.File, n.Location.StartLine))
}

// isChangelog は CHANGELOG の文書かを返す。
func isChangelog(file string) bool {
	base := strings.ToUpper(path.Base(file))
	return strings.HasPrefix(base, "CHANGELOG") || strings.HasPrefix(base, "CHANGES") || strings.HasPrefix(base, "HISTORY")
}

// isPolicyDoc は、開発の方針が書かれる文書（README、CONTRIBUTING、RELEASING、.github/ と docs/ の下）かを返す。
func isPolicyDoc(file string) bool {
	if strings.HasPrefix(file, "docs/") || strings.HasPrefix(file, ".github/") {
		return true
	}
	if strings.Contains(file, "/") {
		return false
	}
	base := strings.ToUpper(file)
	for _, p := range []string{"README", "CONTRIBUTING", "RELEASING", "RELEASE", "MAINTAINING", "DEVELOPMENT"} {
		if strings.HasPrefix(base, p) {
			return true
		}
	}
	return false
}

// tagForm はタグの形。
type tagForm int

const (
	tagOther    tagForm = iota
	tagSemver           // v1.2.3
	tagBare             // 1.2.3
	tagPrefixed         // <接頭辞>/1.2.3 か <接頭辞>/v1.2.3
)

// fullVersion は、三つの番号がそろった版（v は任意。プレリリースとビルドの情報が続いてもよい）。
var fullVersion = regexp.MustCompile(`^v?\d+\.\d+\.\d+(?:[-+].*)?$`)

// classifyTag はタグの形と、接頭辞付きのタグの接頭辞を返す。
func classifyTag(name string) (tagForm, string) {
	i := strings.LastIndex(name, "/")
	version := name[i+1:]
	switch {
	case !fullVersion.MatchString(version) || !semver.IsValid(tagVersion(name)):
		return tagOther, ""
	case i > 0:
		return tagPrefixed, name[:i]
	case strings.HasPrefix(version, "v"):
		return tagSemver, ""
	}
	return tagBare, ""
}

// tagForms は、タグの形ごとの件数、接頭辞のないタグの新しい順の一覧、接頭辞ごとの表を書く。
func tagForms(lang i18n.Lang, p *Page, tags, modules []graph.Node) {
	count := map[tagForm]int{}
	byPrefix := map[string][]string{}
	var plain []string
	for _, t := range tags {
		form, prefix := classifyTag(t.Name)
		count[form]++
		if form == tagPrefixed {
			byPrefix[prefix] = append(byPrefix[prefix], t.Name)
		} else {
			plain = append(plain, t.Name)
		}
	}
	newest := func(names []string) {
		sort.SliceStable(names, func(i, j int) bool { return compareTags(names[i], names[j]) > 0 })
	}
	newest(plain)
	listed := plain[:min(maxListed, len(plain))]
	var ev []string
	for _, n := range listed {
		ev = append(ev, graph.TagID(n))
	}
	text := []string{lang.F("タグは %d 件あり、そのうち %d 件が `v1.2.3` の形（semver）である。", len(tags), count[tagSemver])}
	if count[tagBare] > 0 || count[tagPrefixed] > 0 {
		var rest []string
		for _, f := range []struct {
			form tagForm
			text string
		}{
			{tagBare, lang.F("`v` のない `1.2.3` の形が %d 件", count[tagBare])},
			{tagPrefixed, lang.F("接頭辞付きの形が %d 件", count[tagPrefixed])},
			{tagOther, lang.F("そのほかが %d 件", count[tagOther])},
		} {
			if count[f.form] > 0 {
				rest = append(rest, f.text)
			}
		}
		text = append(text, lang.F("ほかに、%sある。", lang.Join(rest)))
	}
	if len(listed) > 0 {
		names, more := codes(lang, listed), len(plain)-len(listed)
		switch {
		case len(byPrefix) > 0 && more > 0:
			text = append(text, lang.F("接頭辞のないタグは、新しい順に %s ほか %d 件。", names, more))
		case len(byPrefix) > 0:
			text = append(text, lang.F("接頭辞のないタグは、新しい順に %s。", names))
		case more > 0:
			text = append(text, lang.F("新しい順に %s ほか %d 件。", names, more))
		default:
			text = append(text, lang.F("新しい順に %s。", names))
		}
	}

	var prefixes []string
	for pre := range byPrefix {
		prefixes = append(prefixes, pre)
		newest(byPrefix[pre])
	}
	sort.Strings(prefixes)
	if len(ev) == 0 {
		for _, pre := range prefixes {
			ev = append(ev, graph.TagID(byPrefix[pre][0]))
		}
	}
	p.para(lang.Sentences(text...), ev...)
	if len(prefixes) == 0 {
		return
	}
	p.header(lang.T("接頭辞"), lang.T("件数"), lang.T("最新のタグ"), lang.T("モジュール"))
	for _, pre := range prefixes {
		names := byPrefix[pre]
		rev := []string{graph.TagID(names[0])}
		module := ""
		for _, m := range modules {
			md, _ := graph.Data[*graph.ModuleData](m)
			if md == nil || md.Dir != pre {
				continue
			}
			for _, n := range names {
				if strings.HasPrefix(n[len(pre)+1:], "v") {
					module = code(md.Path)
					rev = append(rev, m.ID)
					break
				}
			}
		}
		p.row([]string{code(pre), strconv.Itoa(len(names)), code(names[0]), module}, rev...)
	}
}

// tagVersion はタグを semver として読める形にする（v の付かないタグにも v を付けて試す）。
func tagVersion(name string) string {
	// モノレポの sub/v1.2.3 の形はモジュールのディレクトリの後ろを版とする
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	if !strings.HasPrefix(name, "v") {
		name = "v" + name
	}
	return name
}

// compareTags は semver として比べられるタグを版で、それ以外を名前で比べる。semver のタグを先にする。
func compareTags(a, b string) int {
	va, vb := tagVersion(a), tagVersion(b)
	okA, okB := semver.IsValid(va), semver.IsValid(vb)
	switch {
	case okA && okB:
		if c := semver.Compare(va, vb); c != 0 {
			return c
		}
	case okA:
		return 1
	case okB:
		return -1
	}
	return strings.Compare(b, a)
}
