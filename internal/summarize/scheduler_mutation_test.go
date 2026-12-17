package summarize

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestFuzzCatchesBrokenRunner は、summarize.go を壊した版で FuzzRunnerStopAndResume の種の場面を動かし、
// 壊し方ごとに決めた約束（P1、P2、P3）で落ちることを確かめる。検証が失敗しうることの確認である。
// 壊す箇所が summarize.go から消えたら、このテストが落ちる。実行器を変えたら、壊し方を今のコードに合わせて直す。
func TestFuzzCatchesBrokenRunner(t *testing.T) {
	if testing.Short() {
		t.Skip("壊した版ごとに go test を起動するので -short では飛ばす")
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go が PATH にない")
	}
	src, err := os.ReadFile("summarize.go")
	if err != nil {
		t.Fatal(err)
	}
	orig := strings.ReplaceAll(string(src), "\r\n", "\n")

	mutants := []struct {
		name, old, new string
		want           string // 落ちるべき約束のメッセージの頭。空なら落ちないこと（等価な変更）を確かめる
	}{
		{"stop check ignores monitor",
			"if r.opts.Monitor.Stopped() || ctx.Err() != nil {", "if ctx.Err() != nil {", "P2:"},
		{"no wait for inputs",
			"\t\t\tfor _, d := range t.deps {\n\t\t\t\t<-d.done\n\t\t\t}\n", "", "P3:"},
		{"result not stored",
			"if err := r.store(t, resp); err != nil {", "if err := error(nil); err != nil {", "P1:"},
		// 入力が飛ばされるときは監視役も止まっていて、直後の停止の検査が同じ働きをする
		{"skipped input continues",
			"if d.skipped {\n\t\t\tt.skipped = true\n\t\t\treturn\n\t\t}", "if d.skipped {\n\t\t\tcontinue\n\t\t}", ""},
	}
	for _, m := range mutants {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()
			if n := strings.Count(orig, m.old); n != 1 {
				t.Fatalf("壊す箇所が summarize.go に %d 回ある（1 回のはず）。実行器に合わせて壊し方を直す:\n%s", n, m.old)
			}
			dir := t.TempDir()
			broken := filepath.Join(dir, "summarize.go")
			if err := os.WriteFile(broken, []byte(strings.Replace(orig, m.old, m.new, 1)), 0o644); err != nil {
				t.Fatal(err)
			}
			abs, err := filepath.Abs("summarize.go")
			if err != nil {
				t.Fatal(err)
			}
			overlay, _ := json.Marshal(map[string]any{"Replace": map[string]string{abs: broken}})
			overlayPath := filepath.Join(dir, "overlay.json")
			if err := os.WriteFile(overlayPath, overlay, 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(goBin, "test", "-overlay", overlayPath, "-count=1", "-run", "^FuzzRunnerStopAndResume$", ".")
			out, err := cmd.CombinedOutput()
			switch {
			case m.want == "" && err != nil:
				t.Fatalf("等価なはずの変更で落ちた。変更が等価でなくなったので、fuzz が捕まえる約束を見直す:\n%s", out)
			case m.want != "" && err == nil:
				t.Fatalf("壊した版で fuzz の種が通った（%s で落ちるはず）", m.want)
			case m.want != "" && !strings.Contains(string(out), m.want):
				t.Fatalf("壊した版が %s 以外で落ちた:\n%s", m.want, out)
			}
		})
	}
}
