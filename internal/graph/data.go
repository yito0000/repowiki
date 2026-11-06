package graph

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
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
