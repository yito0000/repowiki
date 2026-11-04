// Package config は解析対象のリポジトリに置く .repowiki/config.yaml を読む。
// 出力を変えうる設定は、このファイルとコマンドラインの指定だけから決め、実行する人の環境変数からは決めない。
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config は .repowiki/config.yaml の内容。空の項目は指定がないことを表す。
type Config struct {
	GOOS                 string
	GOARCH               string
	Pkgsite              string
	PkgsitePseudoVersion bool
}

// RelPath はリポジトリのルートからの設定ファイルの位置。
const RelPath = ".repowiki/config.yaml"

var knownGOOS = []string{"aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos", "ios", "js", "linux", "netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows", "zos"}
var knownGOARCH = []string{"386", "amd64", "arm", "arm64", "loong64", "mips", "mips64", "mips64le", "mipsle", "ppc64", "ppc64le", "riscv64", "s390x", "wasm"}

// ValidateGOOS は GOOS の値を確かめる。
func ValidateGOOS(v string) error {
	if !slices.Contains(knownGOOS, v) {
		return fmt.Errorf("invalid GOOS %q; accepted values: %s", v, strings.Join(knownGOOS, ", "))
	}
	return nil
}

// ValidateGOARCH は GOARCH の値を確かめる。
func ValidateGOARCH(v string) error {
	if !slices.Contains(knownGOARCH, v) {
		return fmt.Errorf("invalid GOARCH %q; accepted values: %s", v, strings.Join(knownGOARCH, ", "))
	}
	return nil
}

// ValidatePkgsite は pkgsite の値（auto、always、never、または http(s) の URL）を確かめる。
func ValidatePkgsite(v string) error {
	switch v {
	case "auto", "always", "never":
		return nil
	}
	if u, err := url.Parse(v); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		return nil
	}
	return fmt.Errorf("invalid pkgsite %q; accepted values: auto, always, never, or an http(s) URL of a pkgsite instance", v)
}

// Load はリポジトリの .repowiki/config.yaml を読む。ファイルがなければ空の Config を返す。
// 未知の項目は警告として返し、既知の項目の値が不正ならエラーを返す。
func Load(repoRoot string) (Config, []string, error) {
	var cfg Config
	path := filepath.Join(repoRoot, filepath.FromSlash(RelPath))
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil, nil
	}
	if err != nil {
		return cfg, nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return cfg, nil, fmt.Errorf("%s: %w", RelPath, err)
	}
	if len(doc.Content) == 0 {
		return cfg, nil, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return cfg, nil, fmt.Errorf("%s: top level must be a mapping", RelPath)
	}
	var warns []string
	for i := 0; i+1 < len(root.Content); i += 2 {
		key, val := root.Content[i].Value, root.Content[i+1]
		invalid := func(err error) error { return fmt.Errorf("%s: %s: %w", RelPath, key, err) }
		switch key {
		case "goos":
			if err := ValidateGOOS(val.Value); err != nil {
				return cfg, nil, invalid(err)
			}
			cfg.GOOS = val.Value
		case "goarch":
			if err := ValidateGOARCH(val.Value); err != nil {
				return cfg, nil, invalid(err)
			}
			cfg.GOARCH = val.Value
		case "pkgsite":
			if err := ValidatePkgsite(val.Value); err != nil {
				return cfg, nil, invalid(err)
			}
			cfg.Pkgsite = val.Value
		case "pkgsite_pseudo_version":
			if err := val.Decode(&cfg.PkgsitePseudoVersion); err != nil {
				return cfg, nil, invalid(fmt.Errorf("must be true or false"))
			}
		default:
			warns = append(warns, fmt.Sprintf("%s:%d: unknown key %q is ignored", RelPath, root.Content[i].Line, key))
		}
	}
	return cfg, warns, nil
}
