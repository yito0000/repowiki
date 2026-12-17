//go:build claudeprobe

package claudecode

// TestRecordStreams は本物の claude を起動し、その stdout（stream-json）、stderr、終了コードを
// testdata/streams/ に書き出す。replay_test.go は、この記録を偽の claude に流させて Complete の判定を確かめる。
// claude の出力の形を手で書いて推測すると、本物と食い違う（unifiedWindows、credits_required、空の stderr）。
// 新しい形に対応するときは、まずここに場面を足して記録し、記録をテストに使う。
//
//	REPOWIKI_RECORD=1 go test -tags claudeprobe -run TestRecordStreams -v ./internal/platform/llm/claudecode/
//
// 記録は公開されるので、書き出す前に scrubStream で作業ディレクトリ、セッションの ID、利用者の情報を消す。
// 書き出した後に git diff で中身を読んでからコミットする。

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/yito0000/repowiki/internal/platform/llm"
)

type recordScene struct {
	name string
	req  llm.Request
	// env は claude の環境を書き換える。nil なら repowiki と同じ環境で起動する。
	env func(t *testing.T) []string
}

func recordScenes() []recordScene {
	model := probeEnvOr("REPOWIKI_PROBE_MODEL", "claude-haiku-5-5")
	return []recordScene{
		{
			// ログインでの成功。rate_limit_event の unifiedWindows と、本文に入った credits_required の文字列を含む
			name: "ok-subscription",
			req: llm.Request{
				Stage: llm.StageSummary, Model: model, Budget: 0.5,
				Prompt: "次の Go のコードを一文で説明してください。説明の本文には、識別子 credits_required をそのまま書いてください。根拠には p#Run を使ってください。\n\n" +
					"// Run は、拒否の理由が credits_required なら止める。\nfunc Run(reason string) bool { return reason == \"credits_required\" }",
				Sections: []string{"overview"},
				Allowed:  []string{"p#Run"},
			},
		},
		{
			// ログインしていない。CLAUDE_CONFIG_DIR を空のディレクトリに向け、認証の環境変数を外す
			name: "not-logged-in",
			req:  llm.Request{Stage: llm.StageSummary, Model: model, Prompt: "hello", Sections: []string{"overview"}, Allowed: []string{"p#Run"}},
			env: func(t *testing.T) []string {
				var env []string
				for _, kv := range os.Environ() {
					k, _, _ := bytesCut(kv)
					switch k {
					case "ANTHROPIC_API_KEY", "CLAUDE_CODE_OAUTH_TOKEN", "CLAUDE_CONFIG_DIR":
						continue
					}
					env = append(env, kv)
				}
				return append(env, "CLAUDE_CONFIG_DIR="+t.TempDir())
			},
		},
	}
}

func bytesCut(kv string) (string, string, bool) {
	for i := 0; i < len(kv); i++ {
		if kv[i] == '=' {
			return kv[:i], kv[i+1:], true
		}
	}
	return kv, "", false
}

func TestRecordStreams(t *testing.T) {
	if os.Getenv("REPOWIKI_RECORD") != "1" {
		t.Skip("REPOWIKI_RECORD=1 のときだけ記録する（費用がかかる）")
	}
	dir := filepath.Join("testdata", "streams")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, sc := range recordScenes() {
		t.Run(sc.name, func(t *testing.T) {
			c := &Client{}
			work := t.TempDir()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			cmd := exec.CommandContext(ctx, probeCommand(), c.Args(sc.req)...)
			cmd.Dir = work
			if sc.env != nil {
				cmd.Env = sc.env(t)
			}
			cmd.Stdin = bytes.NewReader([]byte(sc.req.Prompt))
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			code := 0
			if err := cmd.Run(); err != nil {
				var ee *exec.ExitError
				if !errors.As(err, &ee) {
					t.Fatal(err)
				}
				code = ee.ExitCode()
			}
			home, _ := os.UserHomeDir()
			out := scrubStream(stdout.Bytes(), []string{work, home})
			writeRecord(t, filepath.Join(dir, sc.name+".jsonl"), out)
			writeRecord(t, filepath.Join(dir, sc.name+".stderr"), scrubPaths(stderr.Bytes(), []string{work, home}))
			writeRecord(t, filepath.Join(dir, sc.name+".exit"), []byte(strconv.Itoa(code)+"\n"))
			t.Logf("%s: exit %d, %d bytes of stdout", sc.name, code, len(out))
		})
	}
}

func writeRecord(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// scrubbedKeys は、記録から値を消すキー。作業ディレクトリ、セッション、利用者とその組織を指す。
var scrubbedKeys = map[string]bool{
	"cwd": true, "session_id": true, "uuid": true, "parent_tool_use_id": true, "request_id": true, "id": true,
	"email": true, "account": true, "organization": true, "organization_id": true, "account_uuid": true, "user_id": true,
	"signature": true,
}

// initKeys は、system の init の行に残すキー。ほかのキーは起動した環境（パス、プラグイン、起動の計時）を写すだけで、
// repowiki はどれも読まない。
var initKeys = []string{"type", "subtype", "claude_code_version", "model", "apiKeySource", "permissionMode", "output_style"}

func keepKeys(m map[string]any, keys []string) map[string]any {
	out := map[string]any{}
	for _, k := range keys {
		if v, ok := m[k]; ok {
			out[k] = v
		}
	}
	return out
}

// scrubStream は stream-json の各行の、scrubbedKeys の値を "<scrubbed>" に替え、残った paths を消す。
// JSON でない行は paths だけを消す。
func scrubStream(b []byte, paths []string) []byte {
	var out bytes.Buffer
	for _, line := range bytes.Split(bytes.TrimRight(b, "\n"), []byte("\n")) {
		var v any
		if err := json.Unmarshal(line, &v); err == nil {
			if m, ok := v.(map[string]any); ok && m["type"] == "system" && m["subtype"] == "init" {
				v = keepKeys(m, initKeys)
			}
			var enc bytes.Buffer
			e := json.NewEncoder(&enc)
			e.SetEscapeHTML(false)
			if err := e.Encode(scrubValue(v)); err == nil {
				line = bytes.TrimRight(enc.Bytes(), "\n")
			}
		}
		out.Write(scrubPaths(line, paths))
		out.WriteByte('\n')
	}
	return out.Bytes()
}

func scrubValue(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			if scrubbedKeys[k] {
				x[k] = "<scrubbed>"
				continue
			}
			x[k] = scrubValue(e)
		}
	case []any:
		for i, e := range x {
			x[i] = scrubValue(e)
		}
	}
	return v
}

func scrubPaths(b []byte, paths []string) []byte {
	for _, p := range paths {
		if p == "" {
			continue
		}
		for _, form := range []string{p, filepath.ToSlash(p), jsonEscaped(p)} {
			b = bytes.ReplaceAll(b, []byte(form), []byte("<path>"))
		}
	}
	return b
}

func jsonEscaped(s string) string {
	b, _ := json.Marshal(s)
	return string(b[1 : len(b)-1])
}
