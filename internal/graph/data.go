package graph

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
)

// NodeData はノードの種類ごとの属性。
// HashInput は根拠の版にする内容ハッシュの対象を返す。位置（ファイルと行）を含めてはならない。
type NodeData interface {
	HashInput() []byte
}

// EdgeData は辺の種類ごとの属性。
type EdgeData interface {
	edgeData()
}

// sorter を実装する属性は、AddNode の時点で集合的なスライスを並べ替える。
type sorter interface {
	sortSlices()
}

// Data はノードの属性を型 T として読む。属性の型が T でなければ ok は false になる。
func Data[T NodeData](n Node) (T, bool) {
	v, ok := n.Data.(T)
	return v, ok
}

// EdgeAttr は辺の属性を型 T として読む。属性の型が T でなければ ok は false になる。
func EdgeAttr[T EdgeData](e Edge) (T, bool) {
	v, ok := e.Data.(T)
	return v, ok
}

// ContentHash はノードの根拠の版として使う内容ハッシュを "sha256:<16 進>" の形で返す。
func ContentHash(n Node) string {
	var in []byte
	if n.Data != nil {
		in = n.Data.HashInput()
	}
	sum := sha256.Sum256(in)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// Marshal はノードを決定的なバイト列に直列化する。
func Marshal(n Node) ([]byte, error) {
	return json.Marshal(struct {
		ID       string   `json:"id"`
		Kind     NodeKind `json:"kind"`
		Name     string   `json:"name"`
		Location Location `json:"location"`
		Data     NodeData `json:"data,omitempty"`
	}{n.ID, n.Kind, n.Name, n.Location, n.Data})
}

func jsonHash(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		// 属性は文字列と数値と真偽値だけでできているので失敗しない
		panic(err)
	}
	return b
}

// ModuleData はモジュール（go.mod 一つ）の属性。
type ModuleData struct {
	Path      string    `json:"path"`
	Dir       string    `json:"dir"` // リポジトリのルートからの相対パス。ルートは "."
	GoVersion string    `json:"goVersion,omitempty"`
	Toolchain string    `json:"toolchain,omitempty"`
	Requires  []Require `json:"requires,omitempty"`
	Replaces  []Replace `json:"replaces,omitempty"`
}

type Require struct {
	Path     string `json:"path"`
	Version  string `json:"version"`
	Indirect bool   `json:"indirect,omitempty"`
}

type Replace struct {
	OldPath    string `json:"oldPath"`
	OldVersion string `json:"oldVersion,omitempty"`
	NewPath    string `json:"newPath"`
	NewVersion string `json:"newVersion,omitempty"`
}

func (d *ModuleData) HashInput() []byte { return jsonHash(d) }

func (d *ModuleData) sortSlices() {
	sort.Slice(d.Requires, func(i, j int) bool { return d.Requires[i].Path < d.Requires[j].Path })
	sort.Slice(d.Replaces, func(i, j int) bool {
		if d.Replaces[i].OldPath != d.Replaces[j].OldPath {
			return d.Replaces[i].OldPath < d.Replaces[j].OldPath
		}
		return d.Replaces[i].OldVersion < d.Replaces[j].OldVersion
	})
}

// PackageData はパッケージの属性。
type PackageData struct {
	ImportPath string `json:"importPath"`
	Name       string `json:"name"`
	Module     string `json:"module"`
	Dir        string `json:"dir"` // リポジトリのルートからの相対パス
	Doc        string `json:"doc,omitempty"`
	// XTest は `_test` で終わる外部テストパッケージであることを示す。
	XTest bool `json:"xtest,omitempty"`
	// DynamicConfigKeys は、引数が定数でなく静的に特定できない設定の取得の数。
	DynamicConfigKeys int `json:"dynamicConfigKeys,omitempty"`
}

func (d *PackageData) HashInput() []byte { return jsonHash(d) }

// ExcludeReason はビルドから除外されたファイルの理由。
type ExcludeReason string

const (
	ExcludedBuildConstraints ExcludeReason = "build-constraints"
	ExcludedCgo              ExcludeReason = "cgo"
)

// FileData はソースファイルの属性。
type FileData struct {
	Path            string        `json:"path"`
	Test            bool          `json:"test,omitempty"`
	BuildConstraint string        `json:"buildConstraint,omitempty"`
	Excluded        ExcludeReason `json:"excluded,omitempty"`
	Generated       bool          `json:"generated,omitempty"`
	// Generator は生成コードの先頭行から読んだツール名。
	Generator string `json:"generator,omitempty"`
	// GeneratedFrom は生成コードの先頭付近のコメントに書かれた入力ファイル。
	GeneratedFrom []string `json:"generatedFrom,omitempty"`
	// GoGenerate はこのファイルにある //go:generate 指示（"//go:generate" を除いた本文）。
	GoGenerate []GoGenerate `json:"goGenerate,omitempty"`
	Imports    []string     `json:"imports,omitempty"`
}

type GoGenerate struct {
	Command string `json:"command"`
	Line    int    `json:"line"`
}

func (d *FileData) HashInput() []byte {
	// 行番号は位置なのでハッシュから外す
	c := *d
	c.GoGenerate = nil
	for _, g := range d.GoGenerate {
		c.GoGenerate = append(c.GoGenerate, GoGenerate{Command: g.Command})
	}
	return jsonHash(&c)
}

func (d *FileData) sortSlices() {
	sort.Strings(d.GeneratedFrom)
	sort.Strings(d.Imports)
	// //go:generate は実行順に意味があるので並べ替えない
}

// DeclData は Go の宣言（型、関数、メソッド、インターフェース）の属性。
type DeclData struct {
	Package   string `json:"package"`
	Receiver  string `json:"receiver,omitempty"`
	Exported  bool   `json:"exported,omitempty"`
	Signature string `json:"signature"`
	Synopsis  string `json:"synopsis,omitempty"`
	// Source は doc コメントを含む宣言のソースを go/format で整形したもの。内容ハッシュの対象になる。
	Source string `json:"source"`
	// TestDouble は、テストファイルで定義されて本体のインターフェースを実装する型か、生成されたモックの型であることを示す。内容ハッシュには入れない。
	TestDouble bool `json:"testDouble,omitempty"`
}

func (d *DeclData) HashInput() []byte { return []byte(d.Source) }

// ImplementsData は implements の辺の属性。
type ImplementsData struct {
	// Explicit は `var _ I = (*T)(nil)` のように実装をコンパイル時に確かめていることを示す。
	Explicit bool `json:"explicit,omitempty"`
}

func (ImplementsData) edgeData() {}

// WorkflowData は CI のワークフローの属性。CI の種類によらず同じ形で持つ。
type WorkflowData struct {
	// System は CI の種類（例：github-actions）。
	System string `json:"system"`
	Path   string `json:"path"`
	Name   string `json:"name,omitempty"`
	// Triggers はワークフローを動かすイベント。イベント名の順に並べる。
	Triggers []Trigger `json:"triggers,omitempty"`
}

// Trigger はワークフローを動かすイベントと、その絞り込み。パターンは書かれた文字列のまま持つ。
type Trigger struct {
	Event          string   `json:"event"`
	Branches       []string `json:"branches,omitempty"`
	BranchesIgnore []string `json:"branchesIgnore,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	TagsIgnore     []string `json:"tagsIgnore,omitempty"`
	Paths          []string `json:"paths,omitempty"`
	PathsIgnore    []string `json:"pathsIgnore,omitempty"`
	// Types はイベントの種類の絞り込み（例：release の published）。
	Types []string `json:"types,omitempty"`
	// Schedules は schedule のイベントの cron の式。
	Schedules []string `json:"schedules,omitempty"`
}

func (d *WorkflowData) HashInput() []byte { return jsonHash(d) }

func (d *WorkflowData) sortSlices() {
	// パターンは書かれた順に意味がある（"!" の否定）ので並べ替えない。イベントだけ名前の順にする
	sort.Slice(d.Triggers, func(i, j int) bool { return d.Triggers[i].Event < d.Triggers[j].Event })
}

// JobData は CI のジョブの属性。
type JobData struct {
	Workflow string `json:"workflow"` // ワークフローのノード ID
	Key      string `json:"key"`      // 定義ファイルの中のジョブの識別子
	Name     string `json:"name,omitempty"`
	RunsOn   string `json:"runsOn,omitempty"`
	// Environment はデプロイ先の環境（GitHub Actions の environment）。
	Environment string `json:"environment,omitempty"`
	// Uses は再利用するワークフローの参照。
	Uses  string   `json:"uses,omitempty"`
	Needs []string `json:"needs,omitempty"` // 書かれたままの依存先のジョブの識別子
}

func (d *JobData) HashInput() []byte { return jsonHash(d) }

func (d *JobData) sortSlices() { sort.Strings(d.Needs) }

// StepData は CI のステップの属性。Uses と Run のどちらか一方を持つ。
type StepData struct {
	Job   string `json:"job"` // ジョブのノード ID
	Index int    `json:"index"`
	Name  string `json:"name,omitempty"`
	// Uses はアクションの参照から版を除いたもの（例：actions/setup-go）。
	Uses    string `json:"uses,omitempty"`
	Version string `json:"version,omitempty"`
	Run     string `json:"run,omitempty"`
	// With はアクションに渡す入力のうち、文字列で書かれたもの。
	With map[string]string `json:"with,omitempty"`
}

func (d *StepData) HashInput() []byte { return jsonHash(d) }

// CallsData は calls の辺の属性。
type CallsData struct {
	// Candidate は、インターフェースや関数の値を通した呼び出しで、実際に呼ばれるかが断定できない候補であることを示す。
	Candidate bool `json:"candidate,omitempty"`
}

func (CallsData) edgeData() {}

// EndpointData は HTTP のエンドポイントの属性。
type EndpointData struct {
	// Method は HTTP のメソッド。決まらなければ ANY。
	Method string `json:"method"`
	Path   string `json:"path"`
	// Registrar は登録の行を含む関数の ID。
	Registrar string `json:"registrar"`
	// Router はルータのパッケージ（net/http、github.com/go-chi/chi/v5 など）。
	Router string `json:"router,omitempty"`
	// PrefixUnknown は、パスの前置きを静的に特定できず、登録の行のパスのまま入れたことを示す。
	PrefixUnknown bool `json:"prefixUnknown,omitempty"`
	// FallbackStatus は、ハンドラ内のメソッドの分岐のどれにも当たらないときの応答のステータスコード。
	FallbackStatus int `json:"fallbackStatus,omitempty"`
	// ViaImport は、外部パッケージの init による DefaultServeMux への登録であることを示す。
	ViaImport bool `json:"viaImport,omitempty"`
	// Source は import による登録の登録元のパッケージ。
	Source string `json:"source,omitempty"`
	// ImportChain はリポジトリのパッケージから登録元のパッケージに至る import の経路の一つ。
	ImportChain []string `json:"importChain,omitempty"`
	// Exposure は import による登録が公開されるかの判定（exposed、not-exposed、unknown）。
	Exposure string `json:"exposure,omitempty"`
}

func (d *EndpointData) HashInput() []byte { return jsonHash(d) }

// 公開の判定の値。
const (
	Exposed         = "exposed"
	NotExposed      = "not-exposed"
	ExposureUnknown = "unknown"
)

// CommandData は CLI のコマンドの属性。
type CommandData struct {
	// Path はルートからのコマンドの名前の列（例：repowiki generate）。
	Path      string `json:"path"`
	Framework string `json:"framework"` // flag、cobra
	Short     string `json:"short,omitempty"`
}

func (d *CommandData) HashInput() []byte { return jsonHash(d) }

// FlagData は CLI のフラグの属性。定数でなかった項目は空にする。
type FlagData struct {
	Command   string `json:"command"` // コマンドのノード ID
	Name      string `json:"name"`
	Shorthand string `json:"shorthand,omitempty"`
	Type      string `json:"type"`
	Default   string `json:"default,omitempty"`
	Usage     string `json:"usage,omitempty"`
}

func (d *FlagData) HashInput() []byte { return jsonHash(d) }

// ServiceData は gRPC のサービスの属性。
type ServiceData struct {
	Name string `json:"name"`
	// Register は登録の関数の ID（Register<サービス名>Server）。
	Register string `json:"register"`
}

func (d *ServiceData) HashInput() []byte { return jsonHash(d) }

// 設定のキーの出どころ。
const (
	ConfigStruct = "struct"
	ConfigEnv    = "env"
	ConfigViper  = "viper"
)

// ConfigKeyData は設定のキーの属性。
type ConfigKeyData struct {
	Source string `json:"source"`
	Key    string `json:"key"`
	// Struct は struct タグのキーの、設定構造体の宣言の ID。
	Struct  string `json:"struct,omitempty"`
	Tag     string `json:"tag,omitempty"` // yaml、json、env など
	Type    string `json:"type,omitempty"`
	Default string `json:"default,omitempty"`
}

func (d *ConfigKeyData) HashInput() []byte { return jsonHash(d) }

// ExternalData は、リポジトリが参照する外部パッケージの宣言の属性。要約はせず、pkg.go.dev にリンクする。
type ExternalData struct {
	Package   string `json:"package"`
	Name      string `json:"name"`
	Signature string `json:"signature,omitempty"`
	Doc       string `json:"doc,omitempty"`
	// Version はモジュールのバージョン。標準ライブラリは Go の版。
	Version  string `json:"version"`
	Standard bool   `json:"standard,omitempty"`
}

// HashInput は版から計算する。doc コメントや宣言の中身は版が決まれば決まるので含めない。
func (d *ExternalData) HashInput() []byte {
	return jsonHash(struct{ Package, Name, Version string }{d.Package, d.Name, d.Version})
}

// PkgGoDevURL は外部の宣言の pkg.go.dev のページを返す。
func (d *ExternalData) PkgGoDevURL() string {
	u := "https://pkg.go.dev/" + d.Package
	if d.Name != "" {
		u += "#" + d.Name
	}
	return u
}

// MakeTargetData は Makefile のターゲットの属性。変数は展開せず、書かれた文字列のまま持つ。
type MakeTargetData struct {
	File   string `json:"file"`
	Target string `json:"target"`
	// Prerequisites は前提のターゲット。書かれた順に持つ。
	Prerequisites []string `json:"prerequisites,omitempty"`
	// Recipe はレシピの行（先頭のタブを除く）。
	Recipe []string `json:"recipe,omitempty"`
	// Phony は .PHONY に挙げられていることを示す。
	Phony bool `json:"phony,omitempty"`
	// Default は、引数なしの make で作られる、ファイルの最初のターゲットであることを示す。
	Default bool `json:"default,omitempty"`
}

func (d *MakeTargetData) HashInput() []byte { return jsonHash(d) }

// DockerStageData は Dockerfile のステージの属性。
type DockerStageData struct {
	File string `json:"file"`
	// Name は AS で付けた名前。なければ空。
	Name  string `json:"name,omitempty"`
	Index int    `json:"index"`
	// Base は FROM のイメージ（別のステージの名前のこともある）。
	Base string `json:"base"`
	// CopyFrom は COPY --from で取り込むステージかイメージ。書かれた順に持つ。
	CopyFrom []string `json:"copyFrom,omitempty"`
	// Final はファイルの最後のステージ（--target を指定しないビルドの結果）であることを示す。
	Final bool `json:"final,omitempty"`
	// Artifacts は COPY --from で取り込んだ先のパス。最終ステージでは最終イメージに含まれる成果物になる。
	Artifacts  []string `json:"artifacts,omitempty"`
	Entrypoint string   `json:"entrypoint,omitempty"`
	Cmd        string   `json:"cmd,omitempty"`
	Expose     []string `json:"expose,omitempty"`
}

func (d *DockerStageData) HashInput() []byte { return jsonHash(d) }

// ReleaseTargetData はリリース自動化の設定（GoReleaser など）の属性。書かれていない項目は空にし、ツールの既定値で補わない。
type ReleaseTargetData struct {
	File string `json:"file"`
	Tool string `json:"tool"` // goreleaser
	// GOOS と GOARCH はビルドの対象。すべてのビルドの和を名前の順に持つ。
	GOOS   []string `json:"goos,omitempty"`
	GOARCH []string `json:"goarch,omitempty"`
	// Binaries はビルドする実行ファイルの名前か main のパッケージ。
	Binaries []string `json:"binaries,omitempty"`
	// Formats は成果物の形式（tar.gz、zip、deb など）。
	Formats      []string             `json:"formats,omitempty"`
	Destinations []ReleaseDestination `json:"destinations,omitempty"`
}

// ReleaseDestination は成果物の配布先。Kind は release（GitHub Releases など）、brew、docker、scoop、nfpm、blob、snapcraft など。
type ReleaseDestination struct {
	Kind   string `json:"kind"`
	Target string `json:"target,omitempty"`
}

func (d *ReleaseTargetData) HashInput() []byte { return jsonHash(d) }

func (d *ReleaseTargetData) sortSlices() {
	sort.Strings(d.GOOS)
	sort.Strings(d.GOARCH)
	sort.Strings(d.Binaries)
	sort.Strings(d.Formats)
	sort.Slice(d.Destinations, func(i, j int) bool {
		if d.Destinations[i].Kind != d.Destinations[j].Kind {
			return d.Destinations[i].Kind < d.Destinations[j].Kind
		}
		return d.Destinations[i].Target < d.Destinations[j].Target
	})
}

// TagData は git のタグの属性。
type TagData struct {
	Name string `json:"name"`
	// Commit はタグが指すコミットのハッシュ。注釈付きのタグもコミットまで辿る。
	Commit string `json:"commit"`
}

// HashInput は指すコミットだけから計算する。付け替えたときだけ版が変わる。
func (d *TagData) HashInput() []byte { return []byte(d.Commit) }

// DocSectionData は文書の見出しごとの節の属性。
type DocSectionData struct {
	File string `json:"file"`
	// Headings は祖先から自分までの見出しの文字列。
	Headings []string `json:"headings"`
	Level    int      `json:"level"`
	// Body は見出しの次の行から、次の見出し（子の節を含む）の手前までの本文。
	Body       string      `json:"body,omitempty"`
	CodeBlocks []CodeBlock `json:"codeBlocks,omitempty"`
}

// CodeBlock は節の中のコードブロック。
type CodeBlock struct {
	Lang string `json:"lang,omitempty"`
	Text string `json:"text"`
}

// Heading は節の見出しの文字列を返す。
func (d *DocSectionData) Heading() string {
	if len(d.Headings) == 0 {
		return ""
	}
	return d.Headings[len(d.Headings)-1]
}

// HashInput は節の本文から計算する。子の節の本文は Body に含めないので、子を変えても親の版は変わらない。
func (d *DocSectionData) HashInput() []byte { return []byte(d.Body) }

// テスト関数の種類。
const (
	TestKindTest      = "Test"
	TestKindBenchmark = "Benchmark"
	TestKindFuzz      = "Fuzz"
	TestKindExample   = "Example"
)

// TestFuncData はテスト関数の属性。
type TestFuncData struct {
	// Package はテスト関数のパッケージ（外部テストパッケージなら _test で終わる）。Decl は同じ関数の宣言のノード ID。
	Package string `json:"package"`
	Decl    string `json:"decl"`
	Kind    string `json:"kind"`
	// Parallel は t.Parallel を呼ぶことを示す。
	Parallel bool `json:"parallel,omitempty"`
	// Testdata は参照している testdata 配下のファイル（パッケージのディレクトリからの相対パス）。
	Testdata []string `json:"testdata,omitempty"`
	// Table は、リテラルを range で回して t.Run を呼ぶテーブル駆動テストであることを示す。Cases はケースの数、CaseLiterals は各ケースのソース。
	Table        bool     `json:"table,omitempty"`
	Cases        int      `json:"cases,omitempty"`
	CaseLiterals []string `json:"caseLiterals,omitempty"`
	// Source はテスト関数のソース。内容ハッシュの対象になる。
	Source string `json:"source"`
}

func (d *TestFuncData) HashInput() []byte { return []byte(d.Source) }

func (d *TestFuncData) sortSlices() { sort.Strings(d.Testdata) }

// type-ref の辺の参照のしかた。
const (
	TypeRefField     = "field"
	TypeRefEmbed     = "embed"
	TypeRefSignature = "signature"
)

// TypeRefData は type-ref の辺の属性。
type TypeRefData struct {
	// Via はフィールド（field）、埋め込み（embed）、メソッドのシグネチャ（signature）のいずれか。
	Via string `json:"via"`
	// Name はフィールドかメソッドの名前。
	Name string `json:"name,omitempty"`
}

func (TypeRefData) edgeData() {}

// APIOperationData は OpenAPI 定義（OpenAPI 3 と Swagger 2）の一つのオペレーションの属性。
type APIOperationData struct {
	File   string `json:"file"`
	Method string `json:"method"`
	Path   string `json:"path"`
	// OperationID、Summary、Description は定義に書かれたもの。
	OperationID string `json:"operationId,omitempty"`
	Summary     string `json:"summary,omitempty"`
	Description string `json:"description,omitempty"`
	// Request はリクエストの本文のスキーマの名前、Responses はステータスコードごとのレスポンスのスキーマの名前。
	// インラインのスキーマは型（object など）を、リポジトリの外を指す $ref は参照の文字列のまま入れる。
	Request   []string      `json:"request,omitempty"`
	Responses []APIResponse `json:"responses,omitempty"`
}

// APIResponse は一つのステータスコードのレスポンス。
type APIResponse struct {
	Status string `json:"status"`
	Schema string `json:"schema,omitempty"`
}

func (d *APIOperationData) HashInput() []byte { return jsonHash(d) }

func (d *APIOperationData) sortSlices() {
	sort.Strings(d.Request)
	sort.Slice(d.Responses, func(i, j int) bool { return d.Responses[i].Status < d.Responses[j].Status })
}

// RPCMethodData は .proto のサービスの一つのメソッドの属性。
type RPCMethodData struct {
	File string `json:"file"`
	// Package は .proto の package 文の値。
	Package  string `json:"package,omitempty"`
	Service  string `json:"service"`
	Method   string `json:"method"`
	Request  string `json:"request"`
	Response string `json:"response"`
	// StreamsRequest、StreamsResponse はストリームであることを示す。
	StreamsRequest  bool   `json:"streamsRequest,omitempty"`
	StreamsResponse bool   `json:"streamsResponse,omitempty"`
	Comment         string `json:"comment,omitempty"`
}

func (d *RPCMethodData) HashInput() []byte { return jsonHash(d) }

// スキーマの出どころの種類。
const (
	SchemaMigrate = "golang-migrate"
	SchemaGoose   = "goose"
	SchemaFile    = "schema"
	SchemaORM     = "orm"
)

// TableData はテーブルの属性。
type TableData struct {
	// Source はスキーマの出どころ。Origin はその種類（golang-migrate、goose、schema、orm）。
	Source string `json:"source"`
	Origin string `json:"origin"`
	Schema string `json:"schema"`
	Name   string `json:"name"`
	// Dialect は SQL の方言。PostgreSQL では空で、MySQL では DialectMySQL。
	Dialect string `json:"dialect,omitempty"`
	// Comment は DDL に書かれたテーブルのコメント。
	Comment string `json:"comment,omitempty"`
	// PrimaryKey は主キーの列。定義の順に持つ。
	PrimaryKey  []string     `json:"primaryKey,omitempty"`
	Constraints []Constraint `json:"constraints,omitempty"`
}

// Constraint はテーブルの制約。Kind は primary-key、unique、foreign-key、check のいずれか。
type Constraint struct {
	Kind    string   `json:"kind"`
	Name    string   `json:"name,omitempty"`
	Columns []string `json:"columns,omitempty"`
	// RefTable と RefColumns は外部キーの参照先（スキーマを含む名前）。
	RefTable   string   `json:"refTable,omitempty"`
	RefColumns []string `json:"refColumns,omitempty"`
	OnDelete   string   `json:"onDelete,omitempty"`
	// Expr は CHECK の式。
	Expr string `json:"expr,omitempty"`
}

// QualifiedName は <スキーマ>.<テーブル> を返す。
func (d *TableData) QualifiedName() string { return d.Schema + "." + d.Name }

// DialectMySQL は MySQL の方言。
const DialectMySQL = "mysql"

// DisplayName はページに書くテーブルの名前を返す。
func (d *TableData) DisplayName() string { return d.DisplayRef(d.QualifiedName()) }

// DisplayRef は、同じ出どころのテーブルの修飾した名前を、ページに書く名前にする。
// MySQL には public というスキーマがないので、スキーマ名を書いていないテーブルに付けた public を外す。
func (d *TableData) DisplayRef(qualified string) string {
	if d.Dialect == DialectMySQL {
		return strings.TrimPrefix(qualified, "public.")
	}
	return qualified
}

func (d *TableData) HashInput() []byte { return jsonHash(d) }

// ColumnData は列の属性。Position は 0 から数えた定義の順で、直列化しても並びを保つ。
type ColumnData struct {
	Table      string `json:"table"` // テーブルのノード ID
	Name       string `json:"name"`
	Position   int    `json:"position"`
	Type       string `json:"type"`
	NotNull    bool   `json:"notNull,omitempty"`
	Default    string `json:"default,omitempty"`
	PrimaryKey bool   `json:"primaryKey,omitempty"`
	Comment    string `json:"comment,omitempty"`
}

func (d *ColumnData) HashInput() []byte { return jsonHash(d) }

// IndexData はインデックスの属性。
type IndexData struct {
	Table   string   `json:"table"` // テーブルのノード ID
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
	Unique  bool     `json:"unique,omitempty"`
	Method  string   `json:"method,omitempty"`
	Where   string   `json:"where,omitempty"`
}

func (d *IndexData) HashInput() []byte { return jsonHash(d) }

// ForeignKeyData は foreign-key の辺の属性。
type ForeignKeyData struct {
	// Inferred は、制約ではなく列名（customer_id など）から推定したことを示す。
	Inferred   bool   `json:"inferred,omitempty"`
	Constraint string `json:"constraint,omitempty"`
}

func (ForeignKeyData) edgeData() {}

// HandlesData は、実装を一つに決められないインターフェースのメソッドへの handles の辺の属性。
// このとき、辺の先（インターフェースのメソッド）のノードはない。
type HandlesData struct {
	// Interface はメソッドを宣言したインターフェースの ID。
	Interface string `json:"interface"`
	// Candidates は実装の候補のメソッドの ID。求められなければ空。
	Candidates []string `json:"candidates,omitempty"`
}

func (HandlesData) edgeData() {}

// MapsToData は maps-to の辺の属性。
type MapsToData struct {
	// Via は対応を決めた手がかり（gorm、db、TableName、sqlc）。
	Via string `json:"via"`
}

func (MapsToData) edgeData() {}

// IaC の種類。
const (
	InfraTerraform  = "terraform"
	InfraKubernetes = "kubernetes"
	InfraCompose    = "compose"
	InfraHelm       = "helm"
)

// InfraResourceData は IaC のリソースの属性。
type InfraResourceData struct {
	System string `json:"system"`
	// Kind はリソースの種類（aws_vpc、Deployment、service、chart など）。Name はリソースの名前。
	Kind string `json:"kind"`
	Name string `json:"name"`
	// Module は Terraform のモジュールのディレクトリ。Data はデータソースであることを示す。
	Module string `json:"module,omitempty"`
	Data   bool   `json:"data,omitempty"`
	// Namespace は Kubernetes の名前空間。書かれていなければ空。
	Namespace string `json:"namespace,omitempty"`
	// Attributes は定数で書かれた主な属性（cidr_block、instance_type、replicas、image など）。
	Attributes map[string]string `json:"attributes,omitempty"`
	// Labels は Kubernetes のラベル（ワークロードではテンプレートのラベル）。
	Labels map[string]string `json:"labels,omitempty"`
	// EnvValues は環境（tfvars のファイルや Kustomize の overlay）ごとの属性の値。環境の名前、属性の名前の順に並べる。
	EnvValues []EnvValue `json:"envValues,omitempty"`
	// Presence は count や for_each によって環境ごとに有無が変わるときの、環境ごとの有無。
	Presence []EnvPresence `json:"presence,omitempty"`
	// Multiple は for_each や count で一つのノードが複数のリソースを表しうることを示す。
	Multiple bool `json:"multiple,omitempty"`
	// Undetermined は count や for_each の値を静的に決められなかったことを示す（環境による）。
	Undetermined bool `json:"undetermined,omitempty"`
	// NotRendered は Helm のテンプレートを描画していないことを示す。
	NotRendered bool `json:"notRendered,omitempty"`
	// Templates は Helm のテンプレートに書かれたリソース（描画していない値のまま）。
	Templates []HelmTemplate `json:"templates,omitempty"`
}

// EnvValue は一つの環境での属性の値。
type EnvValue struct {
	Env   string `json:"env"`
	Attr  string `json:"attr"`
	Value string `json:"value"`
}

// EnvPresence は一つの環境でのリソースの有無。
type EnvPresence struct {
	Env     string `json:"env"`
	Present bool   `json:"present"`
}

// HelmTemplate は Helm のテンプレートのファイルに書かれたリソース。Name は {{ }} を含みうる描画していない値。
type HelmTemplate struct {
	File string `json:"file"`
	Kind string `json:"kind"`
	Name string `json:"name,omitempty"`
}

func (d *InfraResourceData) HashInput() []byte { return jsonHash(d) }

func (d *InfraResourceData) sortSlices() {
	sort.Slice(d.EnvValues, func(i, j int) bool {
		if d.EnvValues[i].Env != d.EnvValues[j].Env {
			return d.EnvValues[i].Env < d.EnvValues[j].Env
		}
		return d.EnvValues[i].Attr < d.EnvValues[j].Attr
	})
	sort.Slice(d.Presence, func(i, j int) bool { return d.Presence[i].Env < d.Presence[j].Env })
}

// InfraModuleCallData は展開しない Terraform のモジュールの呼び出しの属性。
type InfraModuleCallData struct {
	Module  string `json:"module"` // 呼び出すモジュールのディレクトリ
	Name    string `json:"name"`
	Source  string `json:"source"`
	Version string `json:"version,omitempty"`
}

func (d *InfraModuleCallData) HashInput() []byte { return jsonHash(d) }
