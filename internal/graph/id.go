package graph

import (
	"strconv"
	"strings"
)

// ModuleID はモジュールの ID を返す。ルートのパッケージのインポートパスと衝突しないよう "mod:" を前に付ける。
func ModuleID(modulePath string) string { return "mod:" + modulePath }

// PackageID はパッケージの ID（インポートパス）を返す。
func PackageID(importPath string) string { return importPath }

// DeclID は Go の宣言の ID を返す。パッケージパスが "." を含みうるので "#" で区切る。
func DeclID(importPath, name string) string { return importPath + "#" + name }

// MethodID はメソッドの ID を返す。
func MethodID(importPath, receiver, name string) string {
	return importPath + "#" + receiver + "." + name
}

// InitID はパッケージの n 番めの init の ID を返す。番号はファイル名の順、ファイル内の出現順に 0 から振る。
func InitID(importPath string, n int) string {
	return importPath + "#init." + strconv.Itoa(n)
}

// FileID はファイルの ID（リポジトリのルートからのスラッシュ区切りの相対パス）を返す。
// 実行する OS によらず同じ ID になるよう、"\" も区切りとして扱う。
func FileID(relPath string) string {
	p := strings.ReplaceAll(relPath, `\`, "/")
	for strings.HasPrefix(p, "./") {
		p = p[2:]
	}
	return p
}
