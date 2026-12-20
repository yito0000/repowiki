package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/platform/llm"
)

// TestGenerate_OverviewSeesAuthAppliedByCaller は、ルートを登録する関数の外で掛けた認証も、プロダクト概要の入力に入ることを確かめる。
// テストからの呼び出しは、アプリケーションの処理ではないので入らない。
func TestGenerate_OverviewSeesAuthAppliedByCaller(t *testing.T) {
	var overview string
	fakeLLM(t, func(_ *llm.UsageMonitor, r llm.Request) (llm.Response, error) {
		if strings.Contains(r.Prompt, "Write the top page of the wiki") {
			overview = r.Prompt
		}
		return llm.Response{}, nil
	})
	repo := t.TempDir()
	writeFiles(t, repo, map[string]string{
		"go.mod": "module example.com/shop\n\ngo 1.22\n",
		"main.go": `package main

import (
	"net/http"

	"example.com/shop/auth"
	"example.com/shop/orders"
)

func main() {
	http.ListenAndServe(":8080", auth.Require(orders.Routes()))
}
`,
		"auth/auth.go": `// Package auth checks who sent a request.
package auth

import "net/http"

// Require rejects a request without a token.
func Require(next http.Handler) http.Handler { return next }
`,
		"orders/orders.go": `// Package orders serves the orders.
package orders

import "net/http"

// Routes registers the routes.
func Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders", list)
	return mux
}

func list(w http.ResponseWriter, r *http.Request) {}
`,
		"orders/orders_test.go": `package orders

import "testing"

func TestRoutes(t *testing.T) { newServer() }

func newServer() { Routes() }
`,
	})
	if code, stdout, stderr := runCLI("generate", repo, "--out", filepath.Join(repo, "wiki")); code != 0 {
		t.Fatalf("exit %d: %s%s", code, stdout, stderr)
	}
	for _, want := range []string{"auth.Require(orders.Routes())", "\nPackage id=example.com/shop/auth\n"} {
		if !strings.Contains(overview, want) {
			t.Errorf("the input lacks %q:\n%s", want, overview)
		}
	}
	if strings.Contains(overview, "newServer") {
		t.Errorf("a caller in a test must not be in the input:\n%s", overview)
	}
}
