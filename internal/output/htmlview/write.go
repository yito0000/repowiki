package htmlview

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/platform/i18n"
)

// assets は HTML の出力先の assets/ に書き出す同梱物。README.md（取得元の記録）は書き出さない。
//
//go:embed assets
var assets embed.FS

// MarkerName は HTML の出力先の直下に置く目印のファイル。前回書き出したファイルの一覧を持つ。
const MarkerName = ".repowiki-html"

// ErrNotOurs は、HTML の出力先が空でなく、目印もないことを示す。
var ErrNotOurs = errors.New("the destination is not empty and has no " + MarkerName + "; choose an empty directory or one written by repowiki html")

// assetVersion は、ページが読む同梱物の URL に付ける版の印（viewer.css と viewer.js の内容のハッシュ）。
// repowiki を更新して同梱物が変わったとき、ブラウザが古いものをキャッシュから使わないようにする。
var assetVersion = func() string {
	h := sha256.New()
	for _, name := range []string{"assets/viewer.css", "assets/viewer.js"} {
		data, _ := assets.ReadFile(name)
		// ビルドした環境の改行（core.autocrlf など）で版の印が変わらないよう、LF にそろえて計算する
		h.Write(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
	}
	return hex.EncodeToString(h.Sum(nil))[:10]
}()

// Assets は同梱物を、HTML の出力先からのパスと内容の対応で返す。
func Assets() (map[string][]byte, error) {
	out := map[string][]byte{}
	err := fs.WalkDir(assets, "assets", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Base(p) == "README.md" {
			return err
		}
		data, err := assets.ReadFile(p)
		if err != nil {
			return err
		}
		out[p] = data
		return nil
	})
	return out, err
}

// Write は files（HTML の出力先からのパスと内容）と同梱物と目印を dest に書き出す。
// 目印のない空でない出力先には何も書かない。目印があれば、前回の一覧にあって今回作らなかったファイルと、空になったディレクトリを消す。
// 内容が同じファイルは書き直さない。lang は目印の先頭のコメントの言語。
func Write(dest string, files map[string][]byte, lang i18n.Lang) error {
	prev, err := readMarker(dest)
	if err != nil {
		return err
	}
	all := map[string][]byte{}
	for p, b := range files {
		all[p] = b
	}
	as, err := Assets()
	if err != nil {
		return err
	}
	for p, b := range as {
		all[p] = b
	}
	paths := make([]string, 0, len(all))
	for p := range all {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	for _, p := range prev {
		if _, ok := all[p]; ok || !safeRel(p) {
			continue
		}
		full := filepath.Join(dest, filepath.FromSlash(p))
		if err := os.Remove(full); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		removeEmptyDirs(dest, filepath.Dir(full))
	}
	for _, p := range paths {
		full := filepath.Join(dest, filepath.FromSlash(p))
		if old, err := os.ReadFile(full); err == nil && bytes.Equal(old, all[p]) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, all[p], 0o644); err != nil {
			return err
		}
	}
	header := lang.T("# repowiki html が書き出したファイル。次の html の実行で、ここにあって作らなかったファイルを消す。\n")
	marker := []byte(header + strings.Join(paths, "\n") + "\n")
	full := filepath.Join(dest, MarkerName)
	if old, err := os.ReadFile(full); err == nil && bytes.Equal(old, marker) {
		return nil
	}
	return os.WriteFile(full, marker, 0o644)
}

// readMarker は目印の一覧を読む。出力先がないか空なら nil を、空でなく目印もなければ ErrNotOurs を返す。
// # で始まる行は読み飛ばすので、先頭のコメントの言語によらず読める。
func readMarker(dest string) ([]string, error) {
	entries, err := os.ReadDir(dest)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dest, MarkerName))
	if errors.Is(err, os.ErrNotExist) {
		if len(entries) > 0 {
			return nil, ErrNotOurs
		}
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", MarkerName, err)
	}
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, line)
		}
	}
	return out, nil
}

// safeRel は目印に書かれたパスが出力先の中を指すかを返す。手で書き換えた目印で外のファイルを消さないため。
func safeRel(p string) bool {
	c := path.Clean(p)
	return c != "." && c != ".." && !strings.HasPrefix(c, "../") && !path.IsAbs(c) && !filepath.IsAbs(filepath.FromSlash(c)) && c != MarkerName
}

// removeEmptyDirs は dir から root の手前まで、空になったディレクトリを消す。
func removeEmptyDirs(root, dir string) {
	for {
		rel, err := filepath.Rel(root, dir)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return
		}
		if err := os.Remove(dir); err != nil {
			return
		}
		dir = filepath.Dir(dir)
	}
}
