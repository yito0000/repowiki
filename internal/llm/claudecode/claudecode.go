// Package claudecode は Claude Code の非対話モード（claude -p）を子プロセスとして呼ぶ llm.Client を実装する。
//
// 子プロセスは呼び出しごとに作る空の一時ディレクトリで動かし、組み込みのツール、MCP サーバ、
// 作業ディレクトリの設定を使わせない。既定では利用者の ~/.claude の設定も読み込ませない。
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
	"strconv"
	"strings"
	"time"

	"github.com/yito0000/repowiki/internal/llm"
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
	if r.Budget > 0 {
		args = append(args, "--max-budget-usd", strconv.FormatFloat(r.Budget, 'f', -1, 64))
	}
	return args
}

func (c *Client) Complete(ctx context.Context, r llm.Request) (llm.Response, error) {
	if r.Model == "" {
		return llm.Response{}, errors.New("claudecode: model must be specified")
	}
	dir, err := os.MkdirTemp("", "repowiki-claude-")
	if err != nil {
		return llm.Response{}, err
	}
	defer os.RemoveAll(dir)

	name := c.Command
	if name == "" {
		name = "claude"
	}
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
		if isRateLimit(msg) {
			return llm.Response{}, llm.ErrRateLimited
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
		if bytes.Contains(line, []byte("credits_required")) {
			res.creditsRequired = true
		}
		var msg struct {
			Type       string          `json:"type"`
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
		switch msg.Type {
		case "rate_limit_event":
			if msg.Info == nil {
				continue
			}
			rl := msg.Info.toRateLimit()
			if rl.Status == "rejected" {
				res.rateLimited = true
			}
			if onRateLimit != nil {
				onRateLimit(rl)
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

type rateLimitInfo struct {
	Status        string   `json:"status"`
	Utilization   *float64 `json:"utilization"`
	ResetsAt      int64    `json:"resetsAt"`
	RateLimitType string   `json:"rateLimitType"`
}

func (i *rateLimitInfo) toRateLimit() llm.RateLimit {
	rl := llm.RateLimit{Status: i.Status, Type: i.RateLimitType}
	if i.Utilization != nil {
		u := *i.Utilization
		// 単位は確かめていないので、1 を超える値は百分率とみなす
		if u > 1 {
			u /= 100
		}
		rl.Utilization, rl.HasUtilization = u, true
	}
	if i.ResetsAt > 0 {
		rl.ResetsAt = time.Unix(i.ResetsAt, 0).UTC()
	}
	return rl
}

func isRateLimit(s string) bool {
	s = strings.ToLower(s)
	return strings.Contains(s, "rate limit") || strings.Contains(s, "rate_limit") || strings.Contains(s, "429")
}
