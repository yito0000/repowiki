package main

import (
	"reflect"
	"testing"
)

func TestCheck(t *testing.T) {
	approve := Commit{Hash: "a1", Approved: true, Files: []string{"x/x_test.go", "x/testdata/in.go"}}
	tests := []struct {
		name    string
		commits []Commit
		want    []string // "コミット:パス:承認したコミット"
	}{
		{
			name:    "実装は承認済みのテストに触れない",
			commits: []Commit{approve, {Hash: "b1", Files: []string{"x/x.go", "x/other_test.go"}}},
		},
		{
			name:    "実装が承認済みのテストを変える",
			commits: []Commit{approve, {Hash: "b1", Files: []string{"x/x.go", "x/x_test.go"}}, {Hash: "b2", Files: []string{"x/testdata/in.go"}}},
			want:    []string{"b1:x/x_test.go:a1", "b2:x/testdata/in.go:a1"},
		},
		{
			name:    "承認より前の変更は問わない",
			commits: []Commit{{Hash: "b0", Files: []string{"x/x_test.go"}}, approve},
		},
		{
			name:    "承認し直したコミットは承認済みのテストを変えてよい",
			commits: []Commit{approve, {Hash: "a2", Approved: true, Files: []string{"x/x_test.go"}}, {Hash: "b1", Files: []string{"x/x_test.go"}}},
			want:    []string{"b1:x/x_test.go:a2"},
		},
		{
			name:    "テスト以外のファイルは承認できない",
			commits: []Commit{{Hash: "a1", Approved: true, Files: []string{"x/x_test.go", "x/x.go", "testdata.go"}}, {Hash: "b1", Files: []string{"x/x.go"}}},
			want:    []string{"a1:x/x.go:", "a1:testdata.go:"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, p := range Check(tt.commits) {
				got = append(got, p.Commit.Hash+":"+p.Path+":"+p.ApprovedIn.Hash)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Check = %v, want %v", got, tt.want)
			}
		})
	}
}
