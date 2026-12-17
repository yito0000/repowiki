package golang

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/yito0000/repowiki/internal/platform/workspace"
)

// excluder は解析の対象から外すディレクトリを判定する。
// --out の出力先、直下に .evidence.json を持つディレクトリ（以前の出力）、.repowiki/ を外す。
type excluder struct {
	root string
	out  string // 絶対パス。指定がなければ空
}

func (e excluder) excluded(dir string) bool {
	if e.out != "" && samePath(dir, e.out) {
		return true
	}
	if samePath(dir, filepath.Join(e.root, workspace.Dir)) {
		return true
	}
	if _, err := os.Stat(filepath.Join(dir, ".evidence.json")); err == nil {
		return true
	}
	return false
}

// underExcluded は dir 自身かその祖先（root まで）が外す対象かを返す。
func (e excluder) underExcluded(dir string) bool {
	for d := dir; ; {
		if e.excluded(d) {
			return true
		}
		if samePath(d, e.root) {
			return false
		}
		parent := filepath.Dir(d)
		if parent == d || !within(e.root, parent) {
			return false
		}
		d = parent
	}
}

func samePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if filepath.Separator == '\\' {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// within は path が root の中（root 自身を含む）にあるかを返す。
func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

type moduleInfo struct {
	Dir    string // 絶対パス
	RelDir string // リポジトリのルートからのスラッシュ区切りの相対パス
	GoMod  string // go.mod の絶対パス
	File   *modfile.File
	Path   string
}

// discoverModules は解析の対象にするモジュールを探す。
// go.work があればそこに列挙されたリポジトリ内のモジュールを、なければ vendor/ と testdata/ を除くすべての go.mod を対象にする。
func discoverModules(root string, ex excluder, warn func(string)) ([]moduleInfo, error) {
	var dirs []string
	workPath := filepath.Join(root, "go.work")
	if data, err := os.ReadFile(workPath); err == nil {
		wf, err := modfile.ParseWork(workPath, data, nil)
		if err != nil {
			return nil, err
		}
		for _, u := range wf.Use {
			dir := u.Path
			if !filepath.IsAbs(dir) {
				dir = filepath.Join(root, filepath.FromSlash(dir))
			}
			dir = filepath.Clean(dir)
			if !within(root, dir) {
				warn(fmt.Sprintf("go.work: %s is outside the repository; it is not analyzed", u.Path))
				continue
			}
			if ex.underExcluded(dir) {
				continue
			}
			dirs = append(dirs, dir)
		}
	} else {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				name := d.Name()
				if path != root && (name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")) {
					return filepath.SkipDir
				}
				if ex.excluded(path) {
					return filepath.SkipDir
				}
				return nil
			}
			if d.Name() == "go.mod" {
				dirs = append(dirs, filepath.Dir(path))
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	var mods []moduleInfo
	for _, dir := range dirs {
		gomod := filepath.Join(dir, "go.mod")
		data, err := os.ReadFile(gomod)
		if err != nil {
			return nil, err
		}
		f, err := modfile.Parse(gomod, data, nil)
		if err != nil {
			return nil, err
		}
		if f.Module == nil {
			return nil, fmt.Errorf("%s: no module directive", gomod)
		}
		rel, _ := filepath.Rel(root, dir)
		mods = append(mods, moduleInfo{Dir: dir, RelDir: filepath.ToSlash(rel), GoMod: gomod, File: f, Path: f.Module.Mod.Path})
	}
	sort.Slice(mods, func(i, j int) bool { return mods[i].Path < mods[j].Path })
	return mods, nil
}
