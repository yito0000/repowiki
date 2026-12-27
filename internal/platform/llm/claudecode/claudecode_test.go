package claudecode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/platform/llm"
)

// 偽の claude：テストのバイナリを REPOWIKI_FAKE_CLAUDE を付けて起動すると、FAKE_MODE に従って stream-json を流す。
func TestMain(m *testing.M) {
	// 確認のテスト（probe_test.go）が置くフックと MCP サーバの代わり：起動されたことをファイルに残して終わる。
	if len(os.Args) == 3 && os.Args[1] == probeTouchArg {
		os.WriteFile(os.Args[2], nil, 0o644)
		os.Exit(0)
	}
	if os.Getenv("REPOWIKI_FAKE_CLAUDE") == "1" {
		os.Exit(fakeClaude())
	}
	os.Exit(m.Run())
}

// probeTouchArg は、テストのバイナリをフックや MCP サーバとして起動させるときの第一引数。
const probeTouchArg = "repowiki-probe-touch"

// fakeClaude は FAKE_MODE の出力を流す。
// 本物の claude で起こせる場面は、testdata/streams/ の記録（record_test.go の TestRecordStreams で作る）を replay で流す。
// claude の出力の形を手で書かない。手で書いた形は本物と食い違ってきた（unifiedWindows、本文中の credits_required、空の stderr）。
// 手で書いた行が残っている nostructured、ratelimit、credits、crash は、本物で起こせていない場面である。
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
	switch os.Getenv("FAKE_MODE") {
	case "ok":
		return replay("ok-subscription")
	case "nostructured":
		fmt.Println(`{"type":"result","subtype":"success","is_error":false,"result":"text","total_cost_usd":0.1}`)
	case "ratelimit":
		fmt.Println(`{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","utilization":1,"rateLimitType":"five_hour"}}`)
		fmt.Println(`{"type":"result","subtype":"error","is_error":true,"result":"rate limit reached","total_cost_usd":0.1}`)
	case "credits":
		fmt.Println(`{"type":"result","subtype":"error","is_error":true,"result":"rejected","errorCode":"credits_required","total_cost_usd":0.1}`)
	case "notloggedin":
		// ログインしていない claude（2.1.317）は、stderr に何も出さず、エラーの result を流して終了コード 1 で終わる
		return replay("not-logged-in")
	case "crash":
		fmt.Fprintln(os.Stderr, "boom")
		return 1
	}
	return 0
}

// replay は記録した stdout、stderr を流し、記録した終了コードを返す。
func replay(name string) int {
	base := filepath.Join(os.Getenv("FAKE_STREAMS"), name)
	stdout, err := os.ReadFile(base + ".jsonl")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	stderr, _ := os.ReadFile(base + ".stderr")
	exit, _ := os.ReadFile(base + ".exit")
	os.Stdout.Write(stdout)
	os.Stderr.Write(stderr)
	code, _ := strconv.Atoi(strings.TrimSpace(string(exit)))
	return code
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
	streams, err := filepath.Abs(filepath.Join("testdata", "streams"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_STREAMS", streams)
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
	// 記録（ok-subscription）では、成功した result の本文に credits_required の文字列が入っている。拒否として扱わない
	if len(resp.Blocks) != 1 || resp.Blocks[0].Evidence[0] != "p#Run" || !strings.Contains(resp.Blocks[0].Text, "credits_required") || resp.Cost <= 0 {
		t.Errorf("resp = %+v", resp)
	}
	// ログインでの使用率は unifiedWindows に上限の種類ごとに入る
	windows := map[string]bool{}
	for _, rl := range rls {
		if rl.HasUtilization && rl.Utilization >= 0 && !rl.ResetsAt.IsZero() {
			windows[rl.Type] = true
		}
	}
	if !windows["five_hour"] || !windows["seven_day"] {
		t.Errorf("rate limits = %+v, want the utilization of five_hour and seven_day", rls)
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
			resp, err := c.Complete(context.Background(), request())
			if !errors.Is(err, want) {
				t.Errorf("err = %v, want %v", err, want)
			}
			if resp.Cost != 0.1 {
				t.Errorf("cost = %v, want 0.1 that claude reported", resp.Cost)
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
	if slices.Contains(args, "--safe-mode") {
		t.Errorf("--user-settings must not add --safe-mode: %v", args)
	}
}

// TestComplete_NotLoggedIn は、stderr が空で終了した場合に、エラーの result の本文が失敗の理由に入ることを確かめる。
func TestComplete_NotLoggedIn(t *testing.T) {
	c, _ := fake(t, "notloggedin")
	_, err := c.Complete(context.Background(), request())
	if err == nil || !strings.Contains(err.Error(), "Not logged in") {
		t.Errorf("err = %v, want the reason from the result", err)
	}
	if errors.Is(err, llm.ErrRateLimited) || errors.Is(err, llm.ErrCreditsRequired) {
		t.Errorf("err = %v, must not be a rate limit or credits error", err)
	}
	if !errors.Is(err, llm.ErrAuth) {
		t.Errorf("err = %v, want ErrAuth", err)
	}
}

func TestIsAuthFailure(t *testing.T) {
	for s, want := range map[string]bool{
		"Failed to authenticate: OAuth session expired and could not be refreshed": true,
		"Not logged in · Please run /login":                                        true,
		"Invalid API key · Fix external API key":                                   true,
		"rate limit reached":                                                       false,
		"the authentication module validates tokens":                               false,
	} {
		if got := isAuthFailure(s); got != want {
			t.Errorf("%q: got %v, want %v", s, got, want)
		}
	}
}

// TestArgs_SafeMode は、既定の起動で --safe-mode を付けることを確かめる。
// --setting-sources から user を外すだけでは、作業ディレクトリの祖先の CLAUDE.md が読まれる（probe_test.go で確かめた）。
func TestArgs_SafeMode(t *testing.T) {
	args := (&Client{}).Args(request())
	if !slices.Contains(args, "--safe-mode") {
		t.Errorf("args = %v", args)
	}
}

// TestReadStream_CreditsRequiredInText は、要約の本文に credits_required という文字列が出ても拒否とみなさないことを確かめる。
// repowiki 自身を要約したとき、internal/platform/llm の要約の本文にこの文字列が出て、使用率 32% で止まった（7.1）。
// TestReadStream_UnifiedWindows は、ログインでの rate_limit_event（Claude Code 2.1.317 で記録した形）から、
// 上限の種類ごとの使用率を取り出せることと、1 を超える使用率をそのまま扱うことを確かめる。
func TestReadStream_UnifiedWindows(t *testing.T) {
	lines := strings.Join([]string{
		`{"type":"rate_limit_event","rate_limit_info":{"status":"allowed","resetsAt":1794245400,"rateLimitType":"five_hour","overageStatus":"rejected","overageDisabledReason":"org_level_disabled","isUsingOverage":false,"unifiedWindows":{"five_hour":{"utilization":0.14,"resetsAt":1794245400,"status":"allowed"},"seven_day":{"utilization":0.02,"resetsAt":1794780000,"status":"allowed"}}}}`,
		`{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","rateLimitType":"five_hour","unifiedWindows":{"five_hour":{"utilization":1.02,"resetsAt":1794245400,"status":"rejected"}}}}`,
		`{"type":"result","subtype":"success","is_error":false,"structured_output":{"blocks":[]},"total_cost_usd":0.01}`,
	}, "\n")
	var got []llm.RateLimit
	res, err := ReadStream(strings.NewReader(lines), func(rl llm.RateLimit) { got = append(got, rl) })
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		typ    string
		u      float64
		status string
		reset  int64
	}{
		{"five_hour", 0.14, "allowed", 1794245400},
		{"seven_day", 0.02, "allowed", 1794780000},
		{"five_hour", 1.02, "rejected", 1794245400},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d events: %+v", len(got), got)
	}
	for i, w := range want {
		g := got[i]
		if g.Type != w.typ || !g.HasUtilization || g.Utilization != w.u || g.Status != w.status || g.ResetsAt.Unix() != w.reset {
			t.Errorf("event %d = %+v, want %+v", i, g, w)
		}
	}
	if !res.rateLimited {
		t.Error("a rejected window must be reported as rate limited")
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
