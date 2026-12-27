// Package llm は LLM の呼び出しを抽象化する。
// 呼び出す側は入力をすべて組み立てて渡し、応答はブロックの配列として受け取る。
// Claude Code を子プロセスとして呼ぶ実装は llm/claudecode にあり、Anthropic API を直接呼ぶ実装も後から足せる。
package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Stage は呼び出しの段階。段階ごとに使うモデルを分ける。
type Stage string

const (
	// StageSummary はファイル要約とパッケージ要約。
	StageSummary Stage = "summary"
	// StagePage はそれ以外（モジュール要約、ページの本文、単位の束ね）。
	StagePage Stage = "page"
)

// BlockKind は応答のブロックの種類。
type BlockKind string

const (
	Paragraph   BlockKind = "paragraph"
	Item        BlockKind = "item"
	Description BlockKind = "description" // 表の一行に添える説明。Target に対象のノード ID を持つ
)

// Basis は LLM のブロックの根拠の種類。
type Basis string

const (
	Judgment Basis = "judgment"
	Doc      Basis = "doc"
)

// Block は応答の一つのブロック。
type Block struct {
	Kind    BlockKind `json:"kind"`
	Section string    `json:"section"`
	// Target はブロックが説明する対象のノード ID（組で要約したファイルや、表の行の対象）。
	Target   string   `json:"target,omitempty"`
	Text     string   `json:"text"`
	Basis    Basis    `json:"basis"`
	Evidence []string `json:"evidence"`
}

// Request は一回の呼び出しの入力。
type Request struct {
	Stage  Stage
	Model  string
	Prompt string
	// Sections はブロックを置いてよい節の識別子。
	Sections []string
	// Targets は Target に入れてよいノード ID。空なら Target は持たせない。
	Targets []string
	// Allowed は返してよい根拠のノード ID。
	Allowed []string
	// Budget は一回の呼び出しの費用の上限（USD）。
	Budget float64
	// Schema はブロックの配列以外の形の応答を求めるときのスキーマ。指定すると応答は Raw で受け取り、ブロックの検査はしない。
	Schema json.RawMessage
	// Check は Schema を指定したときの応答の検査。誤りを返すと ErrInvalidResponse として再試行する。nil なら検査しない。
	Check func(raw json.RawMessage) error
}

// Response は一回の呼び出しの結果。
type Response struct {
	Blocks []Block
	// Cost は呼び出しの費用（USD）。失敗した起動の分も含み、エラーと一緒に返ることもある。
	Cost float64
	// Retries は、失敗した後に起動し直した回数。0 なら起動は一回。Cost と同じく、エラーと一緒に返ることもある。
	Retries int
	// Raw は Request.Schema を指定したときの構造化された出力。
	Raw json.RawMessage
}

// Client は LLM を呼ぶ。
type Client interface {
	Complete(ctx context.Context, r Request) (Response, error)
}

var (
	// ErrInvalidResponse は応答が構造化された出力を持たないか、スキーマに合わないことを示す。再試行の対象になる。
	ErrInvalidResponse = errors.New("invalid response")
	// ErrRateLimited はレート制限による失敗を示す。再試行の回数に数えない。
	ErrRateLimited = errors.New("rate limited")
	// ErrCreditsRequired は利用上限もクレジットも尽きた拒否を示す。再試行しない。
	ErrCreditsRequired = errors.New("credits required")
	// ErrAuth は認証の失敗（ログインの期限切れ、未ログイン、無効な API キー）を示す。再試行しても通らないので再試行しない。
	ErrAuth = errors.New("authentication failed")
)

// MaxTextLen はブロックの本文の文字数の上限。超えたブロックを含む応答は失敗にする。
const MaxTextLen = 1200

// EnumLimit は返してよい ID をスキーマの enum に埋め込む件数の上限。超えたら受け取り後の照合だけにする。
const EnumLimit = 300

// Schema は応答のスキーマ（ブロックの配列を blocks に持つオブジェクト）を返す。
func Schema(r Request) json.RawMessage {
	if len(r.Schema) > 0 {
		return r.Schema
	}
	evidence := map[string]any{"type": "string"}
	if len(r.Allowed) > 0 && len(r.Allowed) <= EnumLimit {
		evidence["enum"] = sortedUnique(r.Allowed)
	}
	props := map[string]any{
		"kind":     map[string]any{"type": "string", "enum": []string{string(Paragraph), string(Item), string(Description)}},
		"section":  map[string]any{"type": "string", "enum": r.Sections},
		"text":     map[string]any{"type": "string", "maxLength": MaxTextLen},
		"basis":    map[string]any{"type": "string", "enum": []string{string(Judgment), string(Doc)}},
		"evidence": map[string]any{"type": "array", "items": evidence, "minItems": 1},
	}
	required := []string{"kind", "section", "text", "basis", "evidence"}
	if len(r.Targets) > 0 {
		props["target"] = map[string]any{"type": "string", "enum": sortedUnique(r.Targets)}
		required = append(required, "target")
	}
	s := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"blocks": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type":                 "object",
					"properties":           props,
					"required":             required,
					"additionalProperties": false,
				},
			},
		},
		"required":             []string{"blocks"},
		"additionalProperties": false,
	}
	b, _ := json.Marshal(s)
	return b
}

// Validate は応答を検査する。
// 決めていない節、種類、根拠の種類、長すぎる本文を持つ応答は ErrInvalidResponse にする。
// 返してよい集合の外の根拠の ID は捨て、根拠を一つも持たなくなったブロックも捨てる。
func Validate(r Request, blocks []Block) ([]Block, error) {
	allowed := map[string]bool{}
	for _, id := range r.Allowed {
		allowed[id] = true
	}
	var out []Block
	for i, b := range blocks {
		if !slices.Contains(r.Sections, b.Section) {
			return nil, fmt.Errorf("%w: block %d has unknown section %q", ErrInvalidResponse, i, b.Section)
		}
		switch b.Kind {
		case Paragraph, Item, Description:
		default:
			return nil, fmt.Errorf("%w: block %d has unknown kind %q", ErrInvalidResponse, i, b.Kind)
		}
		if b.Basis != Judgment && b.Basis != Doc {
			return nil, fmt.Errorf("%w: block %d has unknown basis %q", ErrInvalidResponse, i, b.Basis)
		}
		if utf8.RuneCountInString(b.Text) > MaxTextLen {
			return nil, fmt.Errorf("%w: block %d is longer than %d characters", ErrInvalidResponse, i, MaxTextLen)
		}
		if strings.TrimSpace(b.Text) == "" {
			continue
		}
		if len(r.Targets) > 0 && !slices.Contains(r.Targets, b.Target) {
			return nil, fmt.Errorf("%w: block %d has unknown target %q", ErrInvalidResponse, i, b.Target)
		}
		var ev []string
		for _, id := range b.Evidence {
			if allowed[id] && !slices.Contains(ev, id) {
				ev = append(ev, id)
			}
		}
		if len(ev) == 0 {
			continue
		}
		b.Evidence = ev
		out = append(out, b)
	}
	return out, nil
}

func sortedUnique(ss []string) []string {
	out := slices.Clone(ss)
	slices.Sort(out)
	return slices.Compact(out)
}

// Retrying は失敗した呼び出しを再試行する Client。
// 一般の失敗は Retries 回まで再試行し、レート制限は回数に数えず待ち時間を伸ばしながら MaxWait まで再試行する。
// ErrCreditsRequired と ErrAuth は再試行しない。Monitor が止まった後は、どの失敗も再試行しない。
// 成功でも失敗でも、すべての起動の Cost の合計と Retries を返す。
type Retrying struct {
	Client  Client
	Retries int
	// Backoff はレート制限の最初の待ち時間。以後は倍にする。
	Backoff time.Duration
	// MaxWait はレート制限で待つ時間の合計の上限。
	MaxWait time.Duration
	// Sleep は待つ関数。nil なら time.Sleep を ctx で打ち切れる形で使う。
	Sleep func(context.Context, time.Duration) error
	// OnAuthFailure は認証の失敗を受けたときに呼ぶ。生成の全体を止めるために使う。
	OnAuthFailure func()
	// Monitor は利用上限の監視役。nil なら止まったかを見ない。
	Monitor *UsageMonitor
}

func (c *Retrying) Complete(ctx context.Context, r Request) (Response, error) {
	sleep := c.Sleep
	if sleep == nil {
		sleep = func(ctx context.Context, d time.Duration) error {
			t := time.NewTimer(d)
			defer t.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-t.C:
				return nil
			}
		}
	}
	failures := 0
	wait, waited := c.Backoff, time.Duration(0)
	// spent はすべての起動の Cost の合計と Retries だけを持つ。エラーと一緒に返す。
	var spent Response
	for ; ; spent.Retries++ {
		resp, err := c.Client.Complete(ctx, r)
		spent.Cost += resp.Cost
		resp.Cost, resp.Retries = spent.Cost, spent.Retries
		if err == nil && len(r.Schema) > 0 {
			if r.Check == nil {
				return resp, nil
			}
			cerr := r.Check(resp.Raw)
			if cerr == nil {
				return resp, nil
			}
			err = fmt.Errorf("%w: %v", ErrInvalidResponse, cerr)
		} else if err == nil {
			blocks, verr := Validate(r, resp.Blocks)
			if verr == nil {
				resp.Blocks = blocks
				return resp, nil
			}
			err = verr
		}
		switch {
		case errors.Is(err, ErrAuth):
			if c.OnAuthFailure != nil {
				c.OnAuthFailure()
			}
			return spent, err
		case errors.Is(err, ErrCreditsRequired), ctx.Err() != nil, c.Monitor.Stopped():
			return spent, err
		case errors.Is(err, ErrRateLimited):
			if waited+wait > c.MaxWait {
				return spent, fmt.Errorf("rate limited for longer than %s: %w", c.MaxWait, err)
			}
			if serr := sleep(ctx, wait); serr != nil {
				return spent, serr
			}
			// 待つ間に、別の呼び出しで止まることがある
			if c.Monitor.Stopped() {
				return spent, err
			}
			waited += wait
			wait *= 2
		default:
			failures++
			if failures > c.Retries {
				return spent, err
			}
		}
	}
}

// Fake はテスト用の Client。Func の結果をそのまま返す。
type Fake struct {
	Func func(context.Context, Request) (Response, error)
}

func (f *Fake) Complete(ctx context.Context, r Request) (Response, error) { return f.Func(ctx, r) }
