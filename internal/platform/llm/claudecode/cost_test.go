package claudecode

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// TestComplete_CostOfFailure は、claude が費用を報告した後に失敗したとき、エラーと一緒に費用も返すことを確かめる（Issue #44）。
// 記録した成功の出力（ok-subscription）を流し、終了コードだけを 1 に変える。
func TestComplete_CostOfFailure(t *testing.T) {
	stream, err := os.ReadFile(filepath.Join("testdata", "streams", "ok-subscription.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	c, _ := fake(t, "ok")
	dir := t.TempDir()
	for name, data := range map[string][]byte{"ok-subscription.jsonl": stream, "ok-subscription.exit": []byte("1")} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("FAKE_STREAMS", dir)
	resp, err := c.Complete(context.Background(), request())
	if err == nil {
		t.Fatal("終了コード 1 の claude は失敗として扱う")
	}
	if resp.Cost <= 0 {
		t.Errorf("cost = %v, want the cost that claude reported before it failed", resp.Cost)
	}
}
