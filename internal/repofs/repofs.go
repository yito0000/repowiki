// Package repofs は、解析するリポジトリの中のファイルを、実体がリポジトリの中にあるときだけ読む。
//
// 解析するリポジトリは信頼できない入力である。シンボリックリンクがリポジトリの外（~/.aws/credentials など）を指していると、
// os.ReadFile はそれを辿って読み、その中身が LLM のプロンプトや wiki に入ってしまう。
// ReadFile はリンクを辿った先の実体のパスを求め、ルートの実体のパスの中になければ ErrOutside を返す。
// リポジトリの中を指すリンクは今までどおり読める。
package repofs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// ErrOutside は、読もうとしたファイルの実体がリポジトリの外にあることを表す。
var ErrOutside = errors.New("the file is outside the repository")

// realRoots はルートのパスから、その実体のパスへのキャッシュ。
var realRoots sync.Map

// realRoot はルートの実体の絶対パスを返す。一度求めたものはキャッシュする。
func realRoot(root string) (string, error) {
	if v, ok := realRoots.Load(root); ok {
		return v.(string), nil
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	realRoots.Store(root, real)
	return real, nil
}

// inside は、実体のパス p が実体のルート root の中（root 自体を含む）にあるかを返す。
func inside(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel))
}

// Resolve は、ルート root からの相対パス rel（/ 区切りでも OS の区切りでもよい）の実体の絶対パスを返す。
// 実体がルートの外にあれば ErrOutside を返す。ファイルがなければ os.ErrNotExist を包んだエラーを返す。
func Resolve(root, rel string) (string, error) {
	rr, err := realRoot(root)
	if err != nil {
		return "", err
	}
	rel = filepath.FromSlash(rel)
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("%s: %w", filepath.ToSlash(rel), ErrOutside)
	}
	joined := filepath.Join(rr, rel)
	if !inside(rr, joined) {
		return "", fmt.Errorf("%s: %w", filepath.ToSlash(rel), ErrOutside)
	}
	real, err := filepath.EvalSymlinks(joined)
	if err != nil {
		return "", err
	}
	if !inside(rr, real) {
		return "", fmt.Errorf("%s: %w", filepath.ToSlash(rel), ErrOutside)
	}
	return real, nil
}

// ReadFile は、ルート root からの相対パス rel のファイルを読む。実体がルートの外にあれば ErrOutside を返す。
func ReadFile(root, rel string) ([]byte, error) {
	real, err := Resolve(root, rel)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(real)
}

// OutsideLinks は、ルート root の下を走査し、実体がルートの外にあるシンボリックリンクのパス（ルートからの相対、/ 区切り）を返す。
// .git と、skip に挙げたディレクトリ（出力先など、絶対パスでもルートからの相対でもよい）の下は見ない。
// リンクの先が存在しないリンクは、読まれることがないので返さない。
func OutsideLinks(root string, skip []string) ([]string, error) {
	rr, err := realRoot(root)
	if err != nil {
		return nil, err
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	skipped := map[string]bool{}
	for _, s := range skip {
		if s == "" {
			continue
		}
		if !filepath.IsAbs(s) {
			s = filepath.Join(absRoot, s)
		}
		skipped[filepath.Clean(s)] = true
	}
	var out []string
	err = filepath.WalkDir(absRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == absRoot {
				return err
			}
			return nil // 読めないディレクトリは解析でも読めないので飛ばす
		}
		if d.IsDir() {
			if p != absRoot && (d.Name() == ".git" || skipped[p]) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink == 0 {
			return nil
		}
		real, err := filepath.EvalSymlinks(p)
		if err != nil {
			return nil
		}
		if !inside(rr, real) {
			rel, _ := filepath.Rel(absRoot, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(out)
	return out, err
}
