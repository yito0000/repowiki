// Package claudecode は Claude Code の非対話モード（claude -p）を子プロセスとして呼ぶ llm.Client を実装する。
//
// 子プロセスは呼び出しごとに作る空の一時ディレクトリで動かし、組み込みのツール、MCP サーバ、
// 作業ディレクトリの設定を使わせない。既定では --safe-mode を付け、利用者の ~/.claude の設定も、
// 作業ディレクトリの祖先に置かれた CLAUDE.md も読み込ませない（--setting-sources だけでは祖先の CLAUDE.md が読まれる）。
// 認証情報は読まず、環境変数をそのまま子プロセスに引き継ぐ。
package claudecode

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/yito0000/repowiki/internal/platform/llm"
)

// Client は claude -p を呼ぶ。
type Client struct {
	// Command は実行するコマンド。空なら "claude"。
	Command string
	// PrefixArgs は Command の直後に置く引数（テストで偽の claude を動かすのに使う）。
	PrefixArgs []string
	// Env は子プロセスの環境。nil なら repowiki の環境をそのまま引き継ぐ。
	Env []string
	// UserSettings は利用者の ~/.claude の設定を読み込ませることを示す。
	UserSettings bool
	// OnRateLimit は rate_limit_event を受け取るたびに呼ばれる。
	OnRateLimit func(llm.RateLimit)
}

// Args は claude に渡す引数を返す。プロンプトは標準入力で渡す。
func (c *Client) Args(r llm.Request) []string {
	sources := "project,local"
	if c.UserSettings {
		sources = "user,project,local"
	}
	args := append([]string(nil), c.PrefixArgs...)
	args = append(args,
		"-p",
		"--model", r.Model,
		"--output-format", "stream-json",
		"--verbose",
		"--json-schema", string(llm.Schema(r)),
		"--tools", "",
		"--strict-mcp-config",
		"--setting-sources", sources,
	)
	if !c.UserSettings {
		args = append(args, "--safe-mode")
	}
	if r.Budget > 0 {
		args = append(args, "--max-budget-usd", strconv.FormatFloat(r.Budget, 'f', -1, 64))
	}
	return args
}

// realClaudeInTests は、go test の中で本物の claude を起動してよいかを表す。
// 本物の claude は費用がかかり認証も要るので、go test ./... では起動させない。
// true にするのは、ビルドタグ claudeprobe を付けた probe_test.go だけである。
var realClaudeInTests = false

// errRealClaudeInTest は、go test の中で本物の claude を起動しようとしたときに返す。
var errRealClaudeInTest = errors.New("claudecode: go test の中で本物の claude を起動しようとした。" +
	"偽の claude を Command に指定するか、ビルドタグ claudeprobe のテストにする")

// runningUnderGoTest は、このプロセスが go test の作ったテストバイナリかを返す。
func runningUnderGoTest() bool {
	return strings.HasSuffix(strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe"), ".test")
}

// isRealClaude は、name が本物の claude を指すかを返す。
// filepath.Base は Linux で \ を区切りとして扱わないので、どの OS でも / と \ の両方で区切る。
func isRealClaude(name string) bool {
	base := name[strings.LastIndexAny(name, `/\`)+1:]
	return strings.TrimSuffix(base, ".exe") == "claude"
}

func (c *Client) Complete(ctx context.Context, r llm.Request) (llm.Response, error) {
	if r.Model == "" {
		return llm.Response{}, errors.New("claudecode: model must be specified")
	}
	name := c.Command
	if name == "" {
		name = "claude"
	}
	if !realClaudeInTests && isRealClaude(name) && runningUnderGoTest() {
		return llm.Response{}, errRealClaudeInTest
	}
	dir, err := os.MkdirTemp("", "repowiki-claude-")
	if err != nil {
		return llm.Response{}, err
	}
	defer os.RemoveAll(dir)

	cmd := exec.CommandContext(ctx, name, c.Args(r)...)
	cmd.Dir = dir
	cmd.Env = c.Env
	cmd.Stdin = strings.NewReader(r.Prompt)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return llm.Response{}, err
	}
	if err := cmd.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return llm.Response{}, fmt.Errorf("claudecode: %w (Claude Code is required unless --no-llm is given)", err)
		}
		return llm.Response{}, err
	}
	res, perr := ReadStream(stdout, c.OnRateLimit)
	io.Copy(io.Discard, stdout)
	werr := cmd.Wait()
	if perr != nil {
		return llm.Response{}, perr
	}
	if res.creditsRequired {
		return llm.Response{}, llm.ErrCreditsRequired
	}
	if res.rateLimited {
		return llm.Response{}, llm.ErrRateLimited
	}
	if werr != nil {
		msg := strings.TrimSpace(stderr.String())
		// 認証の失敗（Not logged in）などでは stderr が空で、理由はエラーの result の本文にだけ出る
		if msg == "" && res.isError {
			msg = res.errorText
		}
		if isRateLimit(msg) {
			return llm.Response{}, llm.ErrRateLimited
		}
		if isAuthFailure(msg) {
			return llm.Response{}, fmt.Errorf("%w: %s", llm.ErrAuth, msg)
		}
		return llm.Response{}, fmt.Errorf("claude exited: %v: %s", werr, msg)
	}
	if !res.hasResult {
		return llm.Response{}, fmt.Errorf("%w: no result message", llm.ErrInvalidResponse)
	}
	if res.isError {
		if isRateLimit(res.errorText) {
			return llm.Response{}, llm.ErrRateLimited
		}
		if isAuthFailure(res.errorText) {
			return llm.Response{}, fmt.Errorf("%w: %s", llm.ErrAuth, res.errorText)
		}
		return llm.Response{}, fmt.Errorf("claude returned an error: %s", res.errorText)
	}
	if len(res.structured) == 0 || string(res.structured) == "null" {
		return llm.Response{Cost: res.cost}, fmt.Errorf("%w: no structured output", llm.ErrInvalidResponse)
	}
	if len(r.Schema) > 0 {
		return llm.Response{Raw: res.structured, Cost: res.cost}, nil
	}
	var out struct {
		Blocks []llm.Block `json:"blocks"`
	}
	if err := json.Unmarshal(res.structured, &out); err != nil {
		return llm.Response{Cost: res.cost}, fmt.Errorf("%w: %v", llm.ErrInvalidResponse, err)
	}
	return llm.Response{Blocks: out.Blocks, Cost: res.cost}, nil
}

// streamResult は stream-json の行の列から読み取った結果。
type streamResult struct {
	hasResult       bool
	isError         bool
	errorText       string
	structured      json.RawMessage
	cost            float64
	rateLimited     bool
	creditsRequired bool
}

// ReadStream は stream-json の行を読み、rate_limit_event を onRateLimit に渡し、最後の result を返す。
func ReadStream(r io.Reader, onRateLimit func(llm.RateLimit)) (streamResult, error) {
	var res streamResult
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var msg struct {
			Type       string          `json:"type"`
			ErrorCode  string          `json:"errorCode"`
			Subtype    string          `json:"subtype"`
			IsError    bool            `json:"is_error"`
			Result     string          `json:"result"`
			Structured json.RawMessage `json:"structured_output"`
			Cost       float64         `json:"total_cost_usd"`
			Info       *rateLimitInfo  `json:"rate_limit_info"`
		}
		if err := json.Unmarshal(line, &msg); err != nil {
			continue // JSON でない行は読み飛ばす
		}
		// credits_required の拒否は、エラーの result と rate_limit_event からだけ読む。
		// assistant の行や成功した result の本文には、要約したソースの文字列がそのまま入りうる。
		if (msg.Type == "rate_limit_event" && bytes.Contains(line, []byte("credits_required"))) ||
			(msg.Type == "result" && msg.IsError && (msg.ErrorCode == "credits_required" || strings.Contains(msg.Result, "credits_required"))) {
			res.creditsRequired = true
		}
		switch msg.Type {
		case "rate_limit_event":
			if msg.Info == nil {
				continue
			}
			if msg.Info.Status == "rejected" {
				res.rateLimited = true
			}
			for _, rl := range msg.Info.toRateLimits() {
				if rl.Status == "rejected" {
					res.rateLimited = true
				}
				if onRateLimit != nil {
					onRateLimit(rl)
				}
			}
		case "result":
			res.hasResult = true
			res.isError = msg.IsError
			res.errorText = msg.Result
			if msg.IsError && res.errorText == "" {
				res.errorText = msg.Subtype
			}
			res.structured = msg.Structured
			res.cost = msg.Cost
		}
	}
	return res, sc.Err()
}

// rateLimitInfo は rate_limit_event の rate_limit_info。
// サブスクリプションのログインでは、上限の種類（five_hour、seven_day）ごとの使用率が unifiedWindows に入り、
// 直下には utilization がない（Claude Code 2.1.317 で確かめた）。使用率の単位は 0〜1。
type rateLimitInfo struct {
	Status         string                     `json:"status"`
	Utilization    *float64                   `json:"utilization"`
	ResetsAt       int64                      `json:"resetsAt"`
	RateLimitType  string                     `json:"rateLimitType"`
	UnifiedWindows map[string]rateLimitWindow `json:"unifiedWindows"`
}

type rateLimitWindow struct {
	Status      string   `json:"status"`
	Utilization *float64 `json:"utilization"`
	ResetsAt    int64    `json:"resetsAt"`
}

// toRateLimits は上限の種類ごとの状態を、種類の名前の順に返す。
// unifiedWindows がなければ、直下の値を一つの状態として返す。
func (i *rateLimitInfo) toRateLimits() []llm.RateLimit {
	if len(i.UnifiedWindows) == 0 {
		return []llm.RateLimit{toRateLimit(i.RateLimitType, i.Status, i.Utilization, i.ResetsAt)}
	}
	names := make([]string, 0, len(i.UnifiedWindows))
	for name := range i.UnifiedWindows {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]llm.RateLimit, 0, len(names))
	for _, name := range names {
		w := i.UnifiedWindows[name]
		out = append(out, toRateLimit(name, w.Status, w.Utilization, w.ResetsAt))
	}
	return out
}

func toRateLimit(typ, status string, utilization *float64, resetsAt int64) llm.RateLimit {
	rl := llm.RateLimit{Status: status, Type: typ}
	if utilization != nil {
		rl.Utilization, rl.HasUtilization = *utilization, true
	}
	if resetsAt > 0 {
		rl.ResetsAt = time.Unix(resetsAt, 0).UTC()
	}
	return rl
}

// isAuthFailure は、claude の失敗の理由が認証の失敗かを返す。
// 確かめた文言は「Failed to authenticate: OAuth session expired and could not be refreshed」と「Not logged in」（2.1.317）。
func isAuthFailure(s string) bool {
	s = strings.ToLower(s)
	for _, w := range []string{"failed to authenticate", "not logged in", "invalid api key", "oauth token has expired", "oauth session expired", "authentication_error", "please run /login"} {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

func isRateLimit(s string) bool {
	s = strings.ToLower(s)
	return strings.Contains(s, "rate limit") || strings.Contains(s, "rate_limit") || strings.Contains(s, "429")
}
