package claudecode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/llm"
)

// 偽の claude：テストのバイナリを REPOWIKI_FAKE_CLAUDE を付けて起動すると、FAKE_MODE に従って stream-json を流す。
func TestMain(m *testing.M) {
	if os.Getenv("REPOWIKI_FAKE_CLAUDE") == "1" {
		os.Exit(fakeClaude())
	}
	os.Exit(m.Run())
}

func fakeClaude() int {
	prompt, _ := readAll(os.Stdin)
	wd, _ := os.Getwd()
	entries, _ := os.ReadDir(wd)
	if log := os.Getenv("FAKE_LOG"); log != "" {
		rec, _ := json.Marshal(map[string]any{
			"args": os.Args[1:], "wd": wd, "entries": len(entries), "prompt": prompt,
			"apiKey": os.Getenv("ANTHROPIC_API_KEY"),
		})
		os.WriteFile(log, rec, 0o644)
	}
	blocks := `{"blocks":[{"kind":"paragraph","section":"overview","text":"runs","basis":"judgment","evidence":["p#Run"]}]}`
	switch os.Getenv("FAKE_MODE") {
	case "ok":
		fmt.Println(`{"type":"system","subtype":"init"}`)
		fmt.Println(`{"type":"rate_limit_event","rate_limit_info":{"status":"allowed","utilization":0.42,"resetsAt":1800000000,"rateLimitType":"five_hour"}}`)
		fmt.Println(`{"type":"result","subtype":"success","is_error":false,"structured_output":` + blocks + `,"total_cost_usd":0.25}`)
	case "nostructured":
		fmt.Println(`{"type":"result","subtype":"success","is_error":false,"result":"text","total_cost_usd":0.1}`)
	case "ratelimit":
		fmt.Println(`{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","utilization":1,"rateLimitType":"five_hour"}}`)
		fmt.Println(`{"type":"result","subtype":"error","is_error":true,"result":"rate limit reached"}`)
	case "credits":
		fmt.Println(`{"type":"result","subtype":"error","is_error":true,"result":"rejected","errorCode":"credits_required"}`)
	case "crash":
		fmt.Fprintln(os.Stderr, "boom")
		return 1
	}
	return 0
}

func readAll(f *os.File) (string, error) {
	var sb strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := f.Read(buf)
		sb.Write(buf[:n])
		if err != nil {
			return sb.String(), nil
		}
	}
}

func fake(t *testing.T, mode string) (*Client, string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "log.json")
	t.Setenv("REPOWIKI_FAKE_CLAUDE", "1")
	t.Setenv("FAKE_MODE", mode)
	t.Setenv("FAKE_LOG", log)
	return &Client{Command: exe}, log
}

func request() llm.Request {
	return llm.Request{Stage: llm.StageSummary, Model: "claude-sonnet-5-5", Prompt: "summarize", Sections: []string{"overview"}, Allowed: []string{"p#Run"}, Budget: 1.5}
}

func TestComplete_OK(t *testing.T) {
	c, log := fake(t, "ok")
	var rls []llm.RateLimit
	c.OnRateLimit = func(rl llm.RateLimit) { rls = append(rls, rl) }
	resp, err := c.Complete(context.Background(), request())
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Blocks) != 1 || resp.Blocks[0].Evidence[0] != "p#Run" || resp.Cost != 0.25 {
		t.Errorf("resp = %+v", resp)
	}
	if len(rls) != 1 || rls[0].Utilization != 0.42 || !rls[0].HasUtilization || rls[0].ResetsAt.Unix() != 1800000000 {
		t.Errorf("rate limits = %+v", rls)
	}
	var rec struct {
		Args    []string
		WD      string
		Entries int
		Prompt  string
	}
	data, _ := os.ReadFile(log)
	json.Unmarshal(data, &rec)
	for _, want := range [][]string{{"--model", "claude-sonnet-5-5"}, {"--output-format", "stream-json"}, {"--tools", ""}, {"--setting-sources", "project,local"}, {"--max-budget-usd", "1.5"}} {
		i := slices.Index(rec.Args, want[0])
		if i < 0 || i+1 >= len(rec.Args) || rec.Args[i+1] != want[1] {
			t.Errorf("args lack %v: %v", want, rec.Args)
		}
	}
	if !slices.Contains(rec.Args, "--strict-mcp-config") || !slices.Contains(rec.Args, "-p") {
		t.Errorf("args = %v", rec.Args)
	}
	cwd, _ := os.Getwd()
	if rec.WD == cwd || rec.Entries != 0 || rec.Prompt != "summarize" {
		t.Errorf("child must run in an empty temporary directory: %+v", rec)
	}
	if _, err := os.Stat(rec.WD); !os.IsNotExist(err) {
		t.Error("the temporary directory must be removed")
	}
}

func TestComplete_Failures(t *testing.T) {
	cases := map[string]error{
		"nostructured": llm.ErrInvalidResponse,
		"ratelimit":    llm.ErrRateLimited,
		"credits":      llm.ErrCreditsRequired,
	}
	for mode, want := range cases {
		t.Run(mode, func(t *testing.T) {
			c, _ := fake(t, mode)
			if _, err := c.Complete(context.Background(), request()); !errors.Is(err, want) {
				t.Errorf("err = %v, want %v", err, want)
			}
		})
	}
	c, _ := fake(t, "crash")
	if _, err := c.Complete(context.Background(), request()); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("crash: err = %v", err)
	}
}

// TestComplete_RetryCount は偽の claude が失敗を返し続けるとき、再試行を含めて三回で止まることを確かめる。
func TestComplete_RetryCount(t *testing.T) {
	c, log := fake(t, "nostructured")
	calls := 0
	counting := &llm.Fake{Func: func(ctx context.Context, r llm.Request) (llm.Response, error) {
		calls++
		os.Remove(log)
		return c.Complete(ctx, r)
	}}
	_, err := (&llm.Retrying{Client: counting, Retries: 2}).Complete(context.Background(), request())
	if !errors.Is(err, llm.ErrInvalidResponse) || calls != 3 {
		t.Errorf("calls = %d, err = %v", calls, err)
	}
}

func TestArgs_UserSettings(t *testing.T) {
	c := &Client{UserSettings: true}
	args := c.Args(request())
	i := slices.Index(args, "--setting-sources")
	if args[i+1] != "user,project,local" {
		t.Errorf("args = %v", args)
	}
}

// TestComplete_Credentials は認証の環境変数がそのまま子プロセスに渡り、HOME の下が読み書きされないことを確かめる。
func TestComplete_Credentials(t *testing.T) {
	home := t.TempDir()
	cred := filepath.Join(home, ".claude", ".credentials.json")
	os.MkdirAll(filepath.Dir(cred), 0o755)
	os.WriteFile(cred, []byte(`{"token":"secret"}`), 0o600)
	before, _ := os.Stat(cred)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("ANTHROPIC_API_KEY", "sk-test")
	c, log := fake(t, "ok")
	if _, err := c.Complete(context.Background(), request()); err != nil {
		t.Fatal(err)
	}
	var rec struct{ APIKey string }
	data, _ := os.ReadFile(log)
	json.Unmarshal(data, &rec)
	if rec.APIKey != "sk-test" {
		t.Errorf("api key must be passed through, got %q", rec.APIKey)
	}
	if strings.Contains(strings.Join(c.Args(request()), " "), "sk-test") {
		t.Error("credentials must not appear in the arguments")
	}
	after, _ := os.Stat(cred)
	if !after.ModTime().Equal(before.ModTime()) {
		t.Error("credentials file must not be touched")
	}
	entries, _ := os.ReadDir(home)
	if len(entries) != 1 {
		t.Errorf("nothing must be written under HOME: %v", entries)
	}
}
