// Package workspace は、解析対象のリポジトリの .repowiki/ を読み書きする。
// repowiki が利用者のリポジトリに書き戻すファイルは、ここに並べたものだけである。
// ファイルの中身の形（YAML のキーなど）は、それぞれを使うパッケージが決める。
package workspace

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Dir は .repowiki/ の、リポジトリのルートからの位置。解析器はこの下を読まない。
const Dir = ".repowiki"

// File は .repowiki/ の下のファイルの、リポジトリのルートからの位置。
type File string

const (
	// Config は利用者が書く設定（config パッケージ）。
	Config File = Dir + "/config.yaml"
	// Components は LLM がパッケージを束ねたコンポーネントの一覧（registry パッケージ）。
	Components File = Dir + "/components.yaml"
	// Domain は LLM が候補から選んだドメインの型の一覧（registry パッケージ）。
	Domain File = Dir + "/domain.yaml"
	// Features は LLM が入口や設定のキーを束ねた機能の一覧（registry パッケージ）。
	Features File = Dir + "/features.yaml"
	// Pages は独立したページに分けたファイルやデータベースの記録（render パッケージ）。
	Pages File = Dir + "/pages.yaml"
	// Gitignore は CacheDir を git から外す。
	Gitignore File = Dir + "/.gitignore"
)

// CacheDir は要約のキャッシュのディレクトリの位置。中のファイルは cache パッケージが決める。
const CacheDir = Dir + "/cache"

// CachePath は、リポジトリ repoRoot のキャッシュのディレクトリを返す。
func CachePath(repoRoot string) string {
	return filepath.Join(repoRoot, filepath.FromSlash(CacheDir))
}

func (f File) path(repoRoot string) string {
	return filepath.Join(repoRoot, filepath.FromSlash(string(f)))
}

// Read は f を読む。ファイルがなければ os.ErrNotExist のエラーを返す。
func Read(repoRoot string, f File) ([]byte, error) {
	return os.ReadFile(f.path(repoRoot))
}

// Write は f を data で置き換える。中身が同じなら書かない。
func Write(repoRoot string, f File, data []byte) error {
	p := f.path(repoRoot)
	if old, err := os.ReadFile(p); err == nil && bytes.Equal(old, data) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}

// EnsureGitignore は .repowiki/.gitignore に cache/ の行がなければ足す。ほかの行は保つ。
func EnsureGitignore(repoRoot string) error {
	data, err := Read(repoRoot, Gitignore)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	name := strings.TrimPrefix(CacheDir, Dir+"/")
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if t := strings.TrimSpace(line); t == name+"/" || t == name || t == "/"+name+"/" {
			return nil
		}
	}
	s := string(data)
	if s != "" && !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	return Write(repoRoot, Gitignore, []byte(s+name+"/\n"))
}
