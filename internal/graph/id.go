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

// WorkflowID は CI のワークフローの ID（定義ファイルのリポジトリのルートからの相対パス）を返す。
func WorkflowID(relPath string) string { return FileID(relPath) }

// JobID は CI のジョブの ID を返す。例：.github/workflows/ci.yml#jobs.test
func JobID(workflowPath, job string) string { return WorkflowID(workflowPath) + "#jobs." + job }

// StepID はジョブの n 番め（0 から）のステップの ID を返す。
func StepID(workflowPath, job string, n int) string {
	return JobID(workflowPath, job) + ".steps." + strconv.Itoa(n)
}

// EndpointID は HTTP のエンドポイントの ID を返す。例：http:example.com/mod/api#NewRouter GET /orders/{id}
func EndpointID(registrar, method, path string) string {
	return "http:" + registrar + " " + method + " " + path
}

// CommandID は CLI のコマンドの ID を返す。例：cli:repowiki generate
func CommandID(path string) string { return "cli:" + path }

// FlagID は CLI のフラグの ID を返す。例：cli:repowiki generate --out
func FlagID(commandPath, name string) string { return "cli:" + commandPath + " --" + name }

// ServiceID は gRPC のサービスの ID を返す。例：grpc:example.com/mod/pb#OrderService
func ServiceID(pkg, name string) string { return "grpc:" + pkg + "#" + name }

// StructConfigID は struct タグの設定のキーの ID を返す。例：config:example.com/mod/internal/config#Config server.port
func StructConfigID(structID, key string) string { return "config:" + structID + " " + key }

// EnvConfigID は環境変数の設定のキーの ID を返す。
func EnvConfigID(name string) string { return "config:env:" + name }

// ViperConfigID は viper の設定のキーの ID を返す。
func ViperConfigID(key string) string { return "config:viper:" + key }
