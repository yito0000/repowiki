// Package apidef はリポジトリ内の API 定義（OpenAPI 3 と Swagger 2 の定義ファイル、.proto）を読み、
// オペレーションとメソッドを構造グラフに入れて、コードから検出したエンドポイントと gRPC のサービスに結ぶ。
// 定義の検証はせず、リポジトリの外を指す $ref は辿らない。
package apidef

import (
	"errors"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/repofs"
)

// skipDirs は降りないディレクトリ。
var skipDirs = map[string]bool{"vendor": true, "testdata": true, "node_modules": true, "third_party": true}

var httpMethods = []string{"get", "put", "post", "delete", "options", "head", "patch", "trace"}

// Analyze は repoRoot の API 定義を読み、g にノードを足して、エンドポイントと gRPC のサービスへの辺を張る。
// Go の解析の後に呼ぶ。outDir（repowiki の出力先）の下は読まない。
func Analyze(repoRoot, outDir string, g *graph.Graph, warn func(string)) error {
	if warn == nil {
		warn = func(string) {}
	}
	var specs, protos []string
	err := filepath.WalkDir(repoRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrPermission) || (p == repoRoot && errors.Is(err, fs.ErrNotExist)) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			if p == repoRoot {
				return nil
			}
			if name := d.Name(); skipDirs[name] || strings.HasPrefix(name, ".") || (outDir != "" && samePath(p, outDir)) {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(repoRoot, p)
		rel = filepath.ToSlash(rel)
		switch ext := strings.ToLower(filepath.Ext(d.Name())); ext {
		case ".proto":
			protos = append(protos, rel)
		case ".yaml", ".yml", ".json":
			specs = append(specs, rel)
		}
		return nil
	})
	if err != nil {
		return err
	}
	sort.Strings(specs)
	sort.Strings(protos)
	read := func(rel string) ([]byte, error) { return repofs.ReadFile(repoRoot, rel) }
	for _, rel := range specs {
		data, err := read(rel)
		if errors.Is(err, repofs.ErrOutside) {
			continue // 外を指すリンクは読まない。警告は cmd/repowiki がまとめて出す
		}
		if err != nil {
			return err
		}
		for _, n := range parseOpenAPI(rel, data) {
			if err := g.AddNode(n); err != nil {
				warn(err.Error())
			}
		}
	}
	for _, rel := range protos {
		data, err := read(rel)
		if errors.Is(err, repofs.ErrOutside) {
			continue
		}
		if err != nil {
			return err
		}
		nodes, err := parseProto(rel, data)
		if err != nil {
			warn(rel + ": " + err.Error())
			continue
		}
		for _, n := range nodes {
			if err := g.AddNode(n); err != nil {
				warn(err.Error())
			}
		}
	}
	Link(g)
	return nil
}

func samePath(a, b string) bool {
	aa, err1 := filepath.Abs(a)
	bb, err2 := filepath.Abs(b)
	return err1 == nil && err2 == nil && strings.EqualFold(filepath.Clean(aa), filepath.Clean(bb))
}

// parseOpenAPI は一つのファイルを OpenAPI 3 か Swagger 2 の定義として読む。どちらでもなければ何も返さない。
// JSON も YAML として読む。
func parseOpenAPI(rel string, data []byte) []graph.Node {
	var doc struct {
		OpenAPI  string                          `yaml:"openapi"`
		Swagger  string                          `yaml:"swagger"`
		BasePath string                          `yaml:"basePath"`
		Paths    map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil || (doc.OpenAPI == "" && doc.Swagger == "") || len(doc.Paths) == 0 {
		return nil
	}
	swagger := doc.Swagger != ""
	var out []graph.Node
	for p, item := range doc.Paths {
		for _, m := range httpMethods {
			opNode, ok := item[m]
			if !ok {
				continue
			}
			var op struct {
				OperationID string               `yaml:"operationId"`
				Summary     string               `yaml:"summary"`
				Description string               `yaml:"description"`
				RequestBody yaml.Node            `yaml:"requestBody"`
				Parameters  []yaml.Node          `yaml:"parameters"`
				Responses   map[string]yaml.Node `yaml:"responses"`
			}
			if err := opNode.Decode(&op); err != nil {
				continue
			}
			full := p
			if swagger && doc.BasePath != "" && doc.BasePath != "/" {
				full = strings.TrimRight(doc.BasePath, "/") + p
			}
			method := strings.ToUpper(m)
			d := &graph.APIOperationData{File: rel, Method: method, Path: full, OperationID: op.OperationID, Summary: op.Summary, Description: op.Description}
			if swagger {
				for _, prm := range op.Parameters {
					var pp struct {
						In     string    `yaml:"in"`
						Schema yaml.Node `yaml:"schema"`
					}
					if prm.Decode(&pp) == nil && pp.In == "body" {
						if s := schemaName(&pp.Schema); s != "" {
							d.Request = append(d.Request, s)
						}
					}
				}
			} else if op.RequestBody.Kind != 0 {
				d.Request = append(d.Request, contentSchemas(&op.RequestBody)...)
			}
			for status, resp := range op.Responses {
				var r struct {
					Schema yaml.Node `yaml:"schema"`
				}
				var schemas []string
				if swagger {
					if resp.Decode(&r) == nil {
						if s := schemaName(&r.Schema); s != "" {
							schemas = append(schemas, s)
						}
					}
				} else {
					schemas = contentSchemas(&resp)
				}
				if ref := refOf(&resp); ref != "" && len(schemas) == 0 {
					schemas = append(schemas, refName(ref))
				}
				if len(schemas) == 0 {
					d.Responses = append(d.Responses, graph.APIResponse{Status: status})
				}
				for _, s := range schemas {
					d.Responses = append(d.Responses, graph.APIResponse{Status: status, Schema: s})
				}
			}
			line := opNode.Line
			out = append(out, graph.Node{ID: graph.APIOperationID(rel, method, full), Kind: graph.KindAPIOperation, Name: method + " " + full,
				Location: graph.Location{File: rel, StartLine: line}, Data: d})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// contentSchemas は OpenAPI 3 の requestBody か response の content の下のスキーマの名前を返す。
func contentSchemas(n *yaml.Node) []string {
	if ref := refOf(n); ref != "" {
		return []string{refName(ref)}
	}
	var body struct {
		Content map[string]struct {
			Schema yaml.Node `yaml:"schema"`
		} `yaml:"content"`
	}
	if n.Decode(&body) != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, c := range body.Content {
		if s := schemaName(&c.Schema); s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

// schemaName はスキーマの名前を返す。$ref ならその名前、配列なら要素の名前に [] を付け、インラインなら型の名前にする。
func schemaName(n *yaml.Node) string {
	if n == nil || n.Kind == 0 {
		return ""
	}
	if ref := refOf(n); ref != "" {
		return refName(ref)
	}
	var s struct {
		Type  string    `yaml:"type"`
		Items yaml.Node `yaml:"items"`
	}
	if n.Decode(&s) != nil {
		return ""
	}
	if s.Type == "array" {
		if item := schemaName(&s.Items); item != "" {
			return item + "[]"
		}
	}
	return s.Type
}

func refOf(n *yaml.Node) string {
	var r struct {
		Ref string `yaml:"$ref"`
	}
	if n.Kind != yaml.MappingNode || n.Decode(&r) != nil {
		return ""
	}
	return r.Ref
}

// refName は $ref の名前を返す。リポジトリ内の定義（#/components/schemas/Order、#/definitions/Order）は最後の要素にし、
// 別のファイルや URL を指す参照は辿らず、文字列のまま返す。
func refName(ref string) string {
	if strings.HasPrefix(ref, "#/") {
		return ref[strings.LastIndex(ref, "/")+1:]
	}
	return ref
}
