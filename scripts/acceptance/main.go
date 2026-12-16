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

const trailer = "Acceptance-Approved"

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
	var problems []fmt.Stringer
	for _, p := range Check(commits) {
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

func readCommits(base string) ([]Commit, error) {
	hashes, err := git("rev-list", "--reverse", "--no-merges", base+"..HEAD")
	if err != nil {
		return nil, err
	}
	var commits []Commit
	for _, h := range strings.Fields(hashes) {
		meta, err := git("log", "-1", "--format=%s%x00%(trailers:key="+trailer+",valueonly,separator=%x2C)", h)
		if err != nil {
			return nil, err
		}
		subject, approver, _ := strings.Cut(strings.TrimRight(meta, "\n"), "\x00")
		files, err := git("diff-tree", "--no-commit-id", "--name-only", "-r", "--no-renames", "--root", h)
		if err != nil {
			return nil, err
		}
		commits = append(commits, Commit{
			Hash:     h,
			Subject:  subject,
			Approved: strings.TrimSpace(approver) != "",
			Files:    strings.Fields(files),
		})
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
