package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
)

// Mutant は Gremlins の報告にある変異体の一つ。
// ID は「ファイルのパス:関数:種類#連番」の形で、行番号を含まないので、関数の外の編集では変わらない。
type Mutant struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Status string `json:"status"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

// File は ID から取り出した、モジュールの根からのファイルのパス。
func (m Mutant) File() string {
	file, _, _ := strings.Cut(m.ID, ":")
	return file
}

// Package は変異体のあるパッケージのディレクトリ。
func (m Mutant) Package() string { return path.Dir(m.File()) }

const (
	lived      = "LIVED"
	killed     = "KILLED"
	notCovered = "NOT COVERED"
)

// ParseReport は gremlins unleash -o が書き出す JSON を読む。
func ParseReport(r io.Reader) ([]Mutant, error) {
	var report struct {
		Files []struct {
			Mutations []Mutant `json:"mutations"`
		} `json:"files"`
	}
	if err := json.NewDecoder(r).Decode(&report); err != nil {
		return nil, fmt.Errorf("Gremlins の報告を読めない: %w", err)
	}
	var mutants []Mutant
	for _, f := range report.Files {
		mutants = append(mutants, f.Mutations...)
	}
	return mutants, nil
}

// ParseAccepted は、生き残ってよいと判断した変異体の台帳を読む。
// 1 行に「ID<タブ>理由」を書く。空行と # で始まる行は読み飛ばす。理由のない行は誤りにする。
func ParseAccepted(r io.Reader) (map[string]string, error) {
	accepted := map[string]string{}
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		id, reason, _ := strings.Cut(line, "\t")
		id, reason = strings.TrimSpace(id), strings.TrimSpace(reason)
		if reason == "" {
			return nil, fmt.Errorf("%d 行目: 理由がない（ID とタブ区切りで理由を書く）: %s", n, id)
		}
		if _, dup := accepted[id]; dup {
			return nil, fmt.Errorf("%d 行目: 同じ ID が二度ある: %s", n, id)
		}
		accepted[id] = reason
	}
	return accepted, sc.Err()
}

// Result は報告を台帳に照らした結果。
type Result struct {
	// Open は生き残ったが、まだ判断していない変異体。テストを足すか、理由を付けて台帳に載せる。
	Open []Mutant
	// Accepted は生き残り、台帳で許容済みの変異体の数。
	Accepted int
	// NotCovered はパッケージごとの、そのパッケージのテストが一度も実行しない変異体の数。
	// 一つずつは判断しないが、テストを別のパッケージに置いたパッケージ（internal/analyze/golang/entry など）では、
	// 穴のほとんどがここに入るので、Open が空でも穴がないとは言えない。
	NotCovered map[string]int
	// Stale は台帳にあるが、今回の報告で殺されたか、報告から消えた変異体の ID。
	// テストで殺せるようになったか、コードが変わって ID が消えたので、台帳から外す。
	// 時間切れ（TIMED OUT）などで判定のつかなかった変異体は、次の回で Lived に戻りうるので古いとしない。
	Stale []string
}

// Triage は報告の変異体を台帳に照らす。台帳の古い行は、報告に変異体のあるパッケージの中だけで探す。
// 流したディレクトリの下にテストのない子のパッケージがあると、Gremlins はその変異体も報告に入れるので、
// 引数のディレクトリではなく報告から決める。
func Triage(mutants []Mutant, accepted map[string]string) Result {
	res := Result{NotCovered: map[string]int{}}
	status := map[string]string{}
	ran := map[string]bool{}
	for _, m := range mutants {
		ran[m.Package()] = true
		status[m.ID] = m.Status
		if m.Status == notCovered {
			res.NotCovered[m.Package()]++
		}
		if m.Status != lived {
			continue
		}
		if _, ok := accepted[m.ID]; ok {
			res.Accepted++
			continue
		}
		res.Open = append(res.Open, m)
	}
	for id := range accepted {
		st, found := status[id]
		if ran[(Mutant{ID: id}).Package()] && (!found || st == killed) {
			res.Stale = append(res.Stale, id)
		}
	}
	sort.Slice(res.Open, func(i, j int) bool {
		a, b := res.Open[i], res.Open[j]
		if a.File() != b.File() {
			return a.File() < b.File()
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Column < b.Column
	})
	sort.Strings(res.Stale)
	return res
}
