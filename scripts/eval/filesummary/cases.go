package main

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/platform/llm"
)

// CaseSet は評価の入力の一覧。ソースは持たず、コミットとパスだけを持つ。
type CaseSet struct {
	// Commit は入力にするソースのコミット。ここを変えると別の評価になる。
	Commit   string `json:"commit"`
	Language string `json:"language"`
	Seed     uint64 `json:"seed"`
	Cases    []Case `json:"cases"`
}

// Case は一回のファイル要約の呼び出し。
type Case struct {
	ID    string   `json:"id"`
	Files []string `json:"files"`
	// Tags の先頭は大きさの層。
	Tags  []string `json:"tags"`
	Lines int      `json:"lines"`
	// Tokens はプロンプトの長さからの見積もり（バイト数の 4 分の 1）。
	Tokens int `json:"tokens"`
	// PromptSHA は選んだ時点のプロンプトのハッシュ。プロンプトを変える評価では、変わってよい。
	PromptSHA string `json:"prompt_sha"`
}

// stratum は層の名前。小さなファイルをまとめた組は、大きさによらず別の層にする。
func stratum(r llm.Request) string {
	n := sourceLines(r)
	switch {
	case len(r.Targets) > 1:
		return "組"
	case n < 150:
		return "小（150行未満）"
	case n < 350:
		return "中（150〜349行）"
	default:
		return "大（350行以上）"
	}
}

func caseID(file string) string {
	s := strings.TrimSuffix(strings.TrimPrefix(file, "internal/"), ".go")
	return strings.ReplaceAll(s, "/", "-")
}

func area(file string) string {
	p := strings.Split(file, "/")
	if p[0] == "internal" {
		return p[1]
	}
	return p[0]
}

func promptSHA(p string) string {
	h := sha256.Sum256([]byte(p))
	return hex.EncodeToString(h[:])[:12]
}

// selectCases は、組をすべて入れ、残りを層の大きさに比例して無作為に選ぶ。過去の出力や採点の結果は見ない。
func selectCases(reqs map[string]llm.Request, n int, seed uint64) []Case {
	byStratum := map[string][]string{}
	for _, k := range sortedKeys(reqs) {
		s := stratum(reqs[k])
		byStratum[s] = append(byStratum[s], k)
	}
	picked := append([]string(nil), byStratum["組"]...)
	rest := n - len(picked)
	total := len(reqs) - len(picked)
	names := make([]string, 0, len(byStratum))
	for s := range byStratum {
		if s != "組" {
			names = append(names, s)
		}
	}
	// 端数の大きい層から一つずつ足して、合計を rest に合わせる
	quota, frac, sum := map[string]int{}, map[string]int{}, 0
	for _, s := range names {
		x := rest * len(byStratum[s])
		quota[s], frac[s] = x/total, x%total
		sum += quota[s]
	}
	sort.Slice(names, func(i, j int) bool {
		if frac[names[i]] != frac[names[j]] {
			return frac[names[i]] > frac[names[j]]
		}
		return names[i] < names[j]
	})
	for i := 0; i < rest-sum; i++ {
		quota[names[i]]++
	}
	sort.Strings(names)
	rng := rand.New(rand.NewPCG(seed, 0))
	for _, s := range names {
		ks := append([]string(nil), byStratum[s]...)
		rng.Shuffle(len(ks), func(i, j int) { ks[i], ks[j] = ks[j], ks[i] })
		picked = append(picked, ks[:quota[s]]...)
	}
	sort.Strings(picked)
	var out []Case
	for _, k := range picked {
		r := reqs[k]
		out = append(out, Case{ID: caseID(k), Files: r.Targets, Tags: []string{stratum(r), area(k)}, Lines: sourceLines(r), Tokens: len(r.Prompt) / 4, PromptSHA: promptSHA(r.Prompt)})
	}
	return out
}

// checkout は、コミットのソースを dir に書き出す。作業ツリーの変更や .repowiki/ は入らない。
func checkout(ctx context.Context, repo, commit, dir string) error {
	cmd := exec.CommandContext(ctx, "git", "-C", repo, "archive", "--format=tar", commit)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("git archive %s: %w: %s", commit, err, strings.TrimSpace(stderr.String()))
	}
	return extract(bytes.NewReader(out), dir)
}

// extract は、tar の通常のファイルを dir に書き出す。dir の外を指すパスがあれば誤りにする。
func extract(r io.Reader, dir string) error {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		name := filepath.FromSlash(h.Name)
		if !filepath.IsLocal(name) {
			return fmt.Errorf("the archive has a path outside the directory: %q", h.Name)
		}
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return err
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return err
		}
	}
}

func writeCases(file string, cs CaseSet) error {
	b, err := json.MarshalIndent(cs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(file, append(b, '\n'), 0o644)
}

// fence は、中身のどのバッククォートの並びよりも長い囲みを返す。
func fence(s string) string {
	longest, cur := 2, 0
	for _, c := range s {
		if c == '`' {
			cur++
			longest = max(longest, cur)
		} else {
			cur = 0
		}
	}
	return strings.Repeat("`", longest+1)
}

// writeInputs は、人が読んで確かめるための一覧（inputs.md）と、送るプロンプトの全文（inputs/<id>.md）を書く。
// repoRel は、一覧を置くディレクトリから見たリポジトリのルート。
func writeInputs(dir, repoRel string, cs CaseSet, reqs map[string]llm.Request) error {
	in := filepath.Join(dir, "inputs")
	if err := os.MkdirAll(in, 0o755); err != nil {
		return err
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "# ファイル要約の評価の入力（%d 件）\n\n", len(cs.Cases))
	fmt.Fprintf(&sb, "ソースは repowiki のコミット `%s`、出力の言語は `%s`、選ぶときのシードは %d。\n", cs.Commit[:12], cs.Language, cs.Seed)
	sb.WriteString("正解の文章は用意しない。採点では、プロンプトに入っているソースそのものを正とする。\n\n")
	sb.WriteString("| # | ファイル | 層 | 領域 | 行数 | 入力トークン（概算） | プロンプト全文 |\n| ---: | --- | --- | --- | ---: | ---: | --- |\n")
	for i, c := range cs.Cases {
		var fs []string
		for _, f := range c.Files {
			fs = append(fs, fmt.Sprintf("[%s](%s)", f, path.Join(repoRel, f)))
		}
		fmt.Fprintf(&sb, "| %d | %s | %s | %s | %d | %d | [開く](inputs/%s.md) |\n", i+1, strings.Join(fs, "<br>"), c.Tags[0], c.Tags[1], c.Lines, c.Tokens, c.ID)
		p := reqs[c.Files[0]].Prompt
		f := fence(p)
		body := fmt.Sprintf("# %s\n\n%stext\n%s\n%s\n", c.ID, f, p, f)
		if err := os.WriteFile(filepath.Join(in, c.ID+".md"), []byte(body), 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(dir, "inputs.md"), []byte(sb.String()), 0o644)
}
