//go:build callgraphprobe

package golang

// 大きなリポジトリで SSA と VTA の時間とメモリを測るテスト（記録はコミット dab4aed の openspec/changes/archive/2026-11-18-add-architecture-design/）。
// 時間がかかるので、ビルドタグ callgraphprobe を付けたときだけ動く。
//
//	REPOWIKI_PROBE_REPO=<リポジトリの絶対パス> go test -tags callgraphprobe -run TestProbeCallGraph -v -timeout 2h ./internal/analyze/golang/
//
// REPOWIKI_PROBE_OUT を指定すると、モジュールごとの結果を JSON の行で追記する。
// 対象のリポジトリでは、先に go mod download を実行しておく。

import (
	"context"
	"encoding/json"
	"fmt"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/callgraph/cha"
	"golang.org/x/tools/go/callgraph/vta"
	"golang.org/x/tools/go/ssa/ssautil"
)

type callGraphProbeResult struct {
	Repo         string  `json:"repo"`
	Module       string  `json:"module"`
	Packages     int     `json:"packages"`
	SSAFunctions int     `json:"ssa_functions"`
	LoadSec      float64 `json:"load_sec"`
	SSASec       float64 `json:"ssa_sec"`
	CHASec       float64 `json:"cha_sec"`
	VTASec       float64 `json:"vta_sec"`
	CHAEdges     int     `json:"cha_edges"`
	VTAEdges     int     `json:"vta_edges"`
	PeakHeapMB   float64 `json:"peak_heap_mb"`
	SysMB        float64 `json:"sys_mb"`
	Error        string  `json:"error,omitempty"`
}

// heapSampler はヒープの使用量を一定の間隔で読み、最大値を保持する。
type heapSampler struct {
	mu   sync.Mutex
	peak uint64
	stop chan struct{}
	done chan struct{}
}

func startHeapSampler() *heapSampler {
	s := &heapSampler{stop: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(s.done)
		tick := time.NewTicker(100 * time.Millisecond)
		defer tick.Stop()
		for {
			s.sample()
			select {
			case <-s.stop:
				return
			case <-tick.C:
			}
		}
	}()
	return s
}

func (s *heapSampler) sample() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	s.mu.Lock()
	if m.HeapInuse > s.peak {
		s.peak = m.HeapInuse
	}
	s.mu.Unlock()
}

func (s *heapSampler) finish() (peak, sys uint64) {
	close(s.stop)
	<-s.done
	s.sample()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return s.peak, m.Sys
}

func countEdges(cg *callgraph.Graph) int {
	n := 0
	callgraph.GraphVisitEdges(cg, func(*callgraph.Edge) error { n++; return nil })
	return n
}

func TestProbeCallGraph(t *testing.T) {
	repo := os.Getenv("REPOWIKI_PROBE_REPO")
	if repo == "" {
		t.Skip("REPOWIKI_PROBE_REPO に計測するリポジトリのパスを指定する")
	}
	root, err := filepath.Abs(repo)
	if err != nil {
		t.Fatal(err)
	}
	warn := func(s string) { t.Logf("警告: %s", s) }
	ex := excluder{root: root}
	mods, err := discoverModules(root, ex, warn)
	if err != nil {
		t.Fatal(err)
	}
	if len(mods) == 0 {
		t.Fatalf("%s に go.mod がない（go test はパッケージのディレクトリで動くので、REPOWIKI_PROBE_REPO は絶対パスで指定する）", root)
	}
	env := toolchainEnv(os.Environ(), DefaultGOOS, DefaultGOARCH, goworkValue(root))

	var out *os.File
	if path := os.Getenv("REPOWIKI_PROBE_OUT"); path != "" {
		if out, err = os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err != nil {
			t.Fatal(err)
		}
		defer out.Close()
	}

	t.Logf("VTAFunctionLimit = %d", VTAFunctionLimit)
	for _, m := range mods {
		r := probeModule(t, root, ex, env, m)
		t.Logf("%s: パッケージ %d、SSA の関数 %d、読み込み %.2f 秒、SSA %.3f 秒、CHA %.3f 秒（辺 %d）、VTA %.3f 秒（辺 %d）、ヒープの最大 %.0f MB、Sys %.0f MB %s",
			r.Module, r.Packages, r.SSAFunctions, r.LoadSec, r.SSASec, r.CHASec, r.CHAEdges, r.VTASec, r.VTAEdges, r.PeakHeapMB, r.SysMB, r.Error)
		if out != nil {
			b, _ := json.Marshal(r)
			out.Write(append(b, '\n'))
		}
	}
}

func probeModule(t *testing.T, root string, ex excluder, env []string, m moduleInfo) (r callGraphProbeResult) {
	r = callGraphProbeResult{Repo: root, Module: m.Dir}
	runtime.GC()
	s := startHeapSampler()
	defer func() {
		if p := recover(); p != nil {
			r.Error = fmt.Sprintf("panic: %v", p)
		}
		peak, sys := s.finish()
		r.PeakHeapMB, r.SysMB = float64(peak)/(1<<20), float64(sys)/(1<<20)
	}()

	a := &analyzer{root: root, ex: ex, fset: token.NewFileSet()}
	start := time.Now()
	pkgs, err := load(context.Background(), m.Dir, env, a.fset)
	r.LoadSec = time.Since(start).Seconds()
	if err != nil {
		r.Error = err.Error()
		return r
	}
	roots := a.basePackages(pkgs)
	r.Packages = len(roots)
	if len(roots) == 0 {
		return r
	}

	start = time.Now()
	prog, _ := a.buildProgram(roots)
	r.SSASec = time.Since(start).Seconds()

	start = time.Now()
	cg := cha.CallGraph(prog)
	r.CHASec = time.Since(start).Seconds()
	r.CHAEdges = countEdges(cg)

	funcs := ssautil.AllFunctions(prog)
	r.SSAFunctions = len(funcs)
	start = time.Now()
	vcg := vta.CallGraph(funcs, cg)
	r.VTASec = time.Since(start).Seconds()
	r.VTAEdges = countEdges(vcg)
	return r
}
