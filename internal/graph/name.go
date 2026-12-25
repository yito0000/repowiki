package graph

import (
	"strings"

	"golang.org/x/mod/module"
)

// ShortPackage は、宣言の名前に付けるパッケージ名の代わりに、パスの最後の要素（メジャーバージョンの /vN や gopkg.in の .vN を除く）を返す。
// リポジトリ内のパッケージでは、モジュールのルートのほかの /vN は api/v2 のようなディレクトリの名前なので、除かない。
func ShortPackage(g *Graph, pkg string) string {
	n, _ := g.Node(pkg)
	if pd, ok := Data[*PackageData](n); ok && pd.ImportPath != pd.Module {
		return pkg[strings.LastIndex(pkg, "/")+1:]
	}
	return LastPathElem(pkg)
}

// LastPathElem は、パッケージかモジュールのパスの最後の要素を返す。github.com/redis/go-redis/v9 は go-redis、gopkg.in/yaml.v3 は yaml にする。
func LastPathElem(path string) string {
	if prefix, _, ok := module.SplitPathVersion(path); ok && prefix != "" {
		path = prefix
	}
	return path[strings.LastIndex(path, "/")+1:]
}
