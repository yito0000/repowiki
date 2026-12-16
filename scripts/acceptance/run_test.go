package main

import (
	"reflect"
	"testing"
)

func TestChangedTests(t *testing.T) {
	patch := `diff --git a/x/x_test.go b/x/x_test.go
--- a/x/x_test.go
+++ b/x/x_test.go
@@ -1,3 +1,9 @@
 func TestOld(t *testing.T) {}
-func TestRenamed(t *testing.T) {}
+func TestNew(t *testing.T) {
+}
+func helper(t *testing.T) {}
+func BenchmarkNew(b *testing.B) {}
diff --git a/y_test.go b/y_test.go
new file mode 100644
--- /dev/null
+++ b/y_test.go
@@ -0,0 +1 @@
+func TestRoot(tt *testing.T) {}
diff --git a/x/gone_test.go b/x/gone_test.go
--- a/x/gone_test.go
+++ /dev/null
@@ -1 +0,0 @@
-func TestGone(t *testing.T) {}
`
	added, removed := changedTests(patch)
	if want := map[string][]string{"x": {"TestNew"}, ".": {"TestRoot"}}; !reflect.DeepEqual(added, want) {
		t.Errorf("added = %v, want %v", added, want)
	}
	if want := map[string][]string{"x": {"TestRenamed", "TestGone"}}; !reflect.DeepEqual(removed, want) {
		t.Errorf("removed = %v, want %v", removed, want)
	}
}

func TestPlan(t *testing.T) {
	a1, a2 := Commit{Hash: "a1"}, Commit{Hash: "a2"}
	m := func(kv ...string) map[string][]string {
		out := map[string][]string{}
		for i := 0; i < len(kv); i += 2 {
			out[kv[i]] = append(out[kv[i]], kv[i+1])
		}
		return out
	}
	// "コミット:パッケージ:テスト" の一覧にする
	flat := func(ss []Suite) []string {
		var out []string
		for _, s := range ss {
			for _, pkg := range sortedKeys(s.Tests) {
				for _, name := range s.Tests[pkg] {
					out = append(out, s.Commit.Hash+":"+pkg+":"+name)
				}
			}
		}
		return out
	}
	tests := []struct {
		name      string
		changes   []Change
		red, head []string
	}{
		{
			name:    "新しく足したテストは承認の時点で落ち、HEAD で通る",
			changes: []Change{{Commit: a1, Added: m("x", "TestA")}},
			red:     []string{"a1:x:TestA"},
			head:    []string{"a1:x:TestA"},
		},
		{
			name:    "承認し直して名前を変えたテストは、承認の時点では走らせず、HEAD では新しい名前だけを走らせる",
			changes: []Change{{Commit: a1, Added: m("x", "TestA")}, {Commit: a2, Added: m("x", "TestA2"), Removed: m("x", "TestA")}},
			red:     []string{"a1:x:TestA"},
			head:    []string{"a2:x:TestA2"},
		},
		{
			name:    "承認し直して消したテストは、HEAD で走らせない",
			changes: []Change{{Commit: a1, Added: m("x", "TestA", "x", "TestB")}, {Commit: a2, Removed: m("x", "TestB")}},
			red:     []string{"a1:x:TestA", "a1:x:TestB"},
			head:    []string{"a1:x:TestA"},
		},
		{
			name:    "ファイルの間で動かしたテストは、承認したコミットを変えない",
			changes: []Change{{Commit: a1, Added: m("x", "TestA")}, {Commit: a2, Added: m("x", "TestA"), Removed: m("x", "TestA")}},
			red:     []string{"a1:x:TestA"},
			head:    []string{"a1:x:TestA"},
		},
		{
			name:    "今の振る舞いを固めるテストは、承認の時点で走らせず、HEAD で通る",
			changes: []Change{{Commit: Commit{Hash: "p1", Approved: true, Pinned: true}, Added: m("x", "TestPin")}, {Commit: a2, Added: m("x", "TestB")}},
			red:     []string{"a2:x:TestB"},
			head:    []string{"p1:x:TestPin", "a2:x:TestB"},
		},
		{
			name:    "承認済みのテストを消していないパッケージに足したテストは、承認し直したコミットでも承認の時点で落ちる",
			changes: []Change{{Commit: a1, Added: m("x", "TestA")}, {Commit: a2, Added: m("x", "TestB", "y", "TestC"), Removed: m("y", "TestOld")}},
			red:     []string{"a1:x:TestA", "a2:x:TestB", "a2:y:TestC"},
			head:    []string{"a1:x:TestA", "a2:x:TestB", "a2:y:TestC"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			red, head := Plan(tt.changes)
			if got := flat(red); !reflect.DeepEqual(got, tt.red) {
				t.Errorf("red = %v, want %v", got, tt.red)
			}
			if got := flat(head); !reflect.DeepEqual(got, tt.head) {
				t.Errorf("head = %v, want %v", got, tt.head)
			}
		})
	}
}

func TestResults(t *testing.T) {
	out := `{"Action":"run","Test":"TestA"}
{"Action":"run","Test":"TestA/sub"}
{"Action":"fail","Test":"TestA/sub"}
{"Action":"fail","Test":"TestA"}
{"Action":"pass","Test":"TestB"}
{"Action":"skip","Test":"TestC"}
build output that is not JSON
{"Action":"fail"}
`
	want := map[string]string{"TestA": "fail", "TestB": "pass", "TestC": "skip"}
	if got := results(out); !reflect.DeepEqual(got, want) {
		t.Errorf("results = %v, want %v", got, want)
	}
}

func TestJudge(t *testing.T) {
	s := Suite{Commit: Commit{Hash: "a1"}, Tests: map[string][]string{"x": {"TestA", "TestB", "TestC"}}}
	res := map[string]string{"TestA": "fail", "TestB": "pass", "TestC": "skip"}
	names := func(ps []RunProblem) []string {
		var out []string
		for _, p := range ps {
			out = append(out, p.Test)
		}
		return out
	}
	// 承認の時点で問題にするのは、通ったテストだけ。落ちたものと走らなかったもの（ビルドできないなど）は、先に書いた証拠になる
	if got := names(judge(s, "x", res, false)); !reflect.DeepEqual(got, []string{"TestB"}) {
		t.Errorf("at approval: %v, want [TestB]", got)
	}
	// HEAD では、通っていないものをすべて問題にする。飛ばしたテストも通ったとはみなさない
	if got := names(judge(s, "x", res, true)); !reflect.DeepEqual(got, []string{"TestA", "TestC"}) {
		t.Errorf("at HEAD: %v, want [TestA TestC]", got)
	}
}
