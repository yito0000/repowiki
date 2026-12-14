// Command mutation は、変更したパッケージに Gremlins を流し、生き残った変異体（Lived）のうち未判断のものを一覧にする。
// Lived は、テストが見ていない振る舞いである。一つずつ、テストを足して殺すか、生き残ってよい理由を台帳に書く。
// 台帳（scripts/mutation/accepted.tsv）に載った変異体は、次からは一覧に出ない。
//
// 使い方：
//
//	go run ./scripts/mutation [-base main] [-report out.json] [パッケージのディレクトリ...]
//
// パッケージを指定しないと、-base との merge-base から変わった .go のファイル（未コミットと未追跡を含む）のパッケージに流す。
// -report を指定すると Gremlins を流さず、既存の報告（gremlins unleash -o の出力）を台帳に照らす。
//
// 終了コードは、未判断の Lived も台帳の古い行もなければ 0、あれば 1、実行できなければ 2。
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const ledgerPath = "scripts/mutation/accepted.tsv"

func main() {
	base := flag.String("base", "main", "変更を比べる基準のブランチかコミット")
	reportPath := flag.String("report", "", "Gremlins を流さず、この報告を読む")
	flag.Parse()
	for _, a := range flag.Args() {
		if strings.HasPrefix(a, "-") {
			fmt.Fprintf(os.Stderr, "mutation: フラグはパッケージより前に書く: %s\n", a)
			os.Exit(2)
		}
	}
	if *reportPath != "" && flag.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "mutation: -report とパッケージは一緒に指定できない")
		os.Exit(2)
	}

	code, err := run(*base, *reportPath, flag.Args(), os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "mutation:", err)
		os.Exit(2)
	}
	os.Exit(code)
}

func run(base, reportPath string, args []string, out io.Writer) (int, error) {
	f, err := os.Open(ledgerPath)
	if err != nil {
		return 0, fmt.Errorf("台帳を開けない（モジュールの根で実行する）: %w", err)
	}
	accepted, err := ParseAccepted(f)
	f.Close()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", ledgerPath, err)
	}

	packages := normalize(args)
	if reportPath == "" {
		if len(packages) == 0 {
			if packages, err = changedPackages(base); err != nil {
				return 0, err
			}
		}
		if len(packages) == 0 {
			fmt.Fprintf(out, "%s から変わった Go のパッケージはない\n", base)
			return 0, nil
		}
		tmp, err := os.CreateTemp("", "gremlins-*.json")
		if err != nil {
			return 0, err
		}
		tmp.Close()
		defer os.Remove(tmp.Name())
		if err := unleash(tmp.Name(), packages); err != nil {
			return 0, err
		}
		reportPath = tmp.Name()
	}

	rf, err := os.Open(reportPath)
	if err != nil {
		return 0, err
	}
	// Gremlins は変異体が一つもないと報告を書かない。
	if st, err := rf.Stat(); err == nil && st.Size() == 0 {
		rf.Close()
		fmt.Fprintln(out, "変異体はない")
		return 0, nil
	}
	mutants, err := ParseReport(rf)
	rf.Close()
	if err != nil {
		return 0, err
	}
	res := Triage(mutants, accepted)
	printResult(out, res)
	if len(res.Open) > 0 || len(res.Stale) > 0 {
		return 1, nil
	}
	return 0, nil
}

// normalize は引数のディレクトリを、モジュールの根からの / 区切りのパスにそろえる（./internal/x/ → internal/x）。
func normalize(dirs []string) []string {
	var out []string
	for _, d := range dirs {
		out = append(out, path.Clean(filepath.ToSlash(d)))
	}
	return out
}

// changedPackages は base との merge-base から変わった .go のファイルを持つ、いまも存在するディレクトリを返す。
// テストのファイルだけが変わったパッケージも含める。テストを足すと Lived が減るからである。
func changedPackages(base string) ([]string, error) {
	diff, err := gitLines("diff", "--name-only", "--merge-base", base)
	if err != nil {
		return nil, err
	}
	untracked, err := gitLines("ls-files", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	for _, f := range append(diff, untracked...) {
		dir := path.Dir(f)
		if !strings.HasSuffix(f, ".go") || strings.Contains("/"+dir+"/", "/testdata/") {
			continue
		}
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			continue
		}
		set[dir] = true
	}
	var dirs []string
	for d := range set {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	return dirs, nil
}

func gitLines(args ...string) ([]string, error) {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.Fields(string(out)), nil
}

// unleash は Gremlins を一度だけ流す。進み具合は標準エラーに出し、標準出力は一覧に使う。
// Gremlins は報告を書いた後でも、Killed と Lived がともに 0 だと非 0 で終わるので、報告が書かれていれば誤りにしない。
func unleash(reportPath string, packages []string) error {
	args := []string{"tool", "gremlins", "unleash", "-o", reportPath}
	for _, p := range packages {
		args = append(args, "./"+p)
	}
	fmt.Fprintf(os.Stderr, "go %s\n", strings.Join(args, " "))
	cmd := exec.Command("go", args...)
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Run(); err != nil {
		if st, serr := os.Stat(reportPath); serr == nil && st.Size() > 0 {
			fmt.Fprintf(os.Stderr, "gremlins は %v で終わったが、報告は書かれたので照らす\n", err)
			return nil
		}
		return fmt.Errorf("gremlins: %w", err)
	}
	return nil
}

func printResult(out io.Writer, res Result) {
	lines := sourceLines{}
	for _, m := range res.Open {
		fmt.Fprintf(out, "%s:%d:%d %s\n", m.File(), m.Line, m.Column, m.Type)
		fmt.Fprintf(out, "\t%s\n", m.ID)
		if src, ok := lines.get(m.File(), m.Line); ok {
			fmt.Fprintf(out, "\t| %s\n", strings.TrimSpace(src))
		}
	}
	for _, id := range res.Stale {
		fmt.Fprintf(out, "台帳から外す（もう生き残っていない）: %s\n", id)
	}
	var pkgs []string
	for p := range res.NotCovered {
		pkgs = append(pkgs, p)
	}
	sort.Strings(pkgs)
	for _, p := range pkgs {
		fmt.Fprintf(out, "%s: テストが実行しない変異体（NOT COVERED）%d 件\n", p, res.NotCovered[p])
	}
	fmt.Fprintf(out, "未判断の Lived %d 件、台帳で許容済み %d 件、台帳の古い行 %d 件\n",
		len(res.Open), res.Accepted, len(res.Stale))
}

// sourceLines は一覧に添えるソースの行を、ファイルごとに一度だけ読む。
type sourceLines map[string][]string

func (s sourceLines) get(file string, line int) (string, bool) {
	ls, ok := s[file]
	if !ok {
		f, err := os.Open(file)
		if err == nil {
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				ls = append(ls, sc.Text())
			}
			f.Close()
		}
		s[file] = ls
	}
	if line < 1 || line > len(ls) {
		return "", false
	}
	return ls[line-1], true
}
