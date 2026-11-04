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
