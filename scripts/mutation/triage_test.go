package main

import (
	"reflect"
	"strings"
	"testing"
)

const report = `{"go_module":"m","files":[{"file_name":"a.go","mutations":[
{"id":"internal/a/a.go:F:CONDITIONALS_BOUNDARY#1","type":"CONDITIONALS_BOUNDARY","status":"LIVED","line":9,"column":4},
{"id":"internal/a/a.go:F:ARITHMETIC_BASE#1","type":"ARITHMETIC_BASE","status":"LIVED","line":3,"column":7},
{"id":"internal/a/a.go:F:CONDITIONALS_NEGATION#1","type":"CONDITIONALS_NEGATION","status":"KILLED","line":5,"column":2},
{"id":"internal/a/a.go:G:INVERT_NEGATIVES#1","type":"INVERT_NEGATIVES","status":"NOT COVERED","line":20,"column":1},
{"id":"internal/a/a.go:G:ARITHMETIC_BASE#1","type":"ARITHMETIC_BASE","status":"TIMED OUT","line":21,"column":1}]},
{"file_name":"b.go","mutations":[
{"id":"internal/b/b.go:H:ARITHMETIC_BASE#1","type":"ARITHMETIC_BASE","status":"LIVED","line":1,"column":1}]},
{"file_name":"s.go","mutations":[
{"id":"internal/a/sub/s.go:S:CONDITIONALS_BOUNDARY#1","type":"CONDITIONALS_BOUNDARY","status":"KILLED","line":2,"column":1}]}]}`

func TestTriage(t *testing.T) {
	mutants, err := ParseReport(strings.NewReader(report))
	if err != nil {
		t.Fatal(err)
	}
	accepted := map[string]string{
		"internal/b/b.go:H:ARITHMETIC_BASE#1":           "理由",
		"internal/a/a.go:F:CONDITIONALS_NEGATION#1":     "いまは殺せている",
		"internal/a/sub/s.go:S:CONDITIONALS_BOUNDARY#1": "テストのない子のパッケージ。いまは殺せている",
		"internal/c/c.go:K:ARITHMETIC_BASE#1":           "今回は流していないパッケージ",
		"internal/a/a.go:G:ARITHMETIC_BASE#1":           "今回は時間切れ",
		"internal/a/a.go:Gone:ARITHMETIC_BASE#1":        "コードが変わって消えた",
	}
	res := Triage(mutants, accepted)

	var open []string
	for _, m := range res.Open {
		open = append(open, m.ID)
	}
	// 未判断の Lived だけが、ファイルと行の順に出る。KILLED と NOT COVERED は出ない。
	wantOpen := []string{"internal/a/a.go:F:ARITHMETIC_BASE#1", "internal/a/a.go:F:CONDITIONALS_BOUNDARY#1"}
	if !reflect.DeepEqual(open, wantOpen) {
		t.Errorf("Open = %v, want %v", open, wantOpen)
	}
	if want := map[string]int{"internal/a": 1}; !reflect.DeepEqual(res.NotCovered, want) {
		t.Errorf("NotCovered = %v, want %v", res.NotCovered, want)
	}
	if res.Accepted != 1 {
		t.Errorf("Accepted = %d, want 1", res.Accepted)
	}
	// 報告に変異体のあるパッケージで生き残らなくなった行だけが古い。
	// ./internal/a を流すと、テストのない子の internal/a/sub の変異体も報告に入るので、その行も照らす。
	// 報告にないパッケージの行と、時間切れで判定のつかなかった行は判断できないので残す。
	wantStale := []string{"internal/a/a.go:F:CONDITIONALS_NEGATION#1", "internal/a/a.go:Gone:ARITHMETIC_BASE#1", "internal/a/sub/s.go:S:CONDITIONALS_BOUNDARY#1"}
	if !reflect.DeepEqual(res.Stale, wantStale) {
		t.Errorf("Stale = %v, want %v", res.Stale, wantStale)
	}
}

func TestParseAccepted(t *testing.T) {
	got, err := ParseAccepted(strings.NewReader("# 見出し\n\ninternal/a/a.go:F:X#1\t別のテストで確かめている\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"internal/a/a.go:F:X#1": "別のテストで確かめている"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	for name, in := range map[string]string{
		"理由がない":   "internal/a/a.go:F:X#1\n",
		"理由が空白だけ": "internal/a/a.go:F:X#1\t  \n",
		"ID が重複":  "internal/a/a.go:F:X#1\tr\ninternal/a/a.go:F:X#1\tr\n",
	} {
		if _, err := ParseAccepted(strings.NewReader(in)); err == nil {
			t.Errorf("%s: 誤りにならなかった", name)
		}
	}
}
