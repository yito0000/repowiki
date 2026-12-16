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

// Suite は、承認したコミットのテスト関数を、パッケージのディレクトリごとにまとめたものである。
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

var testFunc = regexp.MustCompile(`^([+-])func (Test\w*)\(\w+ \*testing\.T\)`)

// Change は、承認したコミットが _test.go で足したテスト関数と消したテスト関数である。どちらもパッケージのディレクトリごと。
type Change struct {
	Commit  Commit
	Added   map[string][]string
	Removed map[string][]string
}

// changedTests は、コミットの差分（git diff-tree -p）から、_test.go で足したテスト関数と消したテスト関数をパッケージごとに返す。
// 名前を変えたテストは、古い名前を消して新しい名前を足したものとして現れる。
func changedTests(patch string) (added, removed map[string][]string) {
	added, removed = map[string][]string{}, map[string][]string{}
	oldFile, newFile := "", ""
	testFile := func(f, prefix string) string {
		if f, ok := strings.CutPrefix(f, prefix); ok && strings.HasSuffix(f, "_test.go") {
			return f
		}
		return ""
	}
	for _, line := range strings.Split(patch, "\n") {
		if f, ok := strings.CutPrefix(line, "--- "); ok {
			oldFile = testFile(f, "a/")
			continue
		}
		if f, ok := strings.CutPrefix(line, "+++ "); ok {
			newFile = testFile(f, "b/")
			continue
		}
		m := testFunc.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if m[1] == "+" && newFile != "" {
			dir := path.Dir(newFile)
			added[dir] = append(added[dir], m[2])
		} else if m[1] == "-" && oldFile != "" {
			dir := path.Dir(oldFile)
			removed[dir] = append(removed[dir], m[2])
		}
	}
	return added, removed
}

// Plan は、古い順に並んだ承認したコミットの変更から、走らせるテストを決める。
//
// red は、承認の時点で落ちなければならないテストである。承認したコミットが新しく足したテスト関数に限る。
// 今の振る舞いを固めるテスト（Pinned のコミットが足したもの）は、承認の時点で通るのが正しいので含めない。
// ただし、同じ名前を消して足したもの（ファイルの間の移動）と、前に承認したテストを同じコミットで消したパッケージに足したもの
// （テストを直して承認し直したときの名前の変更）は、前のテストの置き換えなので含めない。
// 承認し直す時点では実装が先にあるので、置き換えたテストは承認の時点で通るのが正しい。
//
// head は、HEAD で通らなければならないテストである。承認したテストのうち、後の承認で消されていないもの全部。
func Plan(changes []Change) (red, head []Suite) {
	alive := map[string]map[string]Commit{} // パッケージ → 承認済みのテスト → 承認したコミット
	for _, c := range changes {
		r := map[string][]string{}
		for _, dir := range unionKeys(c.Added, c.Removed) {
			added := set(c.Added[dir])
			if alive[dir] == nil {
				alive[dir] = map[string]Commit{}
			}
			replaced := false
			for _, name := range c.Removed[dir] {
				if _, ok := alive[dir][name]; ok && !added[name] {
					delete(alive[dir], name)
					replaced = true
				}
			}
			moved := set(c.Removed[dir])
			for _, name := range c.Added[dir] {
				if moved[name] {
					if _, ok := alive[dir][name]; !ok {
						alive[dir][name] = c.Commit
					}
					continue
				}
				alive[dir][name] = c.Commit
				if !replaced && !c.Commit.Pinned {
					r[dir] = append(r[dir], name)
				}
			}
		}
		if len(r) > 0 {
			red = append(red, Suite{Commit: c.Commit, Tests: r})
		}
	}
	for _, c := range changes {
		h := map[string][]string{}
		for dir, tests := range alive {
			for name, by := range tests {
				if by.Hash == c.Commit.Hash {
					h[dir] = append(h[dir], name)
				}
			}
		}
		for _, names := range h {
			sort.Strings(names)
		}
		if len(h) > 0 {
			head = append(head, Suite{Commit: c.Commit, Tests: h})
		}
	}
	return red, head
}

func set(names []string) map[string]bool {
	s := make(map[string]bool, len(names))
	for _, n := range names {
		s[n] = true
	}
	return s
}

func unionKeys(a, b map[string][]string) []string {
	keys := sortedKeys(a)
	for _, k := range sortedKeys(b) {
		if _, ok := a[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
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

// readChanges は、承認したコミットごとに、足したテスト関数と消したテスト関数を集める。
func readChanges(commits []Commit) ([]Change, error) {
	var changes []Change
	for _, c := range commits {
		if !c.Approved {
			continue
		}
		patch, err := git("diff-tree", "-p", "--no-commit-id", "-r", "--no-renames", "--root", c.Hash, "--", "*_test.go")
		if err != nil {
			return nil, err
		}
		added, removed := changedTests(patch)
		changes = append(changes, Change{Commit: c, Added: added, Removed: removed})
	}
	return changes, nil
}

// Verify は、red のテストを承認したコミットの時点（落ちるはず）で、head のテストを HEAD（通るはず）で走らせる。
// 承認の時点はコミットを一時的な worktree に取り出して走らせ、HEAD は作業ディレクトリで走らせる。
func Verify(red, head []Suite) ([]RunProblem, error) {
	var problems []RunProblem
	for _, s := range red {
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
		}
		_, rmErr := git("worktree", "remove", "--force", dir)
		os.RemoveAll(dir)
		if rmErr != nil {
			return nil, rmErr
		}
	}
	for _, s := range head {
		for _, pkg := range sortedKeys(s.Tests) {
			problems = append(problems, judge(s, pkg, goTest("", pkg, s.Tests[pkg]), true)...)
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
