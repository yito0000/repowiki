package main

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
	"strings"
	"sync"
	"time"

	"github.com/yito0000/repowiki/internal/platform/llm"
	"github.com/yito0000/repowiki/internal/platform/llm/claudecode"
)

// teeCommand は、このプログラムを claude の中継として起動するときの隠しコマンド。
// claudecode.Client は使用量と応答したモデルを返さないので、間に入って出力をファイルにも書く。
const teeCommand = "claude-tee"

// runTee は、引数をそのまま claude に渡し、標準出力を file にも書く。
func runTee(file string, args []string) int {
	f, err := os.Create(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer f.Close()
	cmd := exec.Command("claude", args...)
	cmd.Stdin, cmd.Stderr = os.Stdin, os.Stderr
	cmd.Stdout = io.MultiWriter(os.Stdout, f)
	err = cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// Usage はトークン数。results.jsonl の名前は、レポートが読む名前に合わせる。
type Usage struct {
	Input      int `json:"input_tokens"`
	Output     int `json:"output_tokens"`
	CacheRead  int `json:"cache_read_input_tokens"`
	CacheWrite int `json:"cache_creation_input_tokens"`
	// CacheWrite1h は CacheWrite のうち、1 時間のキャッシュに書いた分。
	CacheWrite1h int `json:"cache_creation_1h_input_tokens"`
}

func (u *Usage) add(v Usage) {
	u.Input += v.Input
	u.Output += v.Output
	u.CacheRead += v.CacheRead
	u.CacheWrite += v.CacheWrite
	u.CacheWrite1h += v.CacheWrite1h
}

// Attempt は claude を一回起動した記録。
type Attempt struct {
	Model      string  `json:"model"`
	StopReason string  `json:"stop_reason"`
	Usage      Usage   `json:"usage"`
	Seconds    float64 `json:"seconds"`
	// ReportedCost は Claude Code が計算した費用（USD）。
	ReportedCost float64 `json:"reported_cost_usd"`
	// RawBlocks は、応答を検査する前のブロックの数。
	RawBlocks int    `json:"raw_blocks,omitempty"`
	Error     string `json:"error,omitempty"`
}

var (
	errModelMismatch = errors.New("served model differs from the requested one")
	errAPIKey        = errors.New("claude is not using the subscription login")
	errOverage       = errors.New("claude is using paid overage")
)

// parseStream は、控えた stream-json から、応答したモデル、使用量、終わった理由を読む。
func parseStream(r io.Reader) (Attempt, error) {
	var a Attempt
	var problem error
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var m struct {
			Type         string `json:"type"`
			Subtype      string `json:"subtype"`
			APIKeySource string `json:"apiKeySource"`
			Message      struct {
				Model string `json:"model"`
			} `json:"message"`
			Info struct {
				Overage bool `json:"isUsingOverage"`
			} `json:"rate_limit_info"`
			StopReason string  `json:"stop_reason"`
			Cost       float64 `json:"total_cost_usd"`
			DurationMS float64 `json:"duration_ms"`
			ModelUsage map[string]struct {
				Input   int `json:"inputTokens"`
				Output  int `json:"outputTokens"`
				Read    int `json:"cacheReadInputTokens"`
				Write   int `json:"cacheCreationInputTokens"`
				Write1h int `json:"cacheCreationEphemeral1hInputTokens"`
			} `json:"modelUsage"`
			Structured struct {
				Blocks []json.RawMessage `json:"blocks"`
			} `json:"structured_output"`
		}
		if json.Unmarshal(bytes.TrimSpace(sc.Bytes()), &m) != nil {
			continue
		}
		switch {
		case m.Type == "system" && m.Subtype == "init" && m.APIKeySource != "" && m.APIKeySource != "none":
			problem = errAPIKey
		case m.Type == "rate_limit_event" && m.Info.Overage:
			problem = errOverage
		case m.Type == "assistant" && m.Message.Model != "" && m.Message.Model != "<synthetic>":
			if a.Model != "" && a.Model != m.Message.Model {
				problem = fmt.Errorf("%w: both %s and %s answered", errModelMismatch, a.Model, m.Message.Model)
			}
			a.Model = m.Message.Model
		case m.Type == "result":
			a.StopReason, a.ReportedCost, a.Seconds = m.StopReason, m.Cost, m.DurationMS/1000
			a.RawBlocks = len(m.Structured.Blocks)
			for _, u := range m.ModelUsage {
				a.Usage.add(Usage{Input: u.Input, Output: u.Output, CacheRead: u.Read, CacheWrite: u.Write, CacheWrite1h: u.Write1h})
			}
		}
	}
	if err := sc.Err(); err != nil {
		return a, err
	}
	return a, problem
}

// Caller は、本番と同じ再試行を挟んで claude を呼び、起動ごとの記録を残す。
type Caller struct {
	// Self はこのプログラムの実行ファイル。
	Self    string
	Env     []string
	Monitor *llm.UsageMonitor
	mu      sync.Mutex
	fatal   error
}

// Fatal は、評価の全体を止めるべき誤り（別のモデルの応答、従量課金）を返す。
func (c *Caller) Fatal() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.fatal
}

// Complete は r を送る。失敗しても、それまでの起動の記録を返す。
func (c *Caller) Complete(ctx context.Context, r llm.Request) (llm.Response, []Attempt, error) {
	dir, err := os.MkdirTemp("", "filesummary-call-")
	if err != nil {
		return llm.Response{}, nil, err
	}
	defer os.RemoveAll(dir)
	var attempts []Attempt
	one := &llm.Fake{Func: func(ctx context.Context, r llm.Request) (llm.Response, error) {
		if err := c.Fatal(); err != nil {
			return llm.Response{}, fmt.Errorf("%w: %w", llm.ErrCreditsRequired, err)
		}
		file := filepath.Join(dir, fmt.Sprintf("%d.jsonl", len(attempts)))
		client := &claudecode.Client{Command: c.Self, PrefixArgs: []string{teeCommand, file}, Env: c.Env, OnRateLimit: c.Monitor.Observe}
		resp, cerr := client.Complete(ctx, r)
		var a Attempt
		f, perr := os.Open(file)
		if perr == nil {
			a, perr = parseStream(f)
			f.Close()
		}
		if perr == nil && a.Model != "" && a.Model != r.Model {
			perr = fmt.Errorf("%w: asked for %s, got %s", errModelMismatch, r.Model, a.Model)
		}
		if perr == nil && cerr == nil && (a.Model == "" || a.Usage.Output == 0 || a.Seconds == 0) {
			perr = errors.New("the stream has no model, usage, or duration")
		}
		if cerr != nil {
			a.Error = cerr.Error()
		} else if perr != nil {
			a.Error = perr.Error()
		}
		attempts = append(attempts, a)
		if perr != nil && cerr == nil || errors.Is(perr, errModelMismatch) || errors.Is(perr, errAPIKey) || errors.Is(perr, errOverage) {
			c.mu.Lock()
			c.fatal = perr
			c.mu.Unlock()
			// 再試行しない誤りとして返す
			return llm.Response{}, fmt.Errorf("%w: %w", llm.ErrCreditsRequired, perr)
		}
		return resp, cerr
	}}
	// 再試行の設定は internal/pipeline の llmOptions と同じにする
	retrying := &llm.Retrying{Client: one, Retries: 2, Backoff: 30 * time.Second, MaxWait: 15 * time.Minute, OnAuthFailure: c.Monitor.StopForAuth}
	resp, err := retrying.Complete(ctx, r)
	return resp, attempts, err
}

func totalUsage(as []Attempt) Usage {
	var u Usage
	for _, a := range as {
		u.add(a.Usage)
	}
	return u
}

// childEnv は子プロセスの環境を返す。Claude Code の中から評価を流したときに、
// 親のセッションの設定（思考の深さなど）が評価の条件に混ざらないよう、親が渡した変数を外す。
func childEnv(env []string) []string {
	var out []string
	for _, kv := range env {
		k, _, _ := strings.Cut(strings.ToUpper(kv), "=")
		if strings.HasPrefix(k, "CLAUDE") && k != "CLAUDE_CONFIG_DIR" && k != "CLAUDE_CODE_OAUTH_TOKEN" {
			continue
		}
		out = append(out, kv)
	}
	return out
}
