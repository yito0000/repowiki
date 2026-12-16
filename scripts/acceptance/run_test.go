package main

import (
	"reflect"
	"testing"
)

func TestAddedTests(t *testing.T) {
	patch := `diff --git a/x/x_test.go b/x/x_test.go
--- a/x/x_test.go
+++ b/x/x_test.go
@@ -1,3 +1,9 @@
 func TestOld(t *testing.T) {}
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
	want := map[string][]string{"x": {"TestNew"}, ".": {"TestRoot"}}
	if got := addedTests(patch); !reflect.DeepEqual(got, want) {
		t.Errorf("addedTests = %v, want %v", got, want)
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
