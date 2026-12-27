package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func req() Request {
	return Request{Stage: StageSummary, Model: "m", Sections: []string{"overview"}, Allowed: []string{"p#Run", "p"}}
}

// okBlocks は req の検査に通るブロックを返す。
func okBlocks() []Block {
	return []Block{{Kind: Paragraph, Section: "overview", Text: "ok", Basis: Judgment, Evidence: []string{"p"}}}
}

func TestFake_ReturnsBlocks(t *testing.T) {
	f := &Fake{Func: func(_ context.Context, r Request) (Response, error) {
		return Response{Blocks: []Block{{Kind: Paragraph, Section: "overview", Text: "runs", Basis: Judgment, Evidence: []string{"p#Run"}}}, Cost: 0.1}, nil
	}}
	resp, err := (&Retrying{Client: f, Retries: 2}).Complete(context.Background(), req())
	if err != nil || len(resp.Blocks) != 1 || resp.Cost != 0.1 {
		t.Errorf("resp = %+v, %v", resp, err)
	}
}

func TestValidate_DropsUnknownEvidence(t *testing.T) {
	blocks, err := Validate(req(), []Block{
		{Kind: Paragraph, Section: "overview", Text: "a", Basis: Judgment, Evidence: []string{"q#Other"}},
		{Kind: Item, Section: "overview", Text: "b", Basis: Doc, Evidence: []string{"q#Other", "p#Run", "p#Run"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 1 || blocks[0].Text != "b" || len(blocks[0].Evidence) != 1 || blocks[0].Evidence[0] != "p#Run" {
		t.Errorf("blocks = %+v", blocks)
	}
}

func TestValidate_Rejects(t *testing.T) {
	cases := map[string]Block{
		"unknown section": {Kind: Paragraph, Section: "usage", Text: "a", Basis: Judgment, Evidence: []string{"p"}},
		"too long":        {Kind: Paragraph, Section: "overview", Text: strings.Repeat("あ", MaxTextLen+1), Basis: Judgment, Evidence: []string{"p"}},
		"unknown basis":   {Kind: Paragraph, Section: "overview", Text: "a", Basis: "fact", Evidence: []string{"p"}},
	}
	for name, b := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Validate(req(), []Block{b}); !errors.Is(err, ErrInvalidResponse) {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestSchema_EnumsAllowed(t *testing.T) {
	var s map[string]any
	if err := json.Unmarshal(Schema(req()), &s); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(s)
	if !strings.Contains(string(b), `"enum":["p","p#Run"]`) || !strings.Contains(string(b), `"enum":["overview"]`) {
		t.Errorf("schema = %s", b)
	}
	big := req()
	big.Allowed = make([]string, EnumLimit+1)
	for i := range big.Allowed {
		big.Allowed[i] = strings.Repeat("x", i+1)
	}
	if strings.Contains(string(Schema(big)), `"xx"`) {
		t.Error("large ID sets must not be embedded in the schema")
	}
}

func TestRetrying_Counts(t *testing.T) {
	calls := 0
	var waits []time.Duration
	sleep := func(_ context.Context, d time.Duration) error { waits = append(waits, d); return nil }

	invalid := &Fake{Func: func(context.Context, Request) (Response, error) {
		calls++
		return Response{}, ErrInvalidResponse
	}}
	_, err := (&Retrying{Client: invalid, Retries: 2, Sleep: sleep}).Complete(context.Background(), req())
	if !errors.Is(err, ErrInvalidResponse) || calls != 3 {
		t.Errorf("invalid: calls = %d, err = %v", calls, err)
	}

	calls = 0
	limited := &Fake{Func: func(context.Context, Request) (Response, error) {
		calls++
		if calls <= 3 {
			return Response{}, ErrRateLimited
		}
		return Response{Blocks: []Block{{Kind: Paragraph, Section: "overview", Text: "ok", Basis: Judgment, Evidence: []string{"p"}}}}, nil
	}}
	resp, err := (&Retrying{Client: limited, Retries: 2, Backoff: time.Second, MaxWait: time.Hour, Sleep: sleep}).Complete(context.Background(), req())
	if err != nil || calls != 4 || len(resp.Blocks) != 1 {
		t.Errorf("rate limit: calls = %d, err = %v", calls, err)
	}
	if len(waits) != 3 || waits[0] != time.Second || waits[2] != 4*time.Second {
		t.Errorf("waits = %v", waits)
	}

	calls = 0
	credits := &Fake{Func: func(context.Context, Request) (Response, error) { calls++; return Response{}, ErrCreditsRequired }}
	if _, err := (&Retrying{Client: credits, Retries: 2, Sleep: sleep}).Complete(context.Background(), req()); !errors.Is(err, ErrCreditsRequired) || calls != 1 {
		t.Errorf("credits: calls = %d, err = %v", calls, err)
	}
}

func TestRetrying_AuthFailureStops(t *testing.T) {
	calls, stopped := 0, 0
	c := &Retrying{Retries: 2, OnAuthFailure: func() { stopped++ }, Client: &Fake{Func: func(context.Context, Request) (Response, error) {
		calls++
		return Response{}, fmt.Errorf("%w: Failed to authenticate", ErrAuth)
	}}}
	_, err := c.Complete(context.Background(), Request{})
	if !errors.Is(err, ErrAuth) || calls != 1 || stopped != 1 {
		t.Errorf("err = %v, calls = %d, stopped = %d; want one call without retries", err, calls, stopped)
	}
	m := &UsageMonitor{Limit: 0.5}
	m.StopForAuth()
	if !m.Stopped() || !m.AuthFailed() {
		t.Error("the monitor must stop on an authentication failure")
	}
}

// TestRetrying_CostAndRetries は、成功でもどの失敗でも、すべての起動の費用の合計と起動し直した回数が返ることを確かめる。
func TestRetrying_CostAndRetries(t *testing.T) {
	cases := []struct {
		name string
		// launches は起動ごとの結果。
		launches []error
		// atLast は最後の起動の中で起こすこと。
		atLast func(cancel context.CancelFunc, mon *UsageMonitor)
		// sleep はレート制限の待ちの結果。
		sleep error
		want  error
	}{
		{name: "失敗の後に成功する", launches: []error{ErrInvalidResponse, nil}},
		{name: "レート制限の後に成功する", launches: []error{ErrRateLimited, nil}},
		{name: "再試行を使い切る", launches: []error{ErrInvalidResponse, ErrInvalidResponse, ErrInvalidResponse}, want: ErrInvalidResponse},
		{name: "認証の失敗", launches: []error{ErrInvalidResponse, ErrAuth}, want: ErrAuth},
		{name: "クレジットの不足", launches: []error{ErrInvalidResponse, ErrCreditsRequired}, want: ErrCreditsRequired},
		{name: "待ち時間の上限を超える", launches: []error{ErrRateLimited, ErrRateLimited}, want: ErrRateLimited},
		{name: "待ちが打ち切られる", launches: []error{ErrInvalidResponse, ErrRateLimited}, sleep: context.Canceled, want: context.Canceled},
		{name: "ctx が取り消される", launches: []error{ErrInvalidResponse, context.Canceled},
			atLast: func(cancel context.CancelFunc, _ *UsageMonitor) { cancel() }, want: context.Canceled},
		{name: "利用上限で止まる", launches: []error{ErrInvalidResponse, ErrInvalidResponse},
			atLast: func(_ context.CancelFunc, mon *UsageMonitor) { mon.StopForCredits() }, want: ErrInvalidResponse},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			mon := &UsageMonitor{Limit: 0.5}
			n := 0
			f := &Fake{Func: func(context.Context, Request) (Response, error) {
				n++
				if n > len(c.launches) {
					t.Fatalf("%d 回目の起動をした。%d 回で終わるはず", n, len(c.launches))
				}
				if n == len(c.launches) && c.atLast != nil {
					c.atLast(cancel, mon)
				}
				return Response{Blocks: okBlocks(), Raw: json.RawMessage(`{}`), Cost: 0.25}, c.launches[n-1]
			}}
			// 待ちは 1 秒、2 秒と伸びるので、二度目の待ちには入らない
			resp, err := (&Retrying{Client: f, Retries: 2, Backoff: time.Second, MaxWait: time.Second, Monitor: mon,
				Sleep: func(context.Context, time.Duration) error { return c.sleep }}).Complete(ctx, req())
			if !errors.Is(err, c.want) {
				t.Errorf("err = %v, want %v", err, c.want)
			}
			if want := 0.25 * float64(len(c.launches)); resp.Cost != want || resp.Retries != len(c.launches)-1 {
				t.Errorf("cost = %v, retries = %d, want %v, %d", resp.Cost, resp.Retries, want, len(c.launches)-1)
			}
			if err != nil && (resp.Blocks != nil || resp.Raw != nil) {
				t.Errorf("失敗した呼び出しが応答の中身を返した: %+v", resp)
			}
		})
	}
}

// TestRetrying_CostOfRejectedResponse は、起動は成功したが検査で捨てた応答の費用も、合計に含めることを確かめる。
func TestRetrying_CostOfRejectedResponse(t *testing.T) {
	cases := map[string]Request{
		"ブロックの検査": req(),
		"Check": {Schema: json.RawMessage(`{}`), Check: func(raw json.RawMessage) error {
			if string(raw) == `"bad"` {
				return errors.New("bad")
			}
			return nil
		}},
	}
	for name, r := range cases {
		t.Run(name, func(t *testing.T) {
			n := 0
			f := &Fake{Func: func(context.Context, Request) (Response, error) {
				n++
				if n == 1 {
					return Response{Blocks: []Block{{Section: "unknown"}}, Raw: json.RawMessage(`"bad"`), Cost: 0.25}, nil
				}
				return Response{Blocks: okBlocks(), Raw: json.RawMessage(`"ok"`), Cost: 0.5}, nil
			}}
			resp, err := (&Retrying{Client: f, Retries: 2}).Complete(context.Background(), r)
			if err != nil || resp.Cost != 0.75 || resp.Retries != 1 {
				t.Errorf("cost = %v, retries = %d, err = %v, want 0.75, 1, nil", resp.Cost, resp.Retries, err)
			}
		})
	}
}

// TestRetrying_StopDuringRateLimit は、監視役が止まったらレート制限の待ちに入らず、待つ間に止まったら起動し直さないことを確かめる。
// 監視役がないか止まっていなければ、待った後に起動し直す。
func TestRetrying_StopDuringRateLimit(t *testing.T) {
	cases := []struct {
		name                   string
		mon                    *UsageMonitor
		stopAtLaunch, stopWait bool
		launches, waits        int
		want                   error
	}{
		{name: "監視役がない", launches: 2, waits: 1},
		{name: "止まらない", mon: &UsageMonitor{Limit: 0.5}, launches: 2, waits: 1},
		{name: "失敗と同時に止まる", mon: &UsageMonitor{Limit: 0.5}, stopAtLaunch: true, launches: 1, waits: 0, want: ErrRateLimited},
		{name: "待つ間に止まる", mon: &UsageMonitor{Limit: 0.5}, stopWait: true, launches: 1, waits: 1, want: ErrRateLimited},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stop := func() { c.mon.Observe(RateLimit{Utilization: 0.6, HasUtilization: true}) }
			launches, waits := 0, 0
			f := &Fake{Func: func(context.Context, Request) (Response, error) {
				launches++
				if launches > 1 {
					return Response{Blocks: okBlocks()}, nil
				}
				if c.stopAtLaunch {
					stop()
				}
				return Response{}, ErrRateLimited
			}}
			sleep := func(context.Context, time.Duration) error {
				waits++
				if c.stopWait {
					stop()
				}
				return nil
			}
			_, err := (&Retrying{Client: f, Retries: 2, Backoff: time.Second, MaxWait: time.Hour, Sleep: sleep, Monitor: c.mon}).Complete(context.Background(), req())
			if !errors.Is(err, c.want) || launches != c.launches || waits != c.waits {
				t.Errorf("launches = %d, waits = %d, err = %v, want %d, %d, %v", launches, waits, err, c.launches, c.waits, c.want)
			}
		})
	}
}

func TestUsageMonitor(t *testing.T) {
	m := &UsageMonitor{Limit: 0.5}
	m.Observe(RateLimit{Status: "allowed"}) // 使用率のない出来事（API キー）では判定しない
	if m.Stopped() {
		t.Fatal("must not stop without utilization")
	}
	m.Observe(RateLimit{Utilization: 0.3, HasUtilization: true, Type: "five_hour"})
	m.Record(1000)
	m.Observe(RateLimit{Utilization: 0.4, HasUtilization: true, Type: "five_hour"})
	m.Record(1000)
	if n, ok := m.Estimate(1000); !ok || n != 2 {
		t.Errorf("estimate = %d, %v", n, ok)
	}
	m.Observe(RateLimit{Utilization: 0.55, HasUtilization: true, Type: "seven_day"})
	if !m.Stopped() {
		t.Error("must stop at the limit")
	}

	c := &UsageMonitor{Limit: 0.5, AllowCredits: true}
	c.Observe(RateLimit{Utilization: 0.9, HasUtilization: true})
	if c.Stopped() {
		t.Error("allow-credits must not stop on utilization")
	}
	c.StopForCredits()
	if !c.Stopped() {
		t.Error("credits_required must stop")
	}
}
