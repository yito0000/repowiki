package tests

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// Coverage は一つのパッケージの文単位のカバレッジ。
type Coverage struct {
	Statements, Covered int
}

// Percent は文単位のカバレッジの百分率を返す。
func (c Coverage) Percent() float64 {
	if c.Statements == 0 {
		return 0
	}
	return float64(c.Covered) * 100 / float64(c.Statements)
}

// RunCoverage はモジュールのディレクトリで go test -coverprofile を実行し、パッケージのインポートパスごとの文単位のカバレッジを返す。
// 依存をダウンロードしないよう GOPROXY=off と GOFLAGS=-mod=readonly を渡す。env は解析と同じ環境変数（GOOS、GOARCH を含む）。
// テストが一つでも失敗すればエラーを返し、カバレッジは返さない。解析対象のテストを実行するので、呼ぶのは利用者が明示したときだけにする。
func RunCoverage(ctx context.Context, dir string, env []string) (map[string]Coverage, error) {
	f, err := os.CreateTemp("", "repowiki-cover-*.out")
	if err != nil {
		return nil, err
	}
	name := f.Name()
	f.Close()
	defer os.Remove(name)
	cmd := exec.CommandContext(ctx, "go", "test", "-covermode=set", "-coverprofile="+name, "./...")
	cmd.Dir = dir
	cmd.Env = append(withoutKeys(env, "GOFLAGS", "GOPROXY"), "GOPROXY=off", "GOFLAGS=-mod=readonly")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("go test -coverprofile in %s failed: %v\n%s", dir, err, tail(out.String(), 20))
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return ParseProfile(data)
}

// ParseProfile はカバレッジのプロファイルを読み、パッケージのインポートパスごとに集計する。
// 同じブロックが複数の行に現れたら（複数のテストバイナリ）、どれかで通れば通ったものとして一度だけ数える。
func ParseProfile(data []byte) (map[string]Coverage, error) {
	type block struct {
		stmts   int
		covered bool
	}
	blocks := map[string]*block{}
	sc := bufio.NewScanner(bytes.NewReader(data))
	first := true
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if first {
			first = false
			if strings.HasPrefix(line, "mode:") {
				continue
			}
		}
		if line == "" {
			continue
		}
		// file:start.col,end.col stmts count
		fields := strings.Fields(line)
		if len(fields) != 3 {
			return nil, fmt.Errorf("invalid coverage profile line %q", line)
		}
		stmts, err1 := strconv.Atoi(fields[1])
		count, err2 := strconv.Atoi(fields[2])
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("invalid coverage profile line %q", line)
		}
		b := blocks[fields[0]]
		if b == nil {
			b = &block{stmts: stmts}
			blocks[fields[0]] = b
		}
		b.covered = b.covered || count > 0
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	out := map[string]Coverage{}
	for key, b := range blocks {
		file, _, _ := strings.Cut(key, ":")
		pkg := path.Dir(filepath.ToSlash(file))
		c := out[pkg]
		c.Statements += b.stmts
		if b.covered {
			c.Covered += b.stmts
		}
		out[pkg] = c
	}
	return out, nil
}

func withoutKeys(env []string, keys ...string) []string {
	var out []string
	for _, kv := range env {
		drop := false
		for _, k := range keys {
			if strings.HasPrefix(kv, k+"=") {
				drop = true
			}
		}
		if !drop {
			out = append(out, kv)
		}
	}
	return out
}

func tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
