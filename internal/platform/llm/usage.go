package llm

import (
	"sync"
	"time"
)

// RateLimit はサブスクリプションの利用上限の状態。Claude Code の rate_limit_event から読む。
type RateLimit struct {
	// Status は allowed、allowed_warning、rejected のいずれか。
	Status string
	// Utilization は上限そのものに対する使用率（0〜1）。
	Utilization float64
	// HasUtilization は Utilization が出来事に含まれていたことを示す。
	HasUtilization bool
	ResetsAt       time.Time
	// Type は上限の種類（5 時間ごと、週ごとなど）。
	Type string
}

// UsageMonitor はすべての呼び出しの利用上限の出来事を集め、新しい呼び出しを始めてよいかを判定する。
// 上限が二つ（5 時間ごとと週ごと）あって区別できない場合も、受け取った使用率のうち大きいほうで判定する。
type UsageMonitor struct {
	// Limit は止める使用率（0〜1）。
	Limit float64
	// AllowCredits は使用率による判定をしないことを示す。
	AllowCredits bool

	mu       sync.Mutex
	latest   map[string]RateLimit // 上限の種類ごとの最新
	seen     bool
	stopped  bool
	auth     bool
	reason   string
	baseline float64
	samples  []usageSample
}

type usageSample struct {
	utilization float64
	weight      float64 // 呼び出しの入力のトークン数
}

// Observe は rate_limit_event の内容を受け取る。
func (m *UsageMonitor) Observe(rl RateLimit) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.latest == nil {
		m.latest = map[string]RateLimit{}
	}
	// 使用率を持たない出来事（API キーでの実行など）では判定しない
	if !rl.HasUtilization {
		return
	}
	m.latest[rl.Type] = rl
	if !m.seen {
		m.seen = true
		m.baseline = rl.Utilization
	}
	if m.AllowCredits {
		return
	}
	if rl.Utilization >= m.Limit {
		m.stop("usage limit reached")
	}
}

// StopForCredits は credits_required の拒否を受けて止める。--allow-credits でも止める。
func (m *UsageMonitor) StopForCredits() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stop("usage limit and credits exhausted (credits_required)")
}

// StopForAuth は認証の失敗を受けて止める。利用上限と違い、待っても再開できない。
func (m *UsageMonitor) StopForAuth() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stop("authentication failed")
	m.auth = true
}

// AuthFailed は認証の失敗で止まったかを返す。
func (m *UsageMonitor) AuthFailed() bool {
	if m == nil {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.auth
}

func (m *UsageMonitor) stop(reason string) {
	if !m.stopped {
		m.stopped = true
		m.reason = reason
	}
}

// Stopped は新しい呼び出しを始めてはならないかを返す。
func (m *UsageMonitor) Stopped() bool {
	if m == nil {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stopped
}

// Status は止まった理由と、最も大きい使用率の上限の状態を返す。使用率を一度も受け取っていなければ ok は false。
func (m *UsageMonitor) Status() (reason string, rl RateLimit, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.reason, m.max(), m.seen
}

func (m *UsageMonitor) max() RateLimit {
	var best RateLimit
	for _, rl := range m.latest {
		if rl.HasUtilization && rl.Utilization >= best.Utilization {
			best = rl
		}
	}
	return best
}

// Record は一回の呼び出しが終わった時点の使用率を、入力のトークン数とともに記録する。見積もりに使う。
func (m *UsageMonitor) Record(inputTokens int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.seen {
		return
	}
	m.samples = append(m.samples, usageSample{utilization: m.max().Utilization, weight: float64(inputTokens)})
}

// Estimate は、これまでの使用率の伸びから、閾値に達するまでに残っているトークン数あたりの呼び出しの数を見積もる。
// avgTokens は残りの呼び出しの平均の入力のトークン数。見積もれなければ ok は false。
func (m *UsageMonitor) Estimate(avgTokens float64) (calls int, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.seen || len(m.samples) == 0 || avgTokens <= 0 {
		return 0, false
	}
	var tokens float64
	for _, s := range m.samples {
		tokens += s.weight
	}
	grown := m.max().Utilization - m.baseline
	if grown <= 0 || tokens <= 0 {
		return 0, false
	}
	perToken := grown / tokens
	left := m.Limit - m.max().Utilization
	if left <= 0 {
		return 0, true
	}
	return int(left/perToken/avgTokens + 1e-9), true
}
