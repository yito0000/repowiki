// Package config は解析対象のリポジトリに置く .repowiki/config.yaml を読む。
// 出力を変えうる設定は、このファイルとコマンドラインの指定だけから決め、実行する人の環境変数からは決めない。
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/yito0000/repowiki/internal/platform/workspace"
)

// Config は .repowiki/config.yaml の内容。空の項目は指定がないことを表す。
type Config struct {
	GOOS                 string
	GOARCH               string
	Pkgsite              string
	PkgsitePseudoVersion bool
	// Language は出力の言語（en、ja など）。空なら DefaultLanguage。
	Language string
	// Instructions は、すべての LLM の呼び出しのプロンプトに含める生成の指示（文体や訳語の好み）。
	Instructions string
	// Models は段階ごとのモデル。空の段階には既定のモデルを使う。
	Models Models
	// FilePageLines と FilePageDecls は、ファイルを独立したページにする閾値。0 なら既定値。
	FilePageLines int
	FilePageDecls int
	// DiagramMaxNodes は一つの図に載せるノードの数の上限。0 なら既定値。
	DiagramMaxNodes int
	// SequenceMaxDepth はユースケースのシーケンス図で入口から辿る呼び出しの深さの上限。0 なら既定値。
	SequenceMaxDepth int
	// InferForeignKeys は、列名から推定した外部キーを ER 図に点線で描くことを示す。
	InferForeignKeys bool
	// CallGraph は呼び出しグラフのアルゴリズム（vta か cha）。空なら --callgraph の既定値。
	CallGraph string
	// Concurrency は同時に走らせる LLM の呼び出しの数。0 なら --concurrency の既定値。
	Concurrency int
	// UsageLimit は新しい呼び出しを止める利用率（1〜100）。0 なら --usage-limit の既定値。
	UsageLimit int
}

// Models は段階ごとのモデル名。Summary はファイル要約とパッケージ要約、Page はそれ以外に使う。
type Models struct {
	Summary string
	Page    string
}

// 既定値。モデルの既定値は、初回の呼び出しの費用と出力の読み比べで見直す。
const (
	DefaultLanguage      = "en"
	DefaultSummaryModel  = "claude-sonnet-5-5"
	DefaultPageModel     = "claude-opus-5-5"
	DefaultFilePageLines = 400
	DefaultFilePageDecls = 20
	DefaultDiagramNodes  = 30
	DefaultSequenceDepth = 5
)

// WithDefaults は空の項目を既定値で埋めた Config を返す。
func (c Config) WithDefaults() Config {
	if c.Language == "" {
		c.Language = DefaultLanguage
	}
	if c.Models.Summary == "" {
		c.Models.Summary = DefaultSummaryModel
	}
	if c.Models.Page == "" {
		c.Models.Page = DefaultPageModel
	}
	if c.FilePageLines == 0 {
		c.FilePageLines = DefaultFilePageLines
	}
	if c.FilePageDecls == 0 {
		c.FilePageDecls = DefaultFilePageDecls
	}
	if c.DiagramMaxNodes == 0 {
		c.DiagramMaxNodes = DefaultDiagramNodes
	}
	if c.SequenceMaxDepth == 0 {
		c.SequenceMaxDepth = DefaultSequenceDepth
	}
	return c
}

// initialConfig は初回に書き出す設定ファイル。既定値を知らなくても一行で変えられるよう、language を明示する。
// 書き出すときの language は必ず en なので、コメントも英語にする。
const initialConfig = `# Settings for repowiki. See https://github.com/yito0000/repowiki.
# language is the language of the text the LLM writes (en, ja, and so on).
# Headings and other fixed labels are in Japanese for ja and in English for everything else.
language: en
`

// WriteInitial は .repowiki/config.yaml がなければ、language の行を明示した設定ファイルを書き出す。書き出したら true を返す。
func WriteInitial(repoRoot string) (bool, error) {
	if _, err := workspace.Read(repoRoot, workspace.Config); err == nil {
		return false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	return true, workspace.Write(repoRoot, workspace.Config, []byte(initialConfig))
}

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

// ValidateCallGraph は呼び出しグラフのアルゴリズムの値（vta か cha）を確かめる。
func ValidateCallGraph(v string) error {
	if v != "vta" && v != "cha" {
		return fmt.Errorf("invalid value %q; accepted values: vta, cha", v)
	}
	return nil
}

// ValidateConcurrency は同時に走らせる呼び出しの数（1 以上）を確かめる。
func ValidateConcurrency(n int) error {
	if n < 1 {
		return fmt.Errorf("must be 1 or more, got %d", n)
	}
	return nil
}

// ValidateUsageLimit は利用率の上限（1〜100）を確かめる。
func ValidateUsageLimit(n int) error {
	if n < 1 || n > 100 {
		return fmt.Errorf("must be between 1 and 100, got %d", n)
	}
	return nil
}

// Load はリポジトリの .repowiki/config.yaml を読む。ファイルがなければ空の Config を返す。
// 未知の項目は警告として返し、既知の項目の値が不正ならエラーを返す。
func Load(repoRoot string) (Config, []string, error) {
	var cfg Config
	data, err := workspace.Read(repoRoot, workspace.Config)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil, nil
	}
	if err != nil {
		return cfg, nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return cfg, nil, fmt.Errorf("%s: %w", workspace.Config, err)
	}
	if len(doc.Content) == 0 {
		return cfg, nil, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return cfg, nil, fmt.Errorf("%s: top level must be a mapping", workspace.Config)
	}
	var warns []string
	for i := 0; i+1 < len(root.Content); i += 2 {
		key, val := root.Content[i].Value, root.Content[i+1]
		invalid := func(err error) error { return fmt.Errorf("%s: %s: %w", workspace.Config, key, err) }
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
		case "language":
			if val.Kind != yaml.ScalarNode || strings.TrimSpace(val.Value) == "" {
				return cfg, nil, invalid(fmt.Errorf("must be a language code such as en or ja"))
			}
			cfg.Language = strings.TrimSpace(val.Value)
		case "instructions":
			if val.Kind != yaml.ScalarNode {
				return cfg, nil, invalid(fmt.Errorf("must be a string"))
			}
			cfg.Instructions = val.Value
		case "models":
			if val.Kind != yaml.MappingNode {
				return cfg, nil, invalid(fmt.Errorf("must be a mapping with summary and page"))
			}
			for j := 0; j+1 < len(val.Content); j += 2 {
				k, v := val.Content[j].Value, val.Content[j+1].Value
				switch k {
				case "summary":
					cfg.Models.Summary = v
				case "page":
					cfg.Models.Page = v
				default:
					warns = append(warns, fmt.Sprintf("%s:%d: unknown key %q in models is ignored", workspace.Config, val.Content[j].Line, k))
				}
			}
		case "infer_foreign_keys":
			if err := val.Decode(&cfg.InferForeignKeys); err != nil {
				return cfg, nil, invalid(fmt.Errorf("must be true or false"))
			}
		case "file_page_lines", "file_page_decls", "diagram_max_nodes", "sequence_max_depth":
			var n int
			if err := val.Decode(&n); err != nil || n < 1 {
				return cfg, nil, invalid(fmt.Errorf("must be a positive integer"))
			}
			switch key {
			case "file_page_lines":
				cfg.FilePageLines = n
			case "file_page_decls":
				cfg.FilePageDecls = n
			case "sequence_max_depth":
				cfg.SequenceMaxDepth = n
			default:
				cfg.DiagramMaxNodes = n
			}
		case "callgraph":
			if err := ValidateCallGraph(val.Value); err != nil {
				return cfg, nil, invalid(err)
			}
			cfg.CallGraph = val.Value
		case "concurrency", "usage_limit":
			var n int
			if err := val.Decode(&n); err != nil {
				return cfg, nil, invalid(fmt.Errorf("must be an integer"))
			}
			if key == "concurrency" {
				if err := ValidateConcurrency(n); err != nil {
					return cfg, nil, invalid(err)
				}
				cfg.Concurrency = n
			} else {
				if err := ValidateUsageLimit(n); err != nil {
					return cfg, nil, invalid(err)
				}
				cfg.UsageLimit = n
			}
		case "allow_credits":
			// 従量課金に進むかは、設定ファイルを書いた人ではなく実行する人が決める
			warns = append(warns, fmt.Sprintf("%s:%d: allow_credits is ignored; pass --allow-credits when you run generate", workspace.Config, root.Content[i].Line))
		default:
			warns = append(warns, fmt.Sprintf("%s:%d: unknown key %q is ignored", workspace.Config, root.Content[i].Line, key))
		}
	}
	return cfg, warns, nil
}
