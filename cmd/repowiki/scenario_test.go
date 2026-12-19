package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// シナリオのテストは、testdata/apps のアプリに generate --no-llm を当て、代表的な結果を意味の単位の集合で比べる。
// 図の別名、根拠のハッシュ、行番号は比べないので、付け直しだけの変化では落ちず、意味の変化だけで落ちる。
// 期待はこのファイルに書き、Acceptance-Pinned の trailer で承認する。変えるには人間がもう一度承認する。
// 生成のどこかが変わったことは、TestSnapshot が知らせる。

// TestScenarioHTTPAPIEndpoints は、httpapi のエンドポイント（メソッドとパス）の集合を固める。
func TestScenarioHTTPAPIEndpoints(t *testing.T) {
	out := generateScenario(t, "httpapi")
	var ev struct {
		Blocks []struct {
			Evidence []struct{ ID string }
		}
	}
	readScenarioJSON(t, filepath.Join(out, ".evidence.json"), &ev)
	var got []string
	for _, b := range ev.Blocks {
		for _, e := range b.Evidence {
			// ID は "http:<パッケージ>#<関数> <メソッド> <パス>"。登録した関数は比べない
			if rest, ok := strings.CutPrefix(e.ID, "http:"); ok {
				_, endpoint, _ := strings.Cut(rest, " ")
				got = append(got, endpoint)
			}
		}
	}
	compareSet(t, "endpoints", got, []string{
		"ANY /",
		"GET /healthz",
		"GET /orders",
		"POST /orders",
		"ANY /legacy/*",
		"ANY /legacy/orders",
	})
}

// TestScenarioOrdersSeedUsecase は、orders の cmd/seed から始まるユースケースの図の、参加者と呼び出しの集合を固める。
func TestScenarioOrdersSeedUsecase(t *testing.T) {
	out := generateScenario(t, "orders")
	var dg struct {
		Diagrams []struct {
			Page  string
			Nodes []struct{ Alias, ID, Label string }
			Lines []struct{ Text string }
		}
	}
	readScenarioJSON(t, filepath.Join(out, ".diagrams.json"), &dg)
	const entry = "entry:example.com/orders/cmd/seed#main"
	arrow := regexp.MustCompile(`^\s*(\w+)-{1,2}>>(\w+):`)
	for _, d := range dg.Diagrams {
		labels, found := map[string]string{}, false
		for _, n := range d.Nodes {
			labels[n.Alias] = n.Label
			found = found || (d.Page == "design/usecases.md" && n.ID == entry)
		}
		if !found {
			continue
		}
		var participants, calls []string
		for _, l := range labels {
			participants = append(participants, l)
		}
		for _, l := range d.Lines {
			if m := arrow.FindStringSubmatch(l.Text); m != nil {
				calls = append(calls, labels[m[1]]+" -> "+labels[m[2]])
			}
		}
		compareSet(t, "participants", participants, []string{
			"main (cmd/seed)",
			"seed.main",
			"context.Background",
			"sql.Open",
			"seed.Seeder.Run",
			"seed.Quiet.Helper",
			"seed.Quiet.Logf",
			"store.Store.AddCustomer",
			"store.Store.AddOrder",
			"sql.DB.ExecContext",
			"log.Fatal",
			"os.Getenv",
		})
		compareSet(t, "calls", calls, []string{
			"main (cmd/seed) -> seed.main",
			"seed.main -> context.Background",
			"seed.main -> sql.Open",
			"seed.main -> seed.Seeder.Run",
			"seed.main -> log.Fatal",
			"seed.main -> os.Getenv",
			"seed.Seeder.Run -> seed.Quiet.Helper",
			"seed.Seeder.Run -> seed.Quiet.Logf",
			"seed.Seeder.Run -> store.Store.AddCustomer",
			"seed.Seeder.Run -> store.Store.AddOrder",
			"store.Store.AddCustomer -> sql.DB.ExecContext",
			"store.Store.AddOrder -> sql.DB.ExecContext",
		})
		return
	}
	t.Fatalf("design/usecases.md has no diagram starting at %s", entry)
}

// generateScenario は testdata/apps/<app> を一時ディレクトリに写して generate --no-llm を当て、出力先を返す。
func generateScenario(t *testing.T, app string) string {
	t.Helper()
	base := t.TempDir()
	copyDir(t, filepath.Join("testdata", "stubs"), filepath.Join(base, "stubs"))
	repo := filepath.Join(base, "apps", app)
	copyDir(t, filepath.Join("testdata", "apps", app), repo)
	out := filepath.Join(repo, "wiki")
	if code, _, stderr := runCLI("generate", repo, "--out", out, "--no-llm"); code != 0 {
		t.Fatalf("generate --no-llm: exit %d: %s", code, stderr)
	}
	return out
}

func readScenarioJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// compareSet は got と want を集合として比べ、足りないものと余計なものを報告する。
func compareSet(t *testing.T, what string, got, want []string) {
	t.Helper()
	g, w := map[string]bool{}, map[string]bool{}
	for _, s := range got {
		g[s] = true
	}
	for _, s := range want {
		w[s] = true
	}
	var missing, extra []string
	for s := range w {
		if !g[s] {
			missing = append(missing, s)
		}
	}
	for s := range g {
		if !w[s] {
			extra = append(extra, s)
		}
	}
	slices.Sort(missing)
	slices.Sort(extra)
	if len(missing) > 0 || len(extra) > 0 {
		t.Errorf("%s changed; a human must re-approve the expectation in scenario_test.go\nmissing: %q\nextra:   %q", what, missing, extra)
	}
}
