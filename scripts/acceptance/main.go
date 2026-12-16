// Command acceptance は、承認済みの受け入れテストを、後のコミットが変えていないかを検査する。
//
// 受け入れテストは、実装より先に別のコミットで書き、人間がそのコミットだけをレビューして承認する。
// 承認は、そのコミットに trailer `Acceptance-Approved: <承認した人>` を付けて記録する。
// 承認したコミットが触れたファイルは、それより後のコミットでは変えられない。変えたコミットがあると検査は落ちる。
// テストを直す必要が出たら、直したコミットを人間がもう一度承認する（同じ trailer を付ける）。
//
// 承認したコミットが足したテスト関数は、そのコミットの時点で落ち、HEAD で通らなければならない。
// 承認し直したコミットが前に承認したテストを消したパッケージでは、足したテストを置き換えとみなし、承認の時点では走らせない。
// 承認の時点で通るテストは、実装より先に書いた証拠にならないので、検査は落ちる。
//
// 今の振る舞いを固めるテスト（生成結果のシナリオなど）は、trailer `Acceptance-Pinned: <承認した人>` で承認する。
// 承認の時点で落ちることは求めない。そのコミットが触れたファイルは、-base より前に承認したものでも凍結し、
// どの PR のコミットも、承認し直さずには変えられない。Acceptance-Approved のテストを凍結するのは、同じ PR の中だけである。
//
// 使い方：
//
//	go run ./scripts/acceptance [-base main]
//
// -base から HEAD までのコミット（マージを除く）を古い順に見る。
// 終了コードは、問題がなければ 0、あれば 1、実行できなければ 2。
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

const (
	trailer       = "Acceptance-Approved"
	pinnedTrailer = "Acceptance-Pinned"
)

func main() {
	base := flag.String("base", "main", "検査を始める基準のブランチかコミット（これより後のコミットを見る）")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "acceptance: 引数は取らない")
		os.Exit(2)
	}
	commits, err := readCommits(*base)
	if err != nil {
		fmt.Fprintln(os.Stderr, "acceptance:", err)
		os.Exit(2)
	}
	pinned, err := readPinned(*base)
	if err != nil {
		fmt.Fprintln(os.Stderr, "acceptance:", err)
		os.Exit(2)
	}
	var problems []fmt.Stringer
	for _, p := range Check(append(pinned, commits...)) {
		problems = append(problems, p)
	}
	changes, err := readChanges(commits)
	if err != nil {
		fmt.Fprintln(os.Stderr, "acceptance:", err)
		os.Exit(2)
	}
	runs, err := Verify(Plan(changes))
	if err != nil {
		fmt.Fprintln(os.Stderr, "acceptance:", err)
		os.Exit(2)
	}
	for _, p := range runs {
		problems = append(problems, p)
	}
	os.Exit(report(problems, commits, os.Stdout))
}

func report(problems []fmt.Stringer, commits []Commit, out io.Writer) int {
	approved := 0
	for _, c := range commits {
		if c.Approved {
			approved++
		}
	}
	for _, p := range problems {
		fmt.Fprintln(out, p)
	}
	fmt.Fprintf(out, "コミット %d 件、承認したコミット %d 件、問題 %d 件\n", len(commits), approved, len(problems))
	if len(problems) > 0 {
		return 1
	}
	return 0
}

// readCommits は、base から HEAD までのコミット（マージを除く）を古い順に返す。
func readCommits(base string) ([]Commit, error) {
	return logCommits(func(Commit) bool { return true }, "--reverse", base+"..HEAD")
}

// readPinned は、base までの履歴にある、Acceptance-Pinned の付いたコミットを古い順に返す。
// Files はテストのファイルに絞る。履歴のコミットは凍結を始めるためだけに使い、そのコミット自身の問題は問わない。
func readPinned(base string) ([]Commit, error) {
	commits, err := logCommits(func(c Commit) bool { return c.Pinned }, "--reverse", base)
	for i, c := range commits {
		var tests []string
		for _, f := range c.Files {
			if isTest(f) {
				tests = append(tests, f)
			}
		}
		commits[i].Files = tests
	}
	return commits, err
}

// logCommits は、git log に revs を渡して選んだコミット（マージを除く）のうち、keep が真のものを返す。
func logCommits(keep func(Commit) bool, revs ...string) ([]Commit, error) {
	format := "--format=%H%x00%s%x00%(trailers:key=" + trailer + ",valueonly,separator=%x2C)%x00%(trailers:key=" + pinnedTrailer + ",valueonly,separator=%x2C)%x1e"
	out, err := git(append([]string{"log", "--no-merges", format}, revs...)...)
	if err != nil {
		return nil, err
	}
	var commits []Commit
	for _, rec := range strings.Split(out, "\x1e") {
		rec = strings.TrimSpace(rec)
		if rec == "" {
			continue
		}
		f := strings.Split(rec, "\x00")
		if len(f) != 4 {
			return nil, fmt.Errorf("git log の出力を読めない（件名に制御文字がある？）: %q", rec)
		}
		pinned := strings.TrimSpace(f[3]) != ""
		c := Commit{Hash: f[0], Subject: f[1], Approved: pinned || strings.TrimSpace(f[2]) != "", Pinned: pinned}
		if !keep(c) {
			continue
		}
		files, err := git("diff-tree", "--no-commit-id", "--name-only", "-r", "--no-renames", "--root", c.Hash)
		if err != nil {
			return nil, err
		}
		c.Files = strings.Fields(files)
		commits = append(commits, c)
	}
	return commits, nil
}

func git(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, ee.Stderr)
		}
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return string(out), nil
}
