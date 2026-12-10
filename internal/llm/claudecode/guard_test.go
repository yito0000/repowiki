package claudecode

import (
	"context"
	"errors"
	"testing"
)

// TestCompleteRefusesRealClaudeInTests は、go test ./... の中で本物の claude を起動しないことを確かめる。
// Command が空（既定の claude）でも、明示した claude でも、起動の前に止まる。
func TestCompleteRefusesRealClaudeInTests(t *testing.T) {
	if realClaudeInTests {
		t.Skip("ビルドタグ claudeprobe では本物の claude を許している")
	}
	for _, command := range []string{"", "claude", "/usr/local/bin/claude", `C:\tools\claude.exe`} {
		_, err := (&Client{Command: command}).Complete(context.Background(), request())
		if !errors.Is(err, errRealClaudeInTest) {
			t.Errorf("Command %q: got %v, want errRealClaudeInTest", command, err)
		}
	}
}
