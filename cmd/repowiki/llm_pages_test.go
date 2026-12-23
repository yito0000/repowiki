package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/platform/llm"
)

// describedRepo は、LLM が説明するものを一通り持つリポジトリを作る。
// エンドポイント、ドメインの型、規則の候補、ユースケース、テーブル、CI のジョブ、インフラのリソース、テーブル駆動テストがある。
func describedRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	for rel, body := range map[string]string{
		"go.mod": "module example.com/shop\n\ngo 1.22\n",
		"main.go": `package main

import (
	"net/http"

	"example.com/shop/order"
)

func main() {
	http.HandleFunc("/orders", list)
	http.HandleFunc("GET /orders/{id}", show)
	http.ListenAndServe(":8080", nil)
}

func list(w http.ResponseWriter, r *http.Request) {
	o := order.Order{Amount: 1}
	if err := o.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
}

func show(w http.ResponseWriter, r *http.Request) {}
`,
		"order/order.go": `// Package order has the orders.
package order

import "errors"

// Order is an order.
type Order struct{ Amount int }

// Validate rejects an order without an amount.
func (o Order) Validate() error {
	if o.Amount <= 0 {
		return errors.New("no amount")
	}
	return nil
}
`,
		"order/order_test.go": `package order

import "testing"

func TestValidate(t *testing.T) {
	tests := []struct {
		name   string
		amount int
		ok     bool
	}{
		{"zero", 0, false},
		{"one", 1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := (Order{Amount: tt.amount}).Validate(); (err == nil) != tt.ok {
				t.Fatal(err)
			}
		})
	}
}
`,
		"db/schema.sql":            "CREATE TABLE `orders` (\n  `id` BIGINT NOT NULL,\n  PRIMARY KEY (`id`)\n) ENGINE=InnoDB;\n",
		".github/workflows/ci.yml": "name: ci\non: push\njobs:\n  build:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go build ./...\n",
		"infra/main.tf":            "resource \"aws_s3_bucket\" \"receipts\" {\n  bucket = \"receipts\"\n}\n",
	} {
		p := filepath.Join(repo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return repo
}

// TestGenerate_LLMDescriptionsOnPages は、LLM が書いた説明が種類ごとに決まったページに載ることを確かめる。
// 偽の LLM は節と対象の入った文を返すので、どれか一つを渡し忘れても、ほかの説明と取り違えても落ちる。
func TestGenerate_LLMDescriptionsOnPages(t *testing.T) {
	var overview string
	fakeLLM(t, func(_ *llm.UsageMonitor, r llm.Request) (llm.Response, error) {
		if strings.Contains(r.Prompt, "Write the top page of the wiki") {
			overview = r.Prompt
		}
		var blocks []llm.Block
		for _, target := range r.Targets {
			ev := r.Allowed[:1]
			if r.Sections[0] == "flow" {
				ev = r.Allowed // 流れの説明は、渡された型と規則をすべて根拠に挙げる
			}
			blocks = append(blocks, llm.Block{Kind: llm.Paragraph, Section: r.Sections[0], Target: target,
				Text: "LLM " + r.Sections[0] + " of " + target, Basis: llm.Judgment, Evidence: ev})
		}
		// 対象のない呼び出しと束ねには、fakeLLM の既定の応答を使う
		return llm.Response{Blocks: blocks}, nil
	})
	repo := describedRepo(t)
	out := filepath.Join(repo, "wiki")
	if code, _, stderr := runCLI("generate", repo, "--out", out); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	pages := snapshot(t, out)
	for _, tt := range []struct{ name, page, want string }{
		{"コンポーネント", "design/architecture.md", "LLM role of component:all"},
		{"CI のジョブ", "design/build-deploy.md", "LLM produces of .github/workflows/ci.yml#jobs.build"},
		{"テーブル", "design/database.md", "LLM purpose of db:db/schema.sql#public.orders"},
		{"インフラのリソース", "design/infrastructure.md", "LLM role of infra#aws_s3_bucket.receipts"},
		{"機能", "reference/everything.md", "LLM purpose of feature:everything"},
		{"ドメインの型", "design/domain-model.md", "LLM role of example.com/shop/order#Order"},
		{"ユースケース", "design/usecases.md", "LLM flow of http:example.com/shop#main ANY /orders"},
		{"流れの説明から型と規則へのリンク", "design/usecases.md", "LLM flow of http:example.com/shop#main ANY /orders (domain types: [`Order`](domain-model.md#order); rules: [`order.Order.Validate`](business-logic.md#orderordervalidate)) Evidence: "},
		{"型の登場しない流れの説明", "design/usecases.md", "LLM flow of http:example.com/shop#main GET /orders/{id} Evidence: "},
		{"ユースケースから型へのリンク", "design/usecases.md", "- Domain types involved: [`Order`](domain-model.md#order)\n"},
		{"ユースケースから規則へのリンク", "design/usecases.md", "- Rules applied: [`order.Order.Validate`](business-logic.md#orderordervalidate)\n"},
		{"型からユースケースへのリンク", "design/domain-model.md", "- Use cases that involve this type: [ANY /orders](usecases.md#any-orders)\n"},
		{"利用の流れ", "design/usage-flows.md", "## Everyday use\n\nSomeone gets it done."},
		{"ビジネスの規則", "design/business-logic.md", "LLM rule of example.com/shop/order#Order.Validate"},
		{"テストのケース", "modules/example.com/shop/pkg/order/index.md", "LLM cases of test:example.com/shop/order#TestValidate"},
		{"処理の流れの概要", "index.md", "### Authentication and authorization\n\nSummary. Evidence: [`example.com/shop`](../go.mod#L1)\n\n- For details, see [API specification](design/api.md)."},
		{"処理の流れの概要から利用の流れへのリンク", "index.md", "- For details, see [Usage flows](design/usage-flows.md), [Use cases](design/usecases.md), [Business logic](design/business-logic.md)."},
		{"処理の流れの概要からデータベースへのリンク", "index.md", "- For details, see [Database design](design/database.md)."},
		{"エンドポイント", "design/api.md", "LLM io of http:example.com/shop#main ANY /orders"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(pages[tt.page], tt.want) {
				t.Errorf("%s lacks %q:\n%s", tt.page, tt.want, pages[tt.page])
			}
		})
	}

	t.Run("プロダクト概要の入力に、入口を登録する関数と、パッケージ、テーブル、ユースケースの説明が入る", func(t *testing.T) {
		for _, want := range []string{
			`http.HandleFunc("GET /orders/{id}", show)`,
			"Package id=example.com/shop/order\n",
			"orders: LLM purpose of db:db/schema.sql#public.orders",
			"LLM flow of http:example.com/shop#main ANY /orders",
		} {
			if !strings.Contains(overview, want) {
				t.Errorf("the input lacks %q:\n%s", want, overview)
			}
		}
	})

	t.Run("--frozen で機能の一覧に足さなかった公開 API は未分類のページに載る", func(t *testing.T) {
		if err := os.WriteFile(filepath.Join(repo, "order", "refund.go"), []byte("package order\n\n// Refund refunds an order.\nfunc Refund() {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if code, _, stderr := runCLI("generate", repo, "--out", out, "--frozen"); code != 0 {
			t.Fatalf("exit %d: %s", code, stderr)
		}
		if page := snapshot(t, out)["reference/unsorted.md"]; !strings.Contains(page, "Refund") {
			t.Errorf("reference/unsorted.md lacks Refund:\n%s", page)
		}
	})
}

// TestGenerate_DomainUseCasesFollowDepth は、型の節に並べるユースケースも、設定した深さまでで決まることを確かめる。
// list は Order を使う Validate を 2 段めで呼ぶので、深さ 1 では Order に登場するユースケースがない。
func TestGenerate_DomainUseCasesFollowDepth(t *testing.T) {
	fakeLLM(t, nil)
	repo := describedRepo(t)
	out := filepath.Join(repo, "wiki")
	const link = "Use cases that involve this type: [ANY /orders]"
	for _, tt := range []struct {
		depth string
		want  bool
	}{{"1", false}, {"2", true}} {
		writeFiles(t, repo, map[string]string{".repowiki/config.yaml": "sequence_max_depth: " + tt.depth + "\n"})
		if code, _, stderr := runCLI("generate", repo, "--out", out); code != 0 {
			t.Fatalf("exit %d: %s", code, stderr)
		}
		page := snapshot(t, out)["design/domain-model.md"]
		if !strings.Contains(page, "### Order\n") {
			t.Fatalf("depth %s: the page has no section for Order:\n%s", tt.depth, page)
		}
		if got := strings.Contains(page, link); got != tt.want {
			t.Errorf("depth %s: link = %v, want %v:\n%s", tt.depth, got, tt.want, page)
		}
	}
}
