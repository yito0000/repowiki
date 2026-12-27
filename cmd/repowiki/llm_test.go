package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yito0000/repowiki/internal/platform/llm"
)

// fakeLLM は newClient を偽の Client に差し替える。fn が nil なら根拠付きのブロックを返す。
func fakeLLM(t *testing.T, fn func(*llm.UsageMonitor, llm.Request) (llm.Response, error)) *atomic.Int32 {
	t.Helper()
	var calls atomic.Int32
	old := newClient
	newClient = func(_ bool, mon *llm.UsageMonitor) llm.Client {
		return &llm.Fake{Func: func(_ context.Context, r llm.Request) (llm.Response, error) {
			calls.Add(1)
			if fn != nil {
				if resp, err := fn(mon, r); err != nil || resp.Blocks != nil {
					return resp, err
				}
			}
			if len(r.Schema) > 0 && strings.Contains(string(r.Schema), `"domain"`) {
				// ドメインの型の選択：候補をすべて一つの単位に入れる
				var s struct {
					Properties struct {
						Domain struct {
							Items struct {
								Properties struct {
									Members struct {
										Items struct {
											Enum []string `json:"enum"`
										} `json:"items"`
									} `json:"members"`
								} `json:"properties"`
							} `json:"items"`
						} `json:"domain"`
					} `json:"properties"`
				}
				json.Unmarshal(r.Schema, &s)
				raw, _ := json.Marshal(map[string]any{"domain": []map[string]any{{"slug": "core", "title": "Core", "members": s.Properties.Domain.Items.Properties.Members.Items.Enum}}})
				return llm.Response{Raw: raw, Cost: 0.1}, nil
			}
			if len(r.Schema) > 0 && strings.Contains(string(r.Schema), `"features"`) {
				// 機能への束ね：新しい対象をすべて一つの機能に入れる
				var s struct {
					Properties struct {
						Features struct {
							Items struct {
								Properties struct {
									Members struct {
										Items struct {
											Enum []string `json:"enum"`
										} `json:"items"`
									} `json:"members"`
								} `json:"properties"`
							} `json:"items"`
						} `json:"features"`
					} `json:"properties"`
				}
				json.Unmarshal(r.Schema, &s)
				raw, _ := json.Marshal(map[string]any{"features": []map[string]any{{"slug": "everything", "title": "Everything", "members": s.Properties.Features.Items.Properties.Members.Items.Enum}}})
				return llm.Response{Raw: raw, Cost: 0.1}, nil
			}
			if len(r.Schema) > 0 && strings.Contains(string(r.Schema), `"flows"`) {
				return llm.Response{Raw: fakeFlow(r.Schema), Cost: 0.1}, nil
			}
			if len(r.Schema) > 0 {
				// コンポーネントへの束ね：新しいパッケージをすべて一つのコンポーネントに入れる
				var ids []string
				for _, line := range strings.Split(r.Prompt, "\n") {
					if id, ok := strings.CutPrefix(line, "Package id="); ok {
						ids = append(ids, id)
					}
				}
				raw, _ := json.Marshal(map[string]any{"components": []map[string]any{{"slug": "all", "title": "All", "members": ids}}})
				return llm.Response{Raw: raw, Cost: 0.1}, nil
			}
			var blocks []llm.Block
			for _, target := range r.Targets {
				blocks = append(blocks, llm.Block{Kind: llm.Paragraph, Section: r.Sections[0], Target: target, Text: "About this file.", Basis: llm.Judgment, Evidence: []string{target}})
			}
			if len(r.Targets) == 0 {
				for _, section := range r.Sections {
					blocks = append(blocks, llm.Block{Kind: llm.Paragraph, Section: section, Text: "Summary.", Basis: llm.Judgment, Evidence: r.Allowed[:1]})
				}
			}
			return llm.Response{Blocks: blocks, Cost: 0.5}, nil
		}}
	}
	t.Cleanup(func() { newClient = old })
	return &calls
}

// fakeFlow は、利用の流れの応答を schema の許す値だけで作る。初めの二つの入口を順に使う流れを一つ返し、手掛かりがあれば初めの一つを挙げる。
func fakeFlow(schema json.RawMessage) json.RawMessage {
	type enum struct {
		Items struct {
			Enum       []string `json:"enum"`
			Properties struct {
				Entry struct {
					Enum []string `json:"enum"`
				} `json:"entry"`
			} `json:"properties"`
		} `json:"items"`
	}
	var s struct {
		Properties struct {
			Flows struct {
				Items struct {
					Properties struct{ Clues, Steps enum } `json:"properties"`
				} `json:"items"`
			} `json:"flows"`
		} `json:"properties"`
	}
	json.Unmarshal(schema, &s)
	clues, entries := s.Properties.Flows.Items.Properties.Clues.Items.Enum, s.Properties.Flows.Items.Properties.Steps.Items.Properties.Entry.Enum
	raw, _ := json.Marshal(map[string]any{"flows": []map[string]any{{"title": "Everyday use", "purpose": "Someone gets it done.", "clues": append([]string{}, clues[:min(len(clues), 1)]...),
		"steps": []map[string]string{{"entry": entries[0], "text": "Start here."}, {"entry": entries[1], "text": "Go on."}}}}})
	return raw
}

func fixtureRepo(t *testing.T) (string, string) {
	repo := t.TempDir()
	copyDir(t, filepath.Join("..", "..", "internal", "output", "render", "testdata", "repo"), repo)
	return repo, filepath.Join(repo, "wiki")
}

func TestRun_LLMFlagRanges(t *testing.T) {
	for _, args := range [][]string{{"--usage-limit", "150"}, {"--usage-limit", "0"}, {"--concurrency", "0"}} {
		code, _, stderr := runCLI(append([]string{"generate", ".", "--out", "wiki"}, args...)...)
		if code != 2 || !strings.Contains(stderr, args[0]) {
			t.Errorf("%v: exit %d, stderr %q", args, code, stderr)
		}
	}
}

func TestRun_LLMGenerate(t *testing.T) {
	calls := fakeLLM(t, nil)
	repo, out := fixtureRepo(t)
	code, stdout, stderr := runCLI("generate", repo, "--out", out)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if calls.Load() == 0 || !strings.Contains(stdout, "total cost $") || !strings.Contains(stdout, "not in the cache") {
		t.Errorf("calls = %d, stdout = %s", calls.Load(), stdout)
	}
	cfg, _ := os.ReadFile(filepath.Join(repo, ".repowiki", "config.yaml"))
	gi, _ := os.ReadFile(filepath.Join(repo, ".repowiki", ".gitignore"))
	if !strings.Contains(string(cfg), "language: en") || !strings.Contains(string(gi), "cache/") {
		t.Errorf("config = %q, gitignore = %q", cfg, gi)
	}
	first := snapshot(t, out)
	if !strings.Contains(first["modules/example.com/mod/pkg/core/index.md"], "Summary. Evidence: ") {
		t.Errorf("package page lacks the summary:\n%s", first["modules/example.com/mod/pkg/core/index.md"])
	}

	if idx := first["index.md"]; !strings.Contains(idx, "## Purpose") || !strings.Contains(idx, "## Contents") {
		t.Errorf("index.md lacks the product overview:\n%s", idx)
	}

	// 何も変えずに二回目：LLM を呼ばず、差分も出ない
	calls.Store(0)
	code, _, stderr = runCLI("generate", repo, "--out", out)
	if code != 0 || calls.Load() != 0 {
		t.Fatalf("second run: exit %d, calls %d: %s", code, calls.Load(), stderr)
	}
	second := snapshot(t, out)
	for k, v := range first {
		if second[k] != v {
			t.Errorf("%s changed on the second run", k)
		}
	}
}

func TestRun_LLMAuthFailure(t *testing.T) {
	calls := fakeLLM(t, func(_ *llm.UsageMonitor, r llm.Request) (llm.Response, error) {
		return llm.Response{}, fmt.Errorf("%w: Failed to authenticate: OAuth session expired and could not be refreshed", llm.ErrAuth)
	})
	repo, out := fixtureRepo(t)
	code, _, stderr := runCLI("generate", repo, "--out", out, "--concurrency", "1")
	if code != 1 || !strings.Contains(stderr, "claude auth login") {
		t.Fatalf("exit %d, stderr = %s", code, stderr)
	}
	// 最初の失敗で止まり、残りの呼び出しを始めない
	if calls.Load() != 1 {
		t.Errorf("calls = %d, want 1", calls.Load())
	}
	if _, err := os.Stat(filepath.Join(out, ".evidence.json")); err == nil {
		t.Error("the pages must not be written")
	}
}

func TestRun_LLMFailure(t *testing.T) {
	fakeLLM(t, func(_ *llm.UsageMonitor, r llm.Request) (llm.Response, error) {
		if len(r.Targets) > 0 && r.Targets[0] == "core/core.go" {
			return llm.Response{}, errors.New("boom")
		}
		return llm.Response{}, nil
	})
	repo, out := fixtureRepo(t)
	code, _, stderr := runCLI("generate", repo, "--out", out)
	// ページは書いたので、部分的な失敗の終了コード 4 になる
	if code != exitPartial || !strings.Contains(stderr, "LLM calls failed") || !strings.Contains(stderr, "files:core/core.go") {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if page := snapshot(t, out)["modules/example.com/mod/pkg/core/index.md"]; !strings.Contains(page, "has no summary because the LLM call failed") {
		t.Errorf("page must say the summary is missing:\n%s", page)
	}
}

func TestRun_LLMUsageLimit(t *testing.T) {
	repo, out := fixtureRepo(t)
	if code, _, stderr := runCLI("generate", repo, "--out", out, "--no-llm"); code != 0 {
		t.Fatal(stderr)
	}
	before := snapshot(t, out)
	fakeLLM(t, func(mon *llm.UsageMonitor, _ llm.Request) (llm.Response, error) {
		mon.Observe(llm.RateLimit{Utilization: 0.6, HasUtilization: true, ResetsAt: mustTime(t)})
		return llm.Response{}, nil
	})
	code, _, stderr := runCLI("generate", repo, "--out", out, "--concurrency", "1")
	if code != 3 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	for _, want := range []string{"usage limit reached", "usage 60%", "resets at 2027-01-15", "calls are left"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr lacks %q: %s", want, stderr)
		}
	}
	after := snapshot(t, out)
	if len(after) != len(before) {
		t.Fatalf("pages changed: %v", keys(after))
	}
	for k, v := range before {
		if after[k] != v {
			t.Errorf("%s changed although the run stopped", k)
		}
	}
}

// TestRun_LLMUsageLimitAtComponents は、コンポーネントの説明の段階で利用上限に当たったときも、
// 使用率、リセットの時刻、残りの呼び出しの数がログに出て、終了コード 3 で終わることを確かめる。
func TestRun_LLMUsageLimitAtComponents(t *testing.T) {
	repo, out := fixtureRepo(t)
	fakeLLM(t, func(mon *llm.UsageMonitor, r llm.Request) (llm.Response, error) {
		if strings.Contains(r.Prompt, "Describe the role of each component") {
			mon.Observe(llm.RateLimit{Utilization: 0.6, HasUtilization: true, ResetsAt: mustTime(t)})
		}
		return llm.Response{}, nil
	})
	code, stdout, stderr := runCLI("generate", repo, "--out", out, "--concurrency", "1")
	if code != 3 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	for _, want := range []string{"while grouping and describing the components", "usage 60%", "resets at 2027-01-15", "calls are left", "The pages were not written"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr lacks %q: %s", want, stderr)
		}
	}
	if !strings.Contains(stdout+stderr, "grouping and describing the components take up to 2 more calls") {
		t.Errorf("the first log must mention the component calls:\n%s%s", stdout, stderr)
	}
}

func TestRun_UserSettingsWarning(t *testing.T) {
	fakeLLM(t, nil)
	repo, out := fixtureRepo(t)
	code, _, stderr := runCLI("generate", repo, "--out", out, "--user-settings")
	if code != 0 || !strings.Contains(stderr, "CLAUDE.md does not regenerate") {
		t.Errorf("exit %d: %s", code, stderr)
	}
}

func mustTime(t *testing.T) (tm time.Time) {
	tm, err := time.Parse(time.RFC3339, "2027-01-15T05:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	return tm
}

// TestRun_LLMUsageLimitAtOverview は、ほかの呼び出しの後のプロダクト概要で利用上限に当たると、
// 残りの呼び出しの数にプロダクト概要の一回が数えられ、終了コード 3 でページを書かずに終わることを確かめる。
// どの種類の失敗と同時に止まっても同じである。ログの呼び出しの数には、その前に失敗した起動も含める。
func TestRun_LLMUsageLimitAtOverview(t *testing.T) {
	for name, last := range map[string]error{"クレジットの不足": llm.ErrCreditsRequired, "応答の形の誤り": llm.ErrInvalidResponse} {
		t.Run(name, func(t *testing.T) {
			repo, out := fixtureRepo(t)
			var overview atomic.Int32
			fakeLLM(t, func(mon *llm.UsageMonitor, r llm.Request) (llm.Response, error) {
				if !strings.Contains(r.Prompt, "Write the top page of the wiki") {
					return llm.Response{}, nil
				}
				if overview.Add(1) == 1 {
					return llm.Response{Cost: 0.25}, llm.ErrInvalidResponse
				}
				mon.Observe(llm.RateLimit{Utilization: 0.6, HasUtilization: true, ResetsAt: mustTime(t)})
				return llm.Response{Cost: 0.25}, last
			})
			code, stdout, stderr := runCLI("generate", repo, "--out", out, "--concurrency", "1")
			if code != 3 {
				t.Fatalf("exit %d: %s", code, stderr)
			}
			if want := "made 2 LLM calls for the product overview; cost $0.5000"; !strings.Contains(stdout, want) {
				t.Errorf("stdout lacks %q: %s", want, stdout)
			}
			for _, want := range []string{"while describing the product overview", "1 calls are left", "The pages were not written"} {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr lacks %q: %s", want, stderr)
				}
			}
			if _, err := os.Stat(filepath.Join(out, "index.md")); err == nil {
				t.Error("the pages must not be written")
			}
		})
	}
}

// TestRun_LLMVersionChange は、repowiki の版だけが変わった生成で LLM を呼ばないことを確かめる。
func TestRun_LLMVersionChange(t *testing.T) {
	calls := fakeLLM(t, nil)
	repo, out := fixtureRepo(t)
	saved := version
	t.Cleanup(func() { version = saved })
	version = "v1.1.1"
	if code, _, stderr := runCLI("generate", repo, "--out", out); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	calls.Store(0)
	version = "v1.1.2"
	code, _, stderr := runCLI("generate", repo, "--out", out)
	if code != 0 || calls.Load() != 0 {
		t.Errorf("after the version change: exit %d, calls %d: %s", code, calls.Load(), stderr)
	}
}

func TestRun_LLMOutsideSymlink(t *testing.T) {
	var mu sync.Mutex
	var prompts []string
	fakeLLM(t, func(_ *llm.UsageMonitor, r llm.Request) (llm.Response, error) {
		mu.Lock()
		prompts = append(prompts, r.Prompt)
		mu.Unlock()
		return llm.Response{}, nil
	})
	repo, secret := outsideLinkRepo(t)
	// 要約のプロンプトにはソースの本文が入る。関数の中のコメントは解析のグラフには入らず、本文を読んだときだけ現れる
	src := filepath.Join(filepath.Dir(secret), "secret.go")
	os.WriteFile(src, []byte("package core\n\nfunc secret() int {\n\treturn 1 /* SECRET-TOKEN */\n}\n"), 0o644)
	if err := os.Symlink(src, filepath.Join(repo, "core", "secret.go")); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := runCLI("generate", repo, "--out", filepath.Join(repo, "wiki"))
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if len(prompts) == 0 {
		t.Fatal("the fake LLM was not called")
	}
	for _, p := range prompts {
		if strings.Contains(p, "SECRET-TOKEN") {
			t.Errorf("a prompt contains the content of the file outside the repository:\n%s", p)
		}
	}
}

// modTimes は dir の下のファイルの内容と更新日時を返す。
func modTimes(t *testing.T, dir string) map[string]string {
	t.Helper()
	m := map[string]string{}
	filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			data, _ := os.ReadFile(p)
			m[p] = info.ModTime().String() + "\n" + string(data)
		}
		return nil
	})
	return m
}

func TestRun_DryRun(t *testing.T) {
	calls := fakeLLM(t, nil)
	repo, out := fixtureRepo(t)

	// .repowiki/ のないリポジトリ：何も呼ばず、何も書かない
	code, stdout, stderr := runCLI("generate", repo, "--out", out, "--dry-run")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	if calls.Load() != 0 {
		t.Errorf("the LLM was called %d times", calls.Load())
	}
	for _, p := range []string{filepath.Join(repo, ".repowiki"), out} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s must not be created", p)
		}
	}
	if !strings.Contains(stdout, "not in the cache") || !strings.Contains(stdout, "use cases") || !strings.Contains(stdout, "dry run: no LLM calls were made and nothing was written") {
		t.Errorf("stdout = %s", stdout)
	}

	// 一度生成した後：すべてキャッシュにあり、.repowiki/ の下は内容も更新日時も変わらない
	if code, _, stderr := runCLI("generate", repo, "--out", out); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	before := modTimes(t, filepath.Join(repo, ".repowiki"))
	n := calls.Load()
	code, stdout, stderr = runCLI("generate", repo, "--out", out, "--dry-run")
	if code != 0 || calls.Load() != n {
		t.Fatalf("exit %d, calls %d -> %d: %s", code, n, calls.Load(), stderr)
	}
	if !strings.Contains(stdout, "repowiki: 0 of ") {
		t.Errorf("stdout = %s", stdout)
	}
	after := modTimes(t, filepath.Join(repo, ".repowiki"))
	if len(before) != len(after) {
		t.Errorf("files under .repowiki changed: %d -> %d", len(before), len(after))
	}
	for p, v := range before {
		if after[p] != v {
			t.Errorf("%s changed", p)
		}
	}
}

func TestRun_DryRunWithNoLLM(t *testing.T) {
	code, _, stderr := runCLI("generate", ".", "--out", "wiki", "--dry-run", "--no-llm")
	if code != 2 || !strings.Contains(stderr, "--dry-run") || !strings.Contains(stderr, "--no-llm") {
		t.Errorf("exit %d: %s", code, stderr)
	}
}
