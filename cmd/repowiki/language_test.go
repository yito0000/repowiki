package main

import (
	"errors"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/platform/llm"
)

// 固定の文言（見出し、表の列名、決まった文、根拠の印、HTML のラベル、.repowiki/*.yaml のコメント）は language に従う。
// ja か ja- で始まる値なら日本語、それ以外なら英語で書く（Issue #15）。
// 元のリポジトリと偽の LLM の応答には日本語を入れない。出力に日本語があれば、repowiki が書いた文言である。

// japanese は、ひらがな、カタカナ、漢字と、日本語の文で使う全角の約物に一致する。
var japanese = regexp.MustCompile(`[\p{Hiragana}\p{Katakana}\p{Han}\x{3000}-\x{303F}\x{FF00}-\x{FFEF}]`)

// languageCase は、生成するリポジトリと、その生成の手順。
type languageCase struct {
	name string
	repo func(*testing.T) string
	// llm は偽の LLM の応答。nil なら fakeLLM の既定の応答を使う
	llm func(*llm.UsageMonitor, llm.Request) (llm.Response, error)
	// exit は生成の終了コード
	exit int
	// pages は、この場面で必ず出るページ。出なくなると、文言を確かめないままテストが通ってしまう
	pages []string
}

var languageCases = []languageCase{
	{
		name: "library",
		repo: func(t *testing.T) string { repo, _ := fixtureRepo(t); return repo },
		pages: []string{"index.md", "design/architecture.md", "design/build-deploy.md", "design/release.md", "design/testing.md",
			"modules/example.com/mod/index.md", "modules/example.com/mod/pkg/core/index.md"},
	},
	{
		name: "library with failed summaries",
		repo: func(t *testing.T) string { repo, _ := fixtureRepo(t); return repo },
		llm: func(_ *llm.UsageMonitor, r llm.Request) (llm.Response, error) {
			if len(r.Schema) > 0 {
				return llm.Response{}, nil // 束ねには既定の応答を使う
			}
			return llm.Response{}, errors.New("boom")
		},
		exit:  exitPartial,
		pages: []string{"modules/example.com/mod/index.md", "modules/example.com/mod/pkg/core/index.md"},
	},
	{
		name: "service",
		repo: serviceRepo,
		pages: []string{"index.md", "design/api.md", "design/architecture.md", "design/build-deploy.md", "design/business-logic.md",
			"design/database.md", "design/domain-model.md", "design/infrastructure.md", "design/release.md", "design/testing.md",
			"design/usage-flows.md", "design/usecases.md", "reference/index.md", "reference/everything.md", "reference/unsorted.md"},
	},
	{
		name:  "routers and interface handlers",
		repo:  func(t *testing.T) string { return appRepo(t, "httpapi") },
		pages: []string{"design/api.md", "design/usecases.md"},
	},
	{
		name:  "command with a deep call graph",
		repo:  func(t *testing.T) string { return appRepo(t, "orders") },
		pages: []string{"design/database.md", "design/usecases.md"},
	},
}

// TestLanguage_English は、language が ja でない wiki と、その HTML と、一覧のファイルのコメントに、日本語が一つも出ないことを確かめる。
// 文言を訳さずに落としても通らないよう、ページの一覧とブロックの並びは日本語の wiki と同じであることも確かめる。
func TestLanguage_English(t *testing.T) {
	for _, tc := range languageCases {
		t.Run(tc.name, func(t *testing.T) {
			ja := generateIn(t, tc, "ja")
			for _, p := range tc.pages {
				if _, ok := ja.wiki[p]; !ok {
					t.Fatalf("the fixture does not produce %s; pages = %v", p, pageNames(ja.wiki))
				}
			}
			// language を書かない設定は en になり、設定ファイルは生成が書き出す
			en := generateIn(t, tc, "")
			reportJapanese(t, "wiki", en.wiki)
			reportJapanese(t, ".repowiki", en.lists)
			reportJapanese(t, "site", en.site)
			if html := en.site["index.html"]; !strings.Contains(html, `<html lang="en">`) {
				t.Errorf("index.html does not declare English: %.60q", html)
			}
			if l := japanese.FindString(en.htmlLog); l != "" {
				t.Errorf("repowiki html reports in Japanese: %s", en.htmlLog)
			}
			compareShape(t, ja, en)
		})
	}

	t.Run("a language without its own labels", func(t *testing.T) {
		fr := generateIn(t, languageCases[0], "fr")
		reportJapanese(t, "wiki", fr.wiki)
		reportJapanese(t, "site", fr.site)
	})

	for _, lang := range []string{"ja", "ja-JP"} {
		t.Run(lang+" keeps the Japanese labels", func(t *testing.T) {
			out := generateIn(t, languageCases[0], lang)
			for _, want := range []struct{ file, text string }{
				{"index.md", "## 目次"},
				{"design/release.md", "# 構成管理とリリース"},
				{"design/testing.md", "# テスト設計"},
				{"modules/example.com/mod/pkg/core/index.md", "Summary. 根拠："},
			} {
				if !strings.Contains(out.wiki[want.file], want.text) {
					t.Errorf("%s lacks %q:\n%s", want.file, want.text, out.wiki[want.file])
				}
			}
			if html := out.site["index.html"]; !strings.Contains(html, `<html lang="ja">`) || !strings.Contains(html, "ページの一覧") || !strings.Contains(html, "LLM の判断") {
				t.Errorf("index.html lacks the Japanese labels:\n%s", html)
			}
			if c := out.lists["components.yaml"]; !strings.Contains(c, "コンポーネント") {
				t.Errorf("components.yaml lacks the Japanese comment:\n%s", c)
			}
		})
	}
}

// languageOutput は、一つの言語で生成した結果。どれもファイルの名前から中身への対応。
type languageOutput struct {
	wiki    map[string]string // --out の下
	lists   map[string]string // .repowiki/ の直下の *.yaml
	site    map[string]string // html が書いた *.html
	htmlLog string            // html の標準エラー出力
}

// generateIn は tc のリポジトリを language で生成し、HTML も書き出す。language が空なら設定ファイルを置かない。
func generateIn(t *testing.T, tc languageCase, language string) languageOutput {
	t.Helper()
	fakeLLM(t, tc.llm)
	repo := tc.repo(t)
	if language != "" {
		writeFiles(t, repo, map[string]string{".repowiki/config.yaml": "language: " + language + "\n"})
	}
	out, site := filepath.Join(repo, "wiki"), filepath.Join(repo, "site")
	if code, _, stderr := runCLI("generate", repo, "--out", out); code != tc.exit {
		t.Fatalf("generate: exit %d, want %d: %s", code, tc.exit, stderr)
	}
	// 一覧に足していない公開 API を --frozen で生成すると、未分類のページに載る
	writeFiles(t, repo, map[string]string{"added/added.go": "// Package added came later.\npackage added\n\n// Added is new.\nfunc Added() {}\n"})
	if code, _, stderr := runCLI("generate", repo, "--out", out, "--frozen"); code != tc.exit {
		t.Fatalf("generate --frozen: exit %d, want %d: %s", code, tc.exit, stderr)
	}
	res := languageOutput{wiki: snapshot(t, out), lists: map[string]string{}, site: map[string]string{}}
	for name, text := range snapshot(t, filepath.Join(repo, ".repowiki")) {
		if path.Dir(name) == "." && path.Ext(name) == ".yaml" {
			res.lists[name] = text
		}
	}

	// 手で足した段落には、根拠の一覧にない記述の印が付く
	index := filepath.Join(out, "index.md")
	if err := os.WriteFile(index, []byte(res.wiki["index.md"]+"\nA hand-written paragraph.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := runCLI("html", repo, "--out", out, "--dest", site)
	if code != 0 || !strings.Contains(stderr, "index.md: 1 blocks") {
		t.Fatalf("html: exit %d: %s", code, stderr)
	}
	res.htmlLog = stderr
	for name, text := range snapshot(t, site) {
		if path.Ext(name) == ".html" {
			res.site[name] = text
		}
	}
	return res
}

// reportJapanese は、日本語を含む行をファイルごとに報告する。
func reportJapanese(t *testing.T, where string, files map[string]string) {
	t.Helper()
	if len(files) == 0 {
		t.Errorf("%s has no files", where)
	}
	for _, name := range sortedKeys(files) {
		var lines []string
		for _, l := range strings.Split(files[name], "\n") {
			if japanese.MatchString(l) {
				lines = append(lines, strings.TrimSpace(l))
			}
		}
		if len(lines) > 0 {
			t.Errorf("%s/%s has %d lines with Japanese text:\n\t%s", where, name, len(lines), strings.Join(lines, "\n\t"))
		}
	}
}

// compareShape は、二つの言語の wiki のページの一覧、ブロックの並び、HTML の根拠のリンクの数が同じことを確かめる。
func compareShape(t *testing.T, ja, en languageOutput) {
	t.Helper()
	if j, e := pageNames(ja.wiki), pageNames(en.wiki); !slices.Equal(j, e) {
		t.Errorf("pages differ by language\nja: %v\nen: %v", j, e)
	}
	for _, p := range pageNames(ja.wiki) {
		if path.Ext(p) != ".md" {
			continue
		}
		j, e := block.Parse(ja.wiki[p]), block.Parse(en.wiki[p])
		if len(j) != len(e) {
			t.Errorf("%s: %d blocks in Japanese, %d in English", p, len(j), len(e))
			continue
		}
		for i := range j {
			if !sameShape(j[i], e[i]) {
				t.Errorf("%s: block %d differs in shape\nja: %s\nen: %s", p, i, j[i].Markdown(), e[i].Markdown())
			}
		}
	}
	const basisLinks = `class="basis-links"`
	total := 0
	for _, p := range pageNames(ja.site) {
		j, e := strings.Count(ja.site[p], basisLinks), strings.Count(en.site[p], basisLinks)
		if j != e {
			t.Errorf("%s: %d basis links in Japanese, %d in English", p, j, e)
		}
		total += j
	}
	if total == 0 && len(ja.site) > 0 && strings.Contains(strings.Join(values(ja.wiki), ""), " 根拠：") {
		t.Error("no basis links in the Japanese site")
	}
}

// sameShape は、二つのブロックの種類、見出しの深さ、セルの数と、空かどうかが同じことを返す。
func sameShape(a, b block.Block) bool {
	if a.Kind != b.Kind || a.Level != b.Level || a.Header != b.Header || (a.Text == "") != (b.Text == "") || len(a.Cells) != len(b.Cells) {
		return false
	}
	for i := range a.Cells {
		if (a.Cells[i] == "") != (b.Cells[i] == "") {
			return false
		}
	}
	return true
}

func values(m map[string]string) []string {
	var out []string
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// appRepo は、スナップショットのテストと同じ testdata/apps のアプリを、apps と stubs の並びを保って写す。
func appRepo(t *testing.T, app string) string {
	t.Helper()
	base := t.TempDir()
	copyDir(t, filepath.Join("testdata", "stubs"), filepath.Join(base, "stubs"))
	repo := filepath.Join(base, "apps", app)
	copyDir(t, filepath.Join("testdata", "apps", app), repo)
	return repo
}

// serviceRepo は describedRepo に、文書の方針、外部キー、ビルドの手順、展開しない IaC の定義、
// 形の違う git のタグを足し、設計書の決まった文が広く出るリポジトリを作る。
func serviceRepo(t *testing.T) string {
	t.Helper()
	repo := describedRepo(t)
	writeFiles(t, repo, map[string]string{
		"README.md": "# Shop\n\n## Branches\n\nWe use GitHub Flow.\n\n## Release\n\nPush a tag to release.\n\n" +
			"## Compatibility\n\nWe follow semver.\n\n## Testing\n\nWrite table-driven tests.\n",
		"db/schema.sql": "CREATE TABLE `customers` (\n  `id` BIGINT NOT NULL,\n  PRIMARY KEY (`id`)\n) ENGINE=InnoDB COMMENT='buyers';\n" +
			"CREATE TABLE `orders` (\n  `id` BIGINT NOT NULL,\n  `customer_id` BIGINT NOT NULL,\n  `code` VARCHAR(20) DEFAULT 'x',\n" +
			"  PRIMARY KEY (`id`),\n  UNIQUE KEY `uq_code` (`code`),\n  KEY `ix_customer` (`customer_id`),\n" +
			"  CONSTRAINT `fk_customer` FOREIGN KEY (`customer_id`) REFERENCES `customers` (`id`)\n) ENGINE=InnoDB;\n",
		"Makefile":   "build: generate\n\tgo build ./...\n\ngenerate:\n\tgo generate ./...\n",
		"Dockerfile": "FROM golang:1.27 AS build\nCOPY . .\nRUN go build -o /shop .\n\nFROM scratch\nCOPY --from=build /shop /shop\nEXPOSE 8080\nENTRYPOINT [\"/shop\"]\n",
		".github/workflows/release.yml": "name: release\non:\n  push:\n    tags: ['v*']\n    branches-ignore: [wip]\njobs:\n  image:\n    runs-on: ubuntu-latest\n" +
			"    environment: production\n    steps:\n      - run: make build\n      - run: docker build -t shop .\n      - run: gh release create \"$GITHUB_REF_NAME\"\n",
		"infra/main.tf": "variable \"n\" {}\n\nresource \"aws_s3_bucket\" \"receipts\" {\n  bucket = \"receipts\"\n}\n\n" +
			"resource \"aws_instance\" \"web\" {\n  count = var.n\n  ami = \"a\"\n}\n\nmodule \"vpc\" {\n  source = \"terraform-aws-modules/vpc/aws\"\n}\n",
		"chart/Chart.yaml":                "apiVersion: v2\nname: shop\nversion: 0.1.0\n",
		"chart/templates/deployment.yaml": "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: {{ .Release.Name }}\n",
	})
	for _, args := range [][]string{
		{"init", "-q"}, {"add", "."}, {"commit", "-q", "-m", "init"},
		{"tag", "v1.0.0"}, {"tag", "1.1.0"}, {"tag", "tools/v0.1.0"}, {"tag", "nightly"},
	} {
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false", "-c", "core.hooksPath="}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return repo
}
