package i18n

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// japanese は、ひらがな、カタカナ、漢字と、日本語の文で使う全角の約物に一致する。
var japanese = regexp.MustCompile(`[\p{Hiragana}\p{Katakana}\p{Han}\x{3000}-\x{303F}\x{FF00}-\x{FFEF}]`)

// enFile は対訳の表のファイル。キーの日本語は文言の使用に数えない。
const enFile = "internal/platform/i18n/en.go"

// TestTranslations は、cmd と internal の T、Plural、F の呼び出しと、対訳の表の食い違いを報告する。
func TestTranslations(t *testing.T) {
	for _, f := range checkCalls(sources(t), en, enPlural) {
		t.Error(f)
	}
}

// notLabels は、ページや .repowiki/ に書く文言ではないので、T、Plural、F を通さない日本語のリテラル。
// 入力を読むときに探す言葉と、開発者にだけ見えるエラーを置く。書き出す文言はここに足さず、en.go に対訳を書く。
var notLabels = map[string]string{
	"internal/generate/designdoc/release.go: トランクベース":        "ブランチ戦略の名前を文書から探す言葉",
	"internal/generate/designdoc/release.go: リリース":           "リリースの手順を書いた見出しを文書から探す言葉",
	"internal/generate/designdoc/release.go: 互換性":            "互換性の方針を文書から探す言葉",
	"internal/generate/designdoc/release.go: セマンティックバージョニング": "互換性の方針を文書から探す言葉",
	"internal/generate/designdoc/release.go: 後方互換":           "互換性の方針を文書から探す言葉",
	`internal/generate/testdesign/page.go: (?i)テスト(方針|戦略|の方針|の書き方|について)|(^|[^a-z0-9-])(testing|tests|tdd|test (strategy|policy|plan|guidelines?)|coverage)([^a-z0-9-]|$)|^\s*test\s*$|カバレッジ`: "テストの方針を書いた見出しを文書から探す正規表現",
	"internal/generate/testdesign/page.go: 。": "文書の最初の文の終わりを探す文字",
	"internal/platform/llm/claudecode/claudecode.go: claudecode: go test の中で本物の claude を起動しようとした。":         "go test の中でだけ返すエラー",
	"internal/platform/llm/claudecode/claudecode.go: 偽の claude を Command に指定するか、ビルドタグ claudeprobe のテストにする": "go test の中でだけ返すエラー",
}

// TestNoBypass は、T、Plural、F を通していない日本語のリテラルを、notLabels にあるものを除いて報告する。
func TestNoBypass(t *testing.T) {
	for _, f := range checkBypass(sources(t), notLabels) {
		t.Error(f)
	}
}

// sources は cmd と internal の、テストと testdata を除く Go のファイルを、リポジトリのルートからのパスと中身の対応で返す。
func sources(t *testing.T) map[string]string {
	t.Helper()
	root := filepath.Join("..", "..", "..")
	out := map[string]string{}
	for _, top := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			if rel = filepath.ToSlash(rel); rel != enFile {
				out[rel] = string(data)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(out) == 0 {
		t.Fatal("no Go files found")
	}
	return out
}

// methods は、第 1 引数に日本語の文言を取る Lang のメソッド。
var methods = map[string]bool{"T": true, "Plural": true, "F": true}

// textCall は、T、Plural、F の一つの呼び出し。
type textCall struct {
	pos, method string
	// key は第 1 引数の文字列。リテラルでなければ literal が偽になる。
	key     string
	literal bool
}

// parsed は一つのファイルから取り出したもの。
type parsed struct {
	calls []textCall
	// values は、呼び出さずに値として使っている T、Plural、F の位置。
	values []string
	// bypassed は、T、Plural、F の第 1 引数でない、日本語を含む文字列のリテラル（位置と値）。
	bypassed [][2]string
}

// parse は Go のファイルを構文だけで読む。型は調べないので、ほかの型の T、Plural、F という名前のメソッドも拾う。
func parse(name, src string) parsed {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, 0)
	if err != nil {
		panic(err)
	}
	at := func(n ast.Node) string { return fmt.Sprintf("%s:%d", name, fset.Position(n.Pos()).Line) }
	var out parsed
	called := map[*ast.SelectorExpr]bool{}
	keys := map[*ast.BasicLit]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			sel, ok := n.Fun.(*ast.SelectorExpr)
			if !ok || !methods[sel.Sel.Name] || len(n.Args) == 0 {
				return true
			}
			called[sel] = true
			c := textCall{pos: at(n), method: sel.Sel.Name}
			c.key, c.literal = literal(n.Args[0], keys)
			out.calls = append(out.calls, c)
		case *ast.SelectorExpr:
			if methods[n.Sel.Name] && !called[n] {
				out.values = append(out.values, at(n))
			}
		case *ast.BasicLit:
			if (n.Kind != token.STRING && n.Kind != token.CHAR) || keys[n] {
				return true
			}
			if s, err := strconv.Unquote(n.Value); err == nil && japanese.MatchString(s) {
				out.bypassed = append(out.bypassed, [2]string{at(n), s})
			}
		}
		return true
	})
	return out
}

// literal は、文字列のリテラルか、それを + でつないだ式の値を返し、使ったリテラルを keys に加える。
func literal(e ast.Expr, keys map[*ast.BasicLit]bool) (string, bool) {
	switch e := e.(type) {
	case *ast.ParenExpr:
		return literal(e.X, keys)
	case *ast.BinaryExpr:
		x, ok1 := literal(e.X, keys)
		y, ok2 := literal(e.Y, keys)
		return x + y, ok1 && ok2 && e.Op == token.ADD
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return "", false
		}
		keys[e] = true
		s, err := strconv.Unquote(e.Value)
		return s, err == nil
	}
	return "", false
}

// checkCalls は、files の呼び出しと対訳の表 single（T と F）、plural（Plural）の食い違いを返す。
func checkCalls(files, single, plural map[string]string) []string {
	var faults []string
	report := func(format string, args ...any) { faults = append(faults, fmt.Sprintf(format, args...)) }
	used := map[string]map[string]bool{"en": {}, "enPlural": {}}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		p := parse(name, files[name])
		for _, pos := range p.values {
			report("%s: T、Plural、F を値として使っている。その場で呼ぶ", pos)
		}
		for _, c := range p.calls {
			if !c.literal {
				report("%s: %s の第 1 引数が文字列のリテラルでないので、対訳を確かめられない", c.pos, c.method)
				continue
			}
			table, entries := "en", single
			if c.method == "Plural" {
				table, entries = "enPlural", plural
			}
			used[table][c.key] = true
			if _, ok := entries[c.key]; !ok {
				report("%s: %s に対訳がない: %q", c.pos, table, c.key)
			}
			if v, _ := verbs(c.key); len(v) > 0 && c.method != "F" {
				report("%s: 書式の動詞を含む文言は F に渡す: %q", c.pos, c.key)
			}
		}
	}
	for table, entries := range map[string]map[string]string{"en": single, "enPlural": plural} {
		for _, key := range slices.Sorted(maps.Keys(entries)) {
			tr := entries[key]
			if !used[table][key] {
				report("%s のキーがどこからも使われていない: %q", table, key)
			}
			if tr == "" {
				report("%s の対訳が空: %q", table, key)
			}
			if japanese.MatchString(tr) {
				report("%s の対訳に日本語が残っている: %q -> %q", table, key, tr)
			}
			kv, err1 := verbs(key)
			tv, err2 := verbs(tr)
			if err1 != nil || err2 != nil || !maps.Equal(kv, tv) {
				report("%s のキーと対訳で、引数ごとの書式の動詞が違う: %q -> %q（%v と %v、%v %v）", table, key, tr, kv, tv, err1, err2)
			}
		}
	}
	return faults
}

var verbRe = regexp.MustCompile(`%(?:%|([-+# 0]*[0-9]*(?:\.[0-9]*)?)(?:\[([0-9]+)\])?([a-zA-Z]))?`)

// verbs は、書式の引数の番号（1 から）ごとに、フラグと精度を含む動詞を返す。番号の書かれていない動詞は、直前の動詞の次の引数を取る。
// 同じ種類の引数を入れ違えた対訳（%s の %s -> %s of %s）は、動詞からは見分けられない。
func verbs(format string) (map[int]string, error) {
	out := map[int]string{}
	arg := 0
	for _, m := range verbRe.FindAllStringSubmatch(format, -1) {
		if m[0] == "%%" {
			continue
		}
		if m[3] == "" {
			return nil, fmt.Errorf("malformed verb in %q", format)
		}
		arg++
		if m[2] != "" {
			arg, _ = strconv.Atoi(m[2])
		}
		spec := m[1] + m[3]
		if old, ok := out[arg]; ok && old != spec {
			return nil, fmt.Errorf("argument %d of %q has two verbs", arg, format)
		}
		out[arg] = spec
	}
	return out, nil
}

// TestCheckCalls は、対訳の表の検査が、食い違いの種類ごとに一つずつ報告することを、小さなソースで確かめる。
func TestCheckCalls(t *testing.T) {
	src := func(body string) string { return "package p\nfunc f(l Lang, s string, n int) {\n" + body + "\n}\n" }
	for _, tc := range []struct {
		name, src      string
		single, plural map[string]string
		// want は、ただ一つの報告に含まれる文字列。空なら何も報告しない
		want string
	}{
		{
			name:   "食い違いがない",
			src:    src("_ = l.T(\"目的\")\n_ = l.T((\"一つめ。\" + \"二つめ。\"))\n_ = l.F(\"%s の %s、%.1f%%\", s, s, 1.0)\n_ = l.F(\"ほか %d 件\", n)\n_ = l.Plural(\"目的\")"),
			single: map[string]string{"目的": "Purpose", "一つめ。二つめ。": "One. Two.", "%s の %s、%.1f%%": "%.1[3]f%% %[2]s of %[1]s", "ほか %d 件": "%d more"},
			plural: map[string]string{"目的": "Purposes"},
		},
		{
			name: "T の対訳がない",
			src:  src(`_ = l.T("目的")`),
			want: "p.go:3: en に対訳がない",
		},
		{
			name:   "F の対訳がない",
			src:    src(`_ = l.F("%s の節", s)`),
			single: nil,
			want:   "p.go:3: en に対訳がない",
		},
		{
			name:   "対訳はあるが複数形がない",
			src:    src("_ = l.T(\"型\")\n_ = l.Plural(\"型\")"),
			single: map[string]string{"型": "Type"},
			want:   "p.go:4: enPlural に対訳がない",
		},
		{
			name:   "使われていないキー",
			src:    src(`_ = "目的"`),
			single: map[string]string{"目的": "Purpose"},
			want:   "en のキーがどこからも使われていない",
		},
		{
			name:   "使われていない複数形",
			src:    src(`_ = l.T("型")`),
			single: map[string]string{"型": "Type"},
			plural: map[string]string{"型": "Types"},
			want:   "enPlural のキーがどこからも使われていない",
		},
		{
			name:   "動詞が足りない",
			src:    src(`_ = l.F("%s の %s", s, s)`),
			single: map[string]string{"%s の %s": "%s"},
			want:   "書式の動詞が違う",
		},
		{
			name:   "動詞が多い",
			src:    src(`_ = l.F("%s の節", s)`),
			single: map[string]string{"%s の節": "%s of %s"},
			want:   "書式の動詞が違う",
		},
		{
			name:   "動詞の種類が違う",
			src:    src(`_ = l.F("%d 件", n)`),
			single: map[string]string{"%d 件": "%s items"},
			want:   "書式の動詞が違う",
		},
		{
			name:   "精度が違う",
			src:    src(`_ = l.F("%.1f 秒", 1.0)`),
			single: map[string]string{"%.1f 秒": "%f s"},
			want:   "書式の動詞が違う",
		},
		{
			name:   "語順を変えたのに引数の番号を書いていない",
			src:    src(`_ = l.F("%s が %d 件", s, n)`),
			single: map[string]string{"%s が %d 件": "%d of %s"},
			want:   "書式の動詞が違う",
		},
		{
			name:   "引数の番号を付け忘れた動詞が、次の引数を取る",
			src:    src(`_ = l.F("%s の %s", s, s)`),
			single: map[string]string{"%s の %s": "%[2]s of %s"},
			want:   "書式の動詞が違う",
		},
		{
			name:   "壊れた動詞",
			src:    src(`_ = l.T("割合")`),
			single: map[string]string{"割合": "100% "},
			want:   "書式の動詞が違う",
		},
		{
			name:   "対訳に日本語の文字が残っている",
			src:    src(`_ = l.T("目的")`),
			single: map[string]string{"目的": "Purpose の節"},
			want:   "対訳に日本語が残っている",
		},
		{
			name:   "対訳に全角の約物が残っている",
			src:    src(`_ = l.T("根拠：")`),
			single: map[string]string{"根拠：": "Evidence："},
			want:   "対訳に日本語が残っている",
		},
		{
			name:   "対訳が空",
			src:    src(`_ = l.T("目的")`),
			single: map[string]string{"目的": ""},
			want:   "対訳が空",
		},
		{
			name: "第 1 引数が変数",
			src:  src(`_ = l.T(s)`),
			want: "p.go:3: T の第 1 引数が文字列のリテラルでない",
		},
		{
			name: "第 1 引数が変数を含む式",
			src:  src(`_ = l.F("目的"+s, n)`),
			want: "p.go:3: F の第 1 引数が文字列のリテラルでない",
		},
		{
			name: "メソッドの値",
			src:  src("g := l.T\n_ = g"),
			want: "p.go:3: T、Plural、F を値として使っている",
		},
		{
			name:   "書式を T に渡している",
			src:    src(`_ = l.T("%s の節")`),
			single: map[string]string{"%s の節": "Section %s"},
			want:   "p.go:3: 書式の動詞を含む文言は F に渡す",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := checkCalls(map[string]string{"p.go": tc.src}, tc.single, tc.plural)
			switch {
			case tc.want == "" && len(got) > 0:
				t.Errorf("faults = %v, want none", got)
			case tc.want != "" && (len(got) != 1 || !strings.Contains(got[0], tc.want)):
				t.Errorf("faults = %q, want one with %q", got, tc.want)
			}
		})
	}
}

// checkBypass は、T、Plural、F を通していない日本語のリテラルを返す。
// allowed は「ファイル: リテラルの値」から、通さなくてよい理由への対応。使われなくなった項目も報告する。
func checkBypass(files, allowed map[string]string) []string {
	var faults []string
	seen := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		for _, b := range parse(name, files[name]).bypassed {
			key := name + ": " + b[1]
			if _, ok := allowed[key]; ok {
				seen[key] = true
				continue
			}
			faults = append(faults, fmt.Sprintf("%s: 日本語のリテラルが T、Plural、F を通っていない: %q", b[0], b[1]))
		}
	}
	for _, key := range slices.Sorted(maps.Keys(allowed)) {
		if !seen[key] {
			faults = append(faults, fmt.Sprintf("許す一覧の項目がもう使われていない。消す: %q", key))
		}
	}
	return faults
}

// TestCheckBypass は、T、Plural、F を通していない日本語のリテラルだけを報告することを、小さなソースで確かめる。
func TestCheckBypass(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		allowed   map[string]string
		want      []string
	}{
		{name: "通している", src: `_ = l.T("目的") + l.F("%s の"+"節", s) + l.Plural("型")`},
		{name: "日本語でない", src: `_ = "Purpose → …"`},
		{name: "コメントは数えない", src: "// 目的\n_ = s"},
		{name: "文字列", src: `_ = "目的"`, want: []string{`p.go:3: 日本語のリテラルが T、Plural、F を通っていない: "目的"`}},
		{name: "全角の約物だけ", src: `_ = s + "、"`, want: []string{`"、"`}},
		{name: "文字のリテラル", src: `_ = '。'`, want: []string{`"。"`}},
		{name: "生の文字列", src: "_ = `目的`", want: []string{`"目的"`}},
		{name: "エスケープで書いた文字", src: `_ = "\u76ee\u7684"`, want: []string{`"目的"`}},
		{name: "F の第 2 引数以降", src: `_ = l.F("%s の節", "目的")`, want: []string{`"目的"`}},
		{name: "ほかの関数の引数", src: `_ = p.heading(2, "目的")`, want: []string{`"目的"`}},
		{name: "許す一覧にある", src: `_ = "互換性"`, allowed: map[string]string{"p.go: 互換性": "入力の文書を探す言葉"}},
		{name: "許す一覧はほかのファイルに効かない", src: `_ = "互換性"`, allowed: map[string]string{"q.go: 互換性": "入力の文書を探す言葉"},
			want: []string{`"互換性"`, "もう使われていない"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := checkBypass(map[string]string{"p.go": "package p\nfunc f(l Lang, s string) {\n" + tc.src + "\n}\n"}, tc.allowed)
			if len(got) != len(tc.want) {
				t.Fatalf("faults = %q, want %d", got, len(tc.want))
			}
			for i, w := range tc.want {
				if !strings.Contains(got[i], w) {
					t.Errorf("faults[%d] = %q, want %q", i, got[i], w)
				}
			}
		})
	}
}
