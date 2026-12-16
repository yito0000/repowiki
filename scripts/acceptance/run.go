package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"regexp"
	"sort"
	"strings"
)

// Suite は、承認したコミットが足したテスト関数を、パッケージのディレクトリごとにまとめたものである。
type Suite struct {
	Commit Commit
	Tests  map[string][]string // パッケージのディレクトリ → テスト関数の名前
}

// RunProblem は、承認したテストが、承認の時点で落ちていないか、HEAD で通っていないことを表す。
type RunProblem struct {
	Commit Commit
	Pkg    string
	Test   string
	Status string // go test が報告した結果。走らなかったら空
	AtHead bool   // false なら承認の時点の問題
}

func (p RunProblem) String() string {
	status := p.Status
	if status == "" {
		status = "not run"
	}
	if p.AtHead {
		return fmt.Sprintf("%s %s\n\t承認したテストが HEAD で通らない: %s の %s（%s）", short(p.Commit.Hash), p.Commit.Subject, p.Pkg, p.Test, status)
	}
	return fmt.Sprintf("%s %s\n\t承認したテストが承認の時点で落ちていない（実装より先に書いた証拠にならない）: %s の %s（%s）", short(p.Commit.Hash), p.Commit.Subject, p.Pkg, p.Test, status)
}

var testFunc = regexp.MustCompile(`^\+func (Test\w*)\(\w+ \*testing\.T\)`)

// addedTests は、コミットの差分（git diff-tree -p）から、_test.go に足したテスト関数をパッケージごとに返す。
func addedTests(patch string) map[string][]string {
	tests := map[string][]string{}
	file := ""
	for _, line := range strings.Split(patch, "\n") {
		if f, ok := strings.CutPrefix(line, "+++ "); ok {
			file = ""
			if f, ok := strings.CutPrefix(f, "b/"); ok && strings.HasSuffix(f, "_test.go") {
				file = f
			}
			continue
		}
		if m := testFunc.FindStringSubmatch(line); m != nil && file != "" {
			dir := path.Dir(file)
			tests[dir] = append(tests[dir], m[1])
		}
	}
	return tests
}

// results は、go test -json の出力から、トップレベルのテストごとの最後の結果（pass、fail、skip）を返す。
func results(out string) map[string]string {
	res := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(make([]byte, 0, 1<<20), 1<<24)
	for sc.Scan() {
		var ev struct{ Action, Test string }
		if json.Unmarshal(sc.Bytes(), &ev) != nil || ev.Test == "" || strings.Contains(ev.Test, "/") {
			continue
		}
		switch ev.Action {
		case "pass", "fail", "skip":
			res[ev.Test] = ev.Action
		}
	}
	return res
}

// judge は、テストの結果を比べる。承認の時点では通っていたら、HEAD では通っていなかったら問題にする。
func judge(s Suite, pkg string, res map[string]string, atHead bool) []RunProblem {
	var problems []RunProblem
	for _, name := range s.Tests[pkg] {
		if (res[name] == "pass") != atHead {
			problems = append(problems, RunProblem{Commit: s.Commit, Pkg: pkg, Test: name, Status: res[name], AtHead: atHead})
		}
	}
	return problems
}

// readSuites は、承認したコミットごとに、足したテスト関数を集める。テスト関数を足していないコミットは含めない。
func readSuites(commits []Commit) ([]Suite, error) {
	var suites []Suite
	for _, c := range commits {
		if !c.Approved {
			continue
		}
		patch, err := git("diff-tree", "-p", "--no-commit-id", "-r", "--no-renames", "--root", c.Hash, "--", "*_test.go")
		if err != nil {
			return nil, err
		}
		if tests := addedTests(patch); len(tests) > 0 {
			suites = append(suites, Suite{Commit: c, Tests: tests})
		}
	}
	return suites, nil
}

// Verify は、承認したテストを、承認したコミットの時点（落ちるはず）と HEAD（通るはず）で走らせる。
// 承認の時点はコミットを一時的な worktree に取り出して走らせ、HEAD は作業ディレクトリで走らせる。
func Verify(suites []Suite) ([]RunProblem, error) {
	var problems []RunProblem
	for _, s := range suites {
		dir, err := os.MkdirTemp("", "acceptance-")
		if err != nil {
			return nil, err
		}
		if _, err := git("worktree", "add", "--detach", dir, s.Commit.Hash); err != nil {
			os.RemoveAll(dir)
			return nil, err
		}
		for _, pkg := range sortedKeys(s.Tests) {
			problems = append(problems, judge(s, pkg, goTest(dir, pkg, s.Tests[pkg]), false)...)
			problems = append(problems, judge(s, pkg, goTest("", pkg, s.Tests[pkg]), true)...)
		}
		_, rmErr := git("worktree", "remove", "--force", dir)
		os.RemoveAll(dir)
		if rmErr != nil {
			return nil, rmErr
		}
	}
	return problems, nil
}

// goTest は、dir（空なら作業ディレクトリ）で pkg のテスト names を走らせ、結果を返す。
// テストが落ちたときやビルドできないときも終了コードは 0 でないので、成否は出力だけで決める。
func goTest(dir, pkg string, names []string) map[string]string {
	cmd := exec.Command("go", "test", "-count=1", "-json", "-run", "^("+strings.Join(names, "|")+")$", "./"+pkg)
	cmd.Dir = dir
	out, _ := cmd.Output()
	return results(string(out))
}

func sortedKeys(m map[string][]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
