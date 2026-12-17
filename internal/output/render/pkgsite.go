package render

import (
	"strings"

	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"

	"github.com/yito0000/repowiki/internal/platform/vcs"
)

// PkgsiteOptions は pkg.go.dev へのリンクの判定の設定。
type PkgsiteOptions struct {
	// Mode は auto、always、never、または社内の pkgsite の URL。空は auto とみなす。
	Mode string
	// PseudoVersion はタグのないコミットで疑似バージョン付きのリンクを書くことを示す。
	PseudoVersion bool
}

// 公開のホスト。ネットワークに問い合わせず、GOPRIVATE も読まずに静的に判定する。
var publicHosts = []string{
	"github.com/", "gitlab.com/", "bitbucket.org/", "codeberg.org/", "git.sr.ht/",
	"golang.org/x/", "google.golang.org/", "cloud.google.com/go", "go.googlesource.com/",
	"gopkg.in/", "k8s.io/", "sigs.k8s.io/", "go.uber.org/", "go.opentelemetry.io/", "honnef.co/",
}

func isPublicHost(modulePath string) bool {
	for _, h := range publicHosts {
		if strings.HasPrefix(modulePath, h) || modulePath+"/" == h {
			return true
		}
	}
	return false
}

// moduleVersion は解析したコミットに付いたタグから、モジュールのバージョンを決める。
// サブディレクトリのモジュールは "<dir>/v1.2.3" の形のタグを使う。
// タグがなく疑似バージョンが有効なら、疑似バージョンを返す。
func moduleVersion(modulePath, moduleDir string, info vcs.Info, pseudo bool) string {
	prefix := ""
	if moduleDir != "" && moduleDir != "." {
		prefix = moduleDir + "/"
	}
	_, pathMajor, _ := module.SplitPathVersion(modulePath)
	best := ""
	for _, tag := range info.Tags {
		v, ok := strings.CutPrefix(tag, prefix)
		if !ok || !semver.IsValid(v) || semver.Build(v) != "" || module.CheckPathMajor(v, pathMajor) != nil {
			continue
		}
		if best == "" || semver.Compare(v, best) > 0 {
			best = v
		}
	}
	if best != "" || !pseudo || info.Commit == "" {
		return best
	}
	rev := info.Commit
	if len(rev) > 12 {
		rev = rev[:12]
	}
	return module.PseudoVersion(module.PathMajorPrefix(pathMajor), "", info.CommitTime, rev)
}

// pkgsiteURL はパッケージの pkg.go.dev（または社内の pkgsite）のページの URL を返す。
// リンクしない場合は空文字列を返し、ページには公開 API の一覧を書く。
func pkgsiteURL(opts PkgsiteOptions, modulePath, moduleDir, importPath string, info vcs.Info) string {
	version := moduleVersion(modulePath, moduleDir, info, opts.PseudoVersion)
	base := "https://pkg.go.dev"
	switch opts.Mode {
	case "never":
		return ""
	case "", "auto":
		if !isPublicHost(modulePath) || version == "" {
			return ""
		}
	case "always":
	default:
		base = strings.TrimRight(opts.Mode, "/")
	}
	u := base + "/" + importPath
	if version != "" {
		u += "@" + version
	}
	return u
}
