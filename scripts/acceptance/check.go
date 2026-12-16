package main

import (
	"fmt"
	"strings"
)

// Commit は、検査に使うコミットの情報である。
type Commit struct {
	Hash     string
	Subject  string
	Approved bool     // Acceptance-Approved か Acceptance-Pinned の trailer がある
	Pinned   bool     // Acceptance-Pinned の trailer がある。今の振る舞いを固めるテストを承認した
	Files    []string // 追加、変更、削除したパス。名前の変更は元と先の両方
}

// Problem は、検査で見つかった問題の一つである。
type Problem struct {
	Commit Commit
	Path   string
	// ApprovedIn は、Path を承認したコミット。空なら、承認したコミットがテスト以外のファイルに触れている。
	ApprovedIn Commit
}

func (p Problem) String() string {
	if p.ApprovedIn.Hash == "" {
		return fmt.Sprintf("%s %s\n\t承認したコミットがテスト以外のファイルに触れている: %s", short(p.Commit.Hash), p.Commit.Subject, p.Path)
	}
	return fmt.Sprintf("%s %s\n\t承認済みのテストを変えている: %s（%s で承認）", short(p.Commit.Hash), p.Commit.Subject, p.Path, short(p.ApprovedIn.Hash))
}

func short(h string) string {
	if len(h) > 7 {
		return h[:7]
	}
	return h
}

// Check は、古い順に並んだコミットを見て、承認済みのテストを後から変えたコミットと、
// テスト以外のファイルを承認したコミットを返す。承認したコミット自身が承認済みのファイルを変えるのは、
// 人間がもう一度承認したことになるので許す。
func Check(commits []Commit) []Problem {
	var problems []Problem
	frozen := map[string]Commit{}
	for _, c := range commits {
		if c.Approved {
			for _, f := range c.Files {
				if !isTest(f) {
					problems = append(problems, Problem{Commit: c, Path: f})
					continue
				}
				frozen[f] = c
			}
			continue
		}
		for _, f := range c.Files {
			if by, ok := frozen[f]; ok {
				problems = append(problems, Problem{Commit: c, Path: f, ApprovedIn: by})
			}
		}
	}
	return problems
}

// isTest は、受け入れテストとして承認できるパスかを返す。テストのコードと、テストが読むデータに限る。
func isTest(path string) bool {
	return strings.HasSuffix(path, "_test.go") || strings.Contains("/"+path, "/testdata/")
}
