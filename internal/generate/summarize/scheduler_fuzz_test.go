package summarize

// FuzzRunnerStopAndResume は、要約の実行器（Runner.Run と runTask）が、並列の呼び出しの順序によらず
// 次の 3 つの約束を守ることを、生成した場面で本物のコードを動かして確かめる。
// 壊した版で落ちることの確認は scheduler_mutation_test.go にある。
// 並列の順序は Go のスケジューラと runtime.Gosched の乱数で揺らすだけで、すべての順序を尽くしてはいない。
// 確かめていないこと：ctx の取り消し、ErrRateLimited の待ち、ErrAuth、ファイルの組、複数のモジュール、Plan の数え方、プロンプトの中身。
//
//   - P1 再開：利用上限で止まった後に generate し直すと、前回に成功した要約（入力の要約もすべて成功したもの）は呼び直さない
//   - P2 停止：利用上限で止まった後に最初の呼び出しを始める要約は、並列度 - 1 件まで
//   - P3 順序：要約は、入力の要約（ファイル → パッケージ → モジュール）の呼び出しがすべて終わってから始まり、
//     入力の要約が始まらなかった（止まって飛ばされた）要約は呼ばない
//
//	go test -run FuzzRunnerStopAndResume ./internal/generate/summarize/                      # 種の場面だけ（go test ./... に含まれる）
//	go test -run '^$' -fuzz FuzzRunnerStopAndResume -fuzztime 60s ./internal/generate/summarize/   # 場面を生成して探す

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/yito0000/repowiki/internal/platform/llm"
)

// scheduleScene は、偽の LLM の振る舞いを決める場面。
type scheduleScene struct {
	packages    int    // パッケージの数（各パッケージに 1 ファイル、全体で 1 モジュール）
	concurrency int    // 並列度
	stopAt      int    // この番目（1 から）の claude の起動の中で使用率が上限に達する。0 なら達しない
	creditsAt   int    // この番目の起動が credits_required で拒否される。0 なら拒否しない
	failMask    uint8  // ビット i が立つと、パッケージ i のファイル要約が毎回失敗する。ビット 7 はモジュール要約
	jitter      uint64 // 呼び出しの中で譲る回数を決める乱数の種
}

// scheduleClient は、起動ごとの順序を記録する偽の LLM。
type scheduleClient struct {
	scene scheduleScene
	mon   *llm.UsageMonitor

	mu          sync.Mutex
	rng         *rand.Rand
	seq         int
	invocations int
	firstStart  map[string]int  // 要約ごとの最初の起動の順番
	lastReturn  map[string]int  // 要約ごとの最後の起動が返った順番
	ok          map[string]bool // 最後の起動が成功したか
	afterStop   map[string]bool // 最初の起動の時点で止まっていたか
}

func newScheduleClient(s scheduleScene, mon *llm.UsageMonitor) *scheduleClient {
	return &scheduleClient{
		scene: s, mon: mon, rng: rand.New(rand.NewPCG(s.jitter, 1)),
		firstStart: map[string]int{}, lastReturn: map[string]int{}, ok: map[string]bool{}, afterStop: map[string]bool{},
	}
}

var errSceneFailure = errors.New("scene: the summary fails")

func (c *scheduleClient) Complete(ctx context.Context, req llm.Request) (llm.Response, error) {
	subj := subject(req)
	c.mu.Lock()
	c.seq++
	c.invocations++
	n := c.invocations
	if _, ok := c.firstStart[subj]; !ok {
		c.firstStart[subj] = c.seq
		c.afterStop[subj] = c.mon.Stopped()
	}
	yields := c.rng.IntN(4)
	c.mu.Unlock()

	if n == c.scene.stopAt {
		c.mon.Observe(llm.RateLimit{Type: "five_hour", Utilization: 0.9, HasUtilization: true, ResetsAt: time.Unix(1800000000, 0)})
	}
	for range yields {
		runtime.Gosched()
	}
	var err error
	switch {
	case n == c.scene.creditsAt:
		err = llm.ErrCreditsRequired
	case c.fails(subj):
		err = errSceneFailure
	}
	resp, _ := (&recorder{}).Complete(ctx, req)

	c.mu.Lock()
	c.seq++
	c.lastReturn[subj] = c.seq
	c.ok[subj] = err == nil
	c.mu.Unlock()
	if err != nil {
		return llm.Response{}, err
	}
	return resp, nil
}

func (c *scheduleClient) fails(subj string) bool {
	if subj == "Module m" {
		return c.scene.failMask&0x80 != 0
	}
	for i := range min(c.scene.packages, 7) {
		if subj == "File p"+strconv.Itoa(i)+"/a.go" {
			return c.scene.failMask&(1<<i) != 0
		}
	}
	return false
}

// sceneDeps は manualGraph の要約の依存。モジュールはすべてのパッケージに、パッケージはそのファイルに依存する。
func sceneDeps(packages int) map[string][]string {
	deps := map[string][]string{}
	for i := range packages {
		pkg := "Package m/p" + strconv.Itoa(i)
		deps[pkg] = []string{"File p" + strconv.Itoa(i) + "/a.go"}
		deps["Module m"] = append(deps["Module m"], pkg)
	}
	return deps
}

func FuzzRunnerStopAndResume(f *testing.F) {
	// 種の場面：止まらない、途中で止まる、credits_required、失敗と停止の組、並列度 1 と 4
	f.Add(uint8(3), uint8(2), uint8(0), uint8(0), uint8(0), uint64(1))
	f.Add(uint8(5), uint8(4), uint8(2), uint8(0), uint8(0), uint64(2))
	f.Add(uint8(5), uint8(1), uint8(3), uint8(0), uint8(0), uint64(3))
	f.Add(uint8(4), uint8(3), uint8(0), uint8(4), uint8(0), uint64(4))
	f.Add(uint8(6), uint8(4), uint8(5), uint8(0), uint8(0b101), uint64(5))
	f.Add(uint8(2), uint8(2), uint8(0), uint8(0), uint8(0x81), uint64(6))
	f.Add(uint8(6), uint8(4), uint8(9), uint8(12), uint8(0b10), uint64(7))
	f.Fuzz(func(t *testing.T, packages, concurrency, stopAt, creditsAt, failMask uint8, jitter uint64) {
		s := scheduleScene{
			packages:    1 + int(packages)%6,
			concurrency: 1 + int(concurrency)%4,
			stopAt:      int(stopAt) % 24,
			creditsAt:   int(creditsAt) % 24,
			failMask:    failMask,
			jitter:      jitter,
		}
		checkScene(t, s)
	})
}

func checkScene(t *testing.T, s scheduleScene) {
	t.Helper()
	repo, g := manualGraph(t, s.packages)
	deps := sceneDeps(s.packages)

	// 1 回目：場面のとおりに失敗し、止まる
	mon := &llm.UsageMonitor{Limit: 0.5}
	first := newScheduleClient(s, mon)
	opts := options(repo, g, first)
	opts.Concurrency = s.concurrency
	opts.Monitor = mon
	res := run(t, opts)

	// P2 停止：止まった後に最初の起動を始めた要約は、止めた時点で runTask の検査を通り過ぎていたものだけ
	var late []string
	for subj, after := range first.afterStop {
		if after {
			late = append(late, subj)
		}
	}
	if len(late) > s.concurrency-1 {
		t.Errorf("P2: %d summaries started after the usage limit stopped the run (concurrency %d): %v\n%s", len(late), s.concurrency, late, sceneString(s))
	}

	// P3 順序：入力の要約の最後の起動が返ってから始まり、入力の要約が呼ばれていなければ呼ばない
	for subj, start := range first.firstStart {
		for _, d := range deps[subj] {
			ret, called := first.lastReturn[d]
			if !called {
				t.Errorf("P3: %s was called although its input %s was never called\n%s", subj, d, sceneString(s))
				continue
			}
			if ret > start {
				t.Errorf("P3: %s started (event %d) before its input %s returned (event %d)\n%s", subj, start, d, ret, sceneString(s))
			}
		}
	}

	// 2 回目：上限を外して生成し直す。すべて成功する
	second := newScheduleClient(scheduleScene{jitter: s.jitter + 1}, &llm.UsageMonitor{Limit: 0.5})
	opts.Client = &llm.Retrying{Client: second, Retries: 2}
	opts.Monitor = &llm.UsageMonitor{Limit: 0.5}
	res2 := run(t, opts)
	if res2.Stopped || len(res2.Failed) != 0 {
		t.Fatalf("the resumed run must finish: stopped = %v, failed = %v\n%s", res2.Stopped, res2.Failed, sceneString(s))
	}

	// P1 再開：1 回目に成功し、入力の要約もすべて成功した要約は呼び直さない
	var succeeded func(string) bool
	succeeded = func(subj string) bool {
		if !first.ok[subj] {
			return false
		}
		for _, d := range deps[subj] {
			if !succeeded(d) {
				return false
			}
		}
		return true
	}
	for subj := range first.ok {
		if _, again := second.firstStart[subj]; again && succeeded(subj) {
			t.Errorf("P1: %s succeeded in the stopped run but was called again on resume (first run: stopped = %v, calls = %d)\n%s", subj, res.Stopped, res.Calls, sceneString(s))
		}
	}
}

func sceneString(s scheduleScene) string {
	return fmt.Sprintf("scene: packages=%d concurrency=%d stopAt=%d creditsAt=%d failMask=%08b jitter=%d", s.packages, s.concurrency, s.stopAt, s.creditsAt, s.failMask, s.jitter)
}
