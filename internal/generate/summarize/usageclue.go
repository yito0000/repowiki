package summarize

import (
	"regexp"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/designdoc"
	"github.com/yito0000/repowiki/internal/graph"
)

// usageClueLimit は、利用の流れの入力にする手掛かりの数の上限。
const usageClueLimit = 30

// usageClue は、二つ以上の入口が現れるテスト関数か文書の節。入口を使う順が書かれていることがある。
type usageClue struct {
	id, kind, text string
	// entries は現れた入口の ID。
	entries []string
	// places は現れた入口の探し方の数。メソッドだけが違う入口は同じ探し方になり、一つと数える。
	places int
}

// usageClues は手掛かりを、places の多いもの、現れる入口の多いものの順に usageClueLimit まで返す。
// 入口の数だけで比べると、一つのパスを一度呼ぶだけのテストが、メソッドの数の分だけ、順の書かれたテストより前に来る。
func usageClues(g *graph.Graph, entries []designdoc.UsageEntry) []usageClue {
	matchers := map[string]*entryMatcher{}
	for _, e := range entries {
		if m := newEntryMatcher(g, e.ID); m != nil {
			matchers[e.ID] = m
		}
	}
	var out []usageClue
	add := func(id, kind, text string) {
		c := usageClue{id: id, kind: kind, text: text}
		places := map[string]bool{}
		for _, e := range entries {
			if m := matchers[e.ID]; m != nil && m.match(text) {
				c.entries = append(c.entries, e.ID)
				places[m.re.String()] = true
			}
		}
		c.places = len(places)
		if len(c.entries) >= 2 {
			out = append(out, c)
		}
	}
	for _, n := range g.NodesOfKind(graph.KindTestFunc) {
		if d, ok := graph.Data[*graph.TestFuncData](n); ok {
			add(n.ID, "test", d.Source)
		}
	}
	for _, n := range g.NodesOfKind(graph.KindDocSection) {
		if d, ok := graph.Data[*graph.DocSectionData](n); ok {
			add(n.ID, "document section", d.Body) // Body はコードブロックも含む
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].places != out[j].places {
			return out[i].places > out[j].places
		}
		if len(out[i].entries) != len(out[j].entries) {
			return len(out[i].entries) > len(out[j].entries)
		}
		return out[i].id < out[j].id
	})
	return out[:min(len(out), usageClueLimit)]
}

// entryMatcher は、一つの入口がテストのソースか文書の本文に現れるかを調べる。
type entryMatcher struct {
	// needle は入口に必ず含まれる文字列。入口と文書の組の大半を、正規表現を使わずに外す。
	needle string
	re     *regexp.Regexp
	// longer は、一致の最後の文字から見て、さらに長い別の入口の名前であることを示すもの。Go の正規表現は先読みを持たないので、一致と分けて調べる。
	longer *regexp.Regexp
}

func (m *entryMatcher) match(text string) bool {
	if !strings.Contains(text, m.needle) {
		return false
	}
	for _, loc := range m.re.FindAllStringIndex(text, -1) {
		if !m.longer.MatchString(text[loc[1]-1:]) {
			return true
		}
	}
	return false
}

// newEntryMatcher は入口の種類に応じた探し方を返す。main 関数は、使うことを示す決まった書き方がないので nil を返す。
func newEntryMatcher(g *graph.Graph, id string) *entryMatcher {
	n, _ := g.Node(id)
	switch d := n.Data.(type) {
	case *graph.EndpointData:
		return pathMatcher(d.Path)
	case *graph.CommandData:
		return wordMatcher(strings.Fields(d.Path))
	case *graph.DeclData:
		if n.Kind == graph.KindMethod { // gRPC のサービスの実装
			return wordMatcher([]string{strings.TrimPrefix(n.Name, d.Receiver+".")})
		}
	}
	return nil
}

// パスの探し方の部品。引用符は Go の文字列の " と ` の両方を見る。
const (
	// pathStart はパスの直前。ほかのパスの途中から始まる一致を外し、ホスト、変数、書式の後ろは許す。
	pathStart = `(?:^|[^\w/.})-]|//[^/\s"'\x60]+|(?:^|[^/])(?:\$\{?\w+\}?|\{\{\s*[\w.]+\s*\}\}|%[sv])|localhost|:\d+)`
	// pathValue はパスの引数に入る値。実際の値のほか、{id}、:id、<id>、%d のような書き方も当たる。
	pathValue = `[\w.~%$:{}<>\[\]+*-]+`
	// concatMiddle と concatLast は、"/products/" + id + "/images" のように Go の式で組み立てた引数。
	concatMiddle = `["\x60]\s*\+\s*[^"\x60\n]+?\s*\+\s*["\x60]`
	concatLast   = `["\x60]\s*\+\s*[\w.]+(?:\([^"\x60\n]*\))?`
)

var (
	// /products に対する /products/1、/products-old、"/products" + "/new" と、/products/ に対する "/products/" + id。
	longerPath = regexp.MustCompile(`^(?:.(?:[\w/{%~-]|[.:]\w|["\x60]?\s*\+\s*["\x60]/)|/["\x60]\s*\+)`)
	longerWord = regexp.MustCompile(`^.[\w-]`)
)

// pathMatcher はエンドポイントのパスを探す。引数でない部分が一つもないパス（/ や /{id}）は、何にでも当たるので nil を返す。
func pathMatcher(path string) *entryMatcher {
	path = strings.TrimSuffix(path, "{$}")
	segs := strings.Split(strings.Trim(path, "/"), "/")
	m := &entryMatcher{longer: longerPath}
	var sb strings.Builder
	sb.WriteString(pathStart)
	for i, s := range segs {
		sb.WriteString("/")
		switch {
		case !strings.Contains(s, "{") && !strings.HasPrefix(s, ":") && !strings.HasPrefix(s, "*"):
			sb.WriteString(regexp.QuoteMeta(s))
			if len(s) > len(m.needle) {
				m.needle = s
			}
		case i == len(segs)-1:
			sb.WriteString("(?:" + pathValue + "|" + concatLast + ")")
		default:
			sb.WriteString("(?:" + pathValue + "|" + concatMiddle + ")")
		}
	}
	if m.needle == "" {
		return nil
	}
	if strings.HasSuffix(path, "/") {
		// ルータの入れ子では、/products への登録が /products/ になる。呼ぶ側は末尾の / を書かないことが多い
		sb.WriteString("/?")
	}
	m.re = regexp.MustCompile(sb.String())
	return m
}

// wordMatcher は、空白で区切って並んだ語を探す。
func wordMatcher(words []string) *entryMatcher {
	if len(words) == 0 {
		return nil
	}
	quoted := make([]string, len(words))
	for i, w := range words {
		quoted[i] = regexp.QuoteMeta(w)
	}
	return &entryMatcher{needle: words[len(words)-1], re: regexp.MustCompile(`(?:^|[^\w-])` + strings.Join(quoted, `\s+`)), longer: longerWord}
}
