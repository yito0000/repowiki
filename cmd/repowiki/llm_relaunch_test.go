package main

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yito0000/repowiki/internal/platform/llm"
)

// overLimit は、既定の --usage-limit（50%）を超えた使用率を mon に伝える。
func overLimit(mon *llm.UsageMonitor) {
	mon.Observe(llm.RateLimit{Type: "five_hour", Utilization: 0.6, HasUtilization: true})
}

// TestRun_NoRelaunchAfterUsageLimit は、利用上限で止まった後に、失敗した呼び出しの claude を起動し直さないことを確かめる（Issue #44）。
// レート制限の待ちは synctest の仮の時計で進めるので、実際には待たない。
func TestRun_NoRelaunchAfterUsageLimit(t *testing.T) {
	isComponents := func(r llm.Request) bool {
		return strings.Contains(r.Prompt, "Describe the role of each component")
	}
	cases := []struct {
		name        string
		concurrency string
		// watch は、起動を数える呼び出し。nil ならすべて数える。
		watch func(llm.Request) bool
		// launch は、数えた n 回目（1 から）の起動の結果。
		launch func(n int32, mon *llm.UsageMonitor) error
		want   int32
	}{
		{"応答の形の誤りと同時に止まる", "1", nil, func(_ int32, mon *llm.UsageMonitor) error {
			overLimit(mon)
			return llm.ErrInvalidResponse
		}, 1},
		{"claude の異常終了と同時に止まる", "1", nil, func(_ int32, mon *llm.UsageMonitor) error {
			overLimit(mon)
			return errors.New("claude exited: exit status 1")
		}, 1},
		{"レート制限と同時に止まる", "1", nil, func(_ int32, mon *llm.UsageMonitor) error {
			overLimit(mon)
			return llm.ErrRateLimited
		}, 1},
		// 1 回目の起動がレート制限の待ちに入り、その間に 2 回目の起動（別の要約）が上限に達する
		{"レート制限を待つ間に別の呼び出しで止まる", "2", nil, func(n int32, mon *llm.UsageMonitor) error {
			if n == 1 {
				return llm.ErrRateLimited
			}
			time.Sleep(time.Second)
			overLimit(mon)
			return nil
		}, 2},
		{"要約の後の工程で止まる", "1", isComponents, func(_ int32, mon *llm.UsageMonitor) error {
			overLimit(mon)
			return llm.ErrInvalidResponse
		}, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo, out := fixtureRepo(t)
			var launches atomic.Int32
			fakeLLM(t, func(mon *llm.UsageMonitor, r llm.Request) (llm.Response, error) {
				if c.watch != nil && !c.watch(r) {
					return llm.Response{}, nil
				}
				return llm.Response{}, c.launch(launches.Add(1), mon)
			})
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				code, _, stderr := runCLI("generate", repo, "--out", out, "--concurrency", c.concurrency)
				// 待ちに入る前に止まっていれば、レート制限の待ち（最初は 30 秒）にも入らない
				if d := time.Since(start); c.concurrency == "1" && d >= 30*time.Second {
					t.Errorf("止まった後に %s 待った", d)
				}
				if code != 3 || !strings.Contains(stderr, "usage limit reached") {
					t.Errorf("exit %d, want 3: %s", code, stderr)
				}
			})
			if n := launches.Load(); n != c.want {
				t.Errorf("claude を %d 回起動した。止まった後は起動し直さず、%d 回のはず", n, c.want)
			}
		})
	}

	// 使用率で止めない --allow-credits では、これまでどおり再試行して最後まで進む
	t.Run("allow-credits では再試行する", func(t *testing.T) {
		repo, out := fixtureRepo(t)
		var launches atomic.Int32
		fakeLLM(t, func(mon *llm.UsageMonitor, _ llm.Request) (llm.Response, error) {
			overLimit(mon)
			if launches.Add(1) <= 2 {
				return llm.Response{}, llm.ErrInvalidResponse
			}
			return llm.Response{}, nil
		})
		if code, _, stderr := runCLI("generate", repo, "--out", out, "--concurrency", "1", "--allow-credits"); code != 0 {
			t.Errorf("exit %d, want 0: %s", code, stderr)
		}
	})
}

// TestRun_ReportsFailedLaunches は、ログに出す呼び出しの数と費用に、失敗した起動も含めることを確かめる（Issue #44）。
// どちらの場面も 2 回目の起動で上限に達して止まるので、起動は合わせて 2 回である。
func TestRun_ReportsFailedLaunches(t *testing.T) {
	failed := llm.Response{Cost: 0.25}
	cases := []struct {
		name   string
		second func() (llm.Response, error)
		cost   float64
	}{
		// 空の応答と nil を返すと、fakeLLM が費用 0.5 の成功した応答を返す
		{"失敗した後に成功する", func() (llm.Response, error) { return llm.Response{}, nil }, 0.75},
		{"二回とも失敗する", func() (llm.Response, error) { return failed, llm.ErrInvalidResponse }, 0.5},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo, out := fixtureRepo(t)
			var launches atomic.Int32
			fakeLLM(t, func(mon *llm.UsageMonitor, _ llm.Request) (llm.Response, error) {
				if launches.Add(1) == 1 {
					return failed, llm.ErrInvalidResponse
				}
				overLimit(mon)
				return c.second()
			})
			code, stdout, stderr := runCLI("generate", repo, "--out", out, "--concurrency", "1")
			if code != 3 {
				t.Errorf("exit %d, want 3: %s", code, stderr)
			}
			if want := fmt.Sprintf("made 2 LLM calls; total cost $%.4f", c.cost); !strings.Contains(stdout, want) {
				t.Errorf("stdout lacks %q (claude の起動は %d 回):\n%s", want, launches.Load(), stdout)
			}
		})
	}
}
