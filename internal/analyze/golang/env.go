package golang

import (
	"errors"
	"fmt"
	"go/version"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/mod/modfile"
)

// 出力を変えうるので、実行する人の環境から引き継がない変数。
var fixedEnvKeys = []string{"GOTOOLCHAIN", "GOPROXY", "CGO_ENABLED", "GOFLAGS", "GOWORK", "GOOS", "GOARCH"}

// toolchainEnv は go list に渡す環境変数を返す。
// 出力を変えうる変数は固定し、モジュールキャッシュの場所のように出力に影響しないものはそのまま使う。
// TestEnv は、解析と同じビルド構成で解析対象のコマンド（go test など）を動かす環境変数を返す。
func TestEnv(root, goos, goarch string) []string {
	return toolchainEnv(os.Environ(), goos, goarch, goworkValue(root))
}

func toolchainEnv(base []string, goos, goarch, gowork string) []string {
	var env []string
	for _, kv := range base {
		key, _, _ := strings.Cut(kv, "=")
		if isFixedKey(key) {
			continue
		}
		env = append(env, kv)
	}
	return append(env,
		"GOTOOLCHAIN=local",
		"GOPROXY=off",
		"CGO_ENABLED=0",
		"GOFLAGS=",
		"GOWORK="+gowork,
		"GOOS="+goos,
		"GOARCH="+goarch,
	)
}

func isFixedKey(key string) bool {
	for _, k := range fixedEnvKeys {
		if strings.EqualFold(key, k) {
			return true
		}
	}
	return false
}

// goworkValue はリポジトリのルートに go.work があればその絶対パスを、なければ "off" を返す。
func goworkValue(root string) string {
	p := filepath.Join(root, "go.work")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return "off"
}

// ErrMissingDependencies は依存モジュールがモジュールキャッシュにも vendor/ にもないことを示す。
var ErrMissingDependencies = errors.New("dependencies are missing from the module cache; run `go mod download` in the repository first")

var missingDepMarkers = []string{
	"GOPROXY=off",
	"missing go.sum entry",
	"no required module provides package",
	"cannot find module providing package",
	"module lookup disabled",
}

func isMissingDependency(msg string) bool {
	for _, m := range missingDepMarkers {
		if strings.Contains(msg, m) {
			return true
		}
	}
	return false
}

// checkGOROOT は、環境変数 GOROOT のツールチェーンの版（$GOROOT/VERSION の一行め）が go コマンドの版と同じかを確かめる。
// 違うまま読み込むと、標準ライブラリのパッケージごとにコンパイルのエラーが出て、原因が分からない。
// GOROOT がないか、版を読み取れなければ（開発版のツリーなど）比べない。
func checkGOROOT(goroot, goVersion string) error {
	if goroot == "" {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(goroot, "VERSION"))
	if err != nil {
		return nil
	}
	// 実験の指定（go1.27.0 X:...）や VERSION の二行め以降は版に含めない
	line, _, _ := strings.Cut(string(data), "\n")
	root, _, _ := strings.Cut(strings.TrimSpace(line), " ")
	local, _, _ := strings.Cut(goVersion, " ")
	if !version.IsValid(root) || !version.IsValid(local) || root == local {
		return nil
	}
	return fmt.Errorf("GOROOT (%s: %s) does not match the go command on PATH (%s); unset GOROOT or put $GOROOT/bin first on PATH", goroot, root, local)
}

// checkToolchain は go.mod の go 行と toolchain 行が手元の go より新しくないかを確かめる。
// GOTOOLCHAIN=local では toolchain 行は無視されるが、別の版を取得せずに必要な版を示して止める。
func checkToolchain(gomodPath string, f *modfile.File, local string) error {
	if !version.IsValid(local) {
		return nil
	}
	var want string
	if f.Go != nil {
		want = "go" + f.Go.Version
	}
	if f.Toolchain != nil && version.IsValid(f.Toolchain.Name) && (want == "" || version.Compare(f.Toolchain.Name, want) > 0) {
		want = f.Toolchain.Name
	}
	if want != "" && version.Compare(want, local) > 0 {
		return fmt.Errorf("%s requires %s, but the local Go toolchain is %s; install %s (repowiki does not download toolchains)", gomodPath, want, local, want)
	}
	return nil
}

// buildGoVersion は repowiki のビルドに使われた Go の版。テストで差し替える。
var buildGoVersion = runtime.Version()

// checkGoLine は go.mod の go 行が repowiki のビルドに使われた Go の版より新しくないかを確かめる。
// 型検査は repowiki に組み込まれた go/types で行うので、手元の go コマンドではなくこちらの版で決まる。
func checkGoLine(gomodPath string, f *modfile.File) error {
	if f.Go == nil || !version.IsValid(buildGoVersion) {
		return nil
	}
	want := "go" + f.Go.Version
	if version.Compare(want, buildGoVersion) > 0 {
		return fmt.Errorf("%s requires %s, but this repowiki was built with %s; update repowiki", gomodPath, want, buildGoVersion)
	}
	return nil
}
