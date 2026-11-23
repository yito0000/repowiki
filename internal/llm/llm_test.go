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
