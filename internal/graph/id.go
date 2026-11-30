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

// MakeTargetID は Makefile のターゲットの ID を返す。例：make:Makefile#build
func MakeTargetID(makefile, target string) string { return "make:" + FileID(makefile) + "#" + target }

// DockerStageID は Dockerfile のステージの ID を返す。名前のないステージは 0 から数えた番号を名前の代わりにする。
// 例：docker:Dockerfile#build
func DockerStageID(dockerfile, stage string) string {
	return "docker:" + FileID(dockerfile) + "#" + stage
}

// ReleaseTargetID はリリース自動化の設定の ID を返す。例：release:.goreleaser.yaml
func ReleaseTargetID(relPath string) string { return "release:" + FileID(relPath) }

// TagID は git のタグの ID を返す。例：git:tag/v1.2.0
func TagID(name string) string { return "git:tag/" + name }

// DocSectionID は文書の節の ID を返す。headings は祖先から自分までの見出し。例：docs/testing.md#テスト方針/境界値
// 祖先まで含めても重なる節の "~2" などの付け足しは、呼ぶ側が headings の最後の要素に付ける。
func DocSectionID(relPath string, headings []string) string {
	return FileID(relPath) + "#" + strings.Join(headings, "/")
}

// TableID はテーブルの ID を返す。source はスキーマの出どころ（マイグレーションのディレクトリ、スキーマ定義のファイル、
// ORM のモデルのパッケージ）。例：db:db/migrations#public.orders
func TableID(source, schema, table string) string { return "db:" + source + "#" + schema + "." + table }

// ColumnID は列の ID を返す。例：db:db/migrations#public.orders.customer_id
func ColumnID(source, schema, table, column string) string {
	return TableID(source, schema, table) + "." + column
}

// IndexID はインデックスの ID を返す。PostgreSQL のインデックスの名前はスキーマの中で一意なので、テーブルではなくスキーマで区切る。
// 例：db:db/migrations#index:public.orders_status_idx
func IndexID(source, schema, name string) string {
	return "db:" + source + "#index:" + schema + "." + name
}

// TerraformID は Terraform のリソース、データソース、モジュールの呼び出しの ID を返す。
// ファイルを移しても変わらないよう、モジュールのディレクトリとアドレスで作る。例：infra#aws_vpc.main、infra#module.vpc
func TerraformID(moduleDir, address string) string { return FileID(moduleDir) + "#" + address }

// KubernetesID は Kubernetes のリソースの ID を返す。例：deploy/app.yaml#Deployment/api
func KubernetesID(file, kind, name string) string { return FileID(file) + "#" + kind + "/" + name }

// ComposeID は Compose のサービスの ID を返す。例：docker-compose.yml#services.api
func ComposeID(file, service string) string { return FileID(file) + "#services." + service }

// TestFuncID はテスト関数のノードの ID を返す。宣言の ID の前に "test:" を付ける。例：test:example.com/mod/core#TestRun
func TestFuncID(pkg, name string) string { return "test:" + DeclID(pkg, name) }

// APIOperationID は OpenAPI 定義のオペレーションの ID を返す。例：openapi:api/openapi.yaml#GET /orders/{id}
func APIOperationID(file, method, path string) string {
	return "openapi:" + FileID(file) + "#" + method + " " + path
}

// RPCMethodID は .proto のサービスのメソッドの ID を返す。例：proto:proto/order.proto#OrderService.Get
func RPCMethodID(file, service, method string) string {
	return "proto:" + FileID(file) + "#" + service + "." + method
}

// HelmChartID は Helm のチャートの ID を返す。例：charts/app#Chart
func HelmChartID(dir string) string { return FileID(dir) + "#Chart" }
