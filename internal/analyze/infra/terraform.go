package infra

import (
	"errors"
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
	ctyjson "github.com/zclconf/go-cty/cty/json"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/repofs"
)

// tfModule は一つのディレクトリ（Terraform のモジュール）から読んだもの。
type tfModule struct {
	dir       string
	resources []*tfResource
	calls     []graph.Node
	// vars は variable の既定値。
	vars map[string]cty.Value
	// envs は環境の名前ごとの tfvars の値。base は terraform.tfvars と *.auto.tfvars の値で、どの環境にも効く。
	envs map[string]map[string]cty.Value
	base map[string]cty.Value
}

type tfResource struct {
	node  graph.Node
	data  *graph.InfraResourceData
	body  *hclsyntax.Body
	attrs hclsyntax.Attributes
	refs  []string // 参照するアドレス
}

// skipTerraformAttrs は、定数でも属性の一覧に載せないメタ引数。
var skipTerraformAttrs = map[string]bool{"count": true, "for_each": true, "depends_on": true, "provider": true, "lifecycle": true}

// readTerraform は一つのモジュールのディレクトリの .tf と .tfvars を読む。
// tfvarsDirs はモジュールの下の、.tf を持たないディレクトリ（envs/ など）で、その中の .tfvars も環境として読む。
func readTerraform(repoRoot, dir string, tfFiles, tfvarsFiles []string, warn func(string)) (*tfModule, error) {
	m := &tfModule{dir: dir, vars: map[string]cty.Value{}, envs: map[string]map[string]cty.Value{}, base: map[string]cty.Value{}}
	p := hclparse.NewParser()
	for _, rel := range tfFiles {
		src, err := repofs.ReadFile(repoRoot, rel)
		if errors.Is(err, repofs.ErrOutside) {
			continue // 外を指すリンクは読まない。警告は cmd/repowiki がまとめて出す
		}
		if err != nil {
			return nil, err
		}
		f, diags := p.ParseHCL(src, rel)
		if diags.HasErrors() {
			warn(fmt.Sprintf("%s: %s; the file is skipped", rel, diags.Error()))
			continue
		}
		body, ok := f.Body.(*hclsyntax.Body)
		if !ok {
			continue
		}
		for _, b := range body.Blocks {
			switch {
			case (b.Type == "resource" || b.Type == "data") && len(b.Labels) == 2:
				addr := b.Labels[0] + "." + b.Labels[1]
				if b.Type == "data" {
					addr = "data." + addr
				}
				d := &graph.InfraResourceData{System: graph.InfraTerraform, Kind: b.Labels[0], Name: b.Labels[1], Module: dir, Data: b.Type == "data"}
				for name, a := range b.Body.Attributes {
					if skipTerraformAttrs[name] {
						continue
					}
					if v, diags := a.Expr.Value(nil); !diags.HasErrors() {
						if s, ok := scalarString(v); ok {
							if d.Attributes == nil {
								d.Attributes = map[string]string{}
							}
							d.Attributes[name] = s
						}
					}
				}
				r := &tfResource{
					node:  graph.Node{ID: graph.TerraformID(dir, addr), Kind: graph.KindInfraResource, Name: addr, Location: graph.Location{File: rel, StartLine: b.TypeRange.Start.Line, EndLine: b.Body.SrcRange.End.Line}, Data: d},
					data:  d,
					body:  b.Body,
					attrs: b.Body.Attributes,
					refs:  references(b.Body),
				}
				m.resources = append(m.resources, r)
			case b.Type == "module" && len(b.Labels) == 1:
				src := ""
				if a, ok := b.Body.Attributes["source"]; ok {
					if v, diags := a.Expr.Value(nil); !diags.HasErrors() && v.Type() == cty.String {
						src = v.AsString()
					}
				}
				if isLocalSource(src) {
					continue // ローカルのモジュールは、そのディレクトリを別のモジュールとして読んで展開する
				}
				d := &graph.InfraModuleCallData{Module: dir, Name: b.Labels[0], Source: src}
				if a, ok := b.Body.Attributes["version"]; ok {
					if v, diags := a.Expr.Value(nil); !diags.HasErrors() && v.Type() == cty.String {
						d.Version = v.AsString()
					}
				}
				m.calls = append(m.calls, graph.Node{ID: graph.TerraformID(dir, "module."+b.Labels[0]), Kind: graph.KindInfraModuleCall, Name: "module." + b.Labels[0],
					Location: graph.Location{File: rel, StartLine: b.TypeRange.Start.Line, EndLine: b.Body.SrcRange.End.Line}, Data: d})
			case b.Type == "variable" && len(b.Labels) == 1:
				if a, ok := b.Body.Attributes["default"]; ok {
					if v, diags := a.Expr.Value(nil); !diags.HasErrors() {
						m.vars[b.Labels[0]] = v
					}
				}
			}
		}
	}
	for _, rel := range tfvarsFiles {
		src, err := repofs.ReadFile(repoRoot, rel)
		if errors.Is(err, repofs.ErrOutside) {
			continue
		}
		if err != nil {
			return nil, err
		}
		f, diags := p.ParseHCL(src, rel)
		if diags.HasErrors() {
			warn(fmt.Sprintf("%s: %s; the file is skipped", rel, diags.Error()))
			continue
		}
		attrs, _ := f.Body.JustAttributes()
		vals := map[string]cty.Value{}
		for name, a := range attrs {
			if v, diags := a.Expr.Value(nil); !diags.HasErrors() {
				vals[name] = v
			}
		}
		base := path.Base(rel)
		switch {
		case path.Dir(rel) == dir && (base == "terraform.tfvars" || strings.HasSuffix(base, ".auto.tfvars")):
			for k, v := range vals {
				m.base[k] = v
			}
		default:
			env := strings.TrimSuffix(base, ".tfvars")
			if env == "terraform" {
				env = path.Base(path.Dir(rel))
			}
			m.envs[env] = vals
		}
	}
	m.evaluate()
	return m, nil
}

func isLocalSource(src string) bool {
	return strings.HasPrefix(src, "./") || strings.HasPrefix(src, "../")
}

// references は本体の式（入れ子のブロックを含む）が参照するリソース、データソース、モジュールのアドレスを返す。
func references(body *hclsyntax.Body) []string {
	seen := map[string]bool{}
	var out []string
	var walk func(b *hclsyntax.Body)
	walk = func(b *hclsyntax.Body) {
		names := make([]string, 0, len(b.Attributes))
		for name := range b.Attributes {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			for _, tr := range b.Attributes[name].Expr.Variables() {
				if a := traversalAddress(tr); a != "" && !seen[a] {
					seen[a] = true
					out = append(out, a)
				}
			}
		}
		for _, nb := range b.Blocks {
			walk(nb.Body)
		}
	}
	walk(body)
	return out
}

// traversalAddress は参照の式をアドレス（aws_vpc.main、data.aws_ami.ubuntu、module.vpc）にする。変数などは空を返す。
func traversalAddress(tr hcl.Traversal) string {
	root := tr.RootName()
	attr := func(i int) string {
		if i < len(tr) {
			if a, ok := tr[i].(hcl.TraverseAttr); ok {
				return a.Name
			}
		}
		return ""
	}
	switch root {
	case "var", "local", "each", "count", "path", "terraform", "self":
		return ""
	case "data":
		if t, n := attr(1), attr(2); t != "" && n != "" {
			return "data." + t + "." + n
		}
		return ""
	case "module":
		if n := attr(1); n != "" {
			return "module." + n
		}
		return ""
	}
	if n := attr(1); n != "" {
		return root + "." + n
	}
	return ""
}

// envNames は環境の名前を順に返す。
func (m *tfModule) envNames() []string {
	var out []string
	for e := range m.envs {
		out = append(out, e)
	}
	sort.Strings(out)
	return out
}

// varsFor は環境の変数の値（既定値、base、環境の順に上書き）を返す。env が空なら既定値と base だけ。
func (m *tfModule) varsFor(env string) map[string]cty.Value {
	out := map[string]cty.Value{}
	for k, v := range m.vars {
		out[k] = v
	}
	for k, v := range m.base {
		out[k] = v
	}
	for k, v := range m.envs[env] {
		out[k] = v
	}
	return out
}

func usesVar(e hcl.Expression) bool {
	for _, tr := range e.Variables() {
		if tr.RootName() == "var" {
			return true
		}
	}
	return false
}

// evaluate は、変数を使う属性の環境ごとの値と、count や for_each による環境ごとの有無を決める。
func (m *tfModule) evaluate() {
	envs := m.envNames()
	for _, r := range m.resources {
		attrNames := make([]string, 0, len(r.attrs))
		for name := range r.attrs {
			attrNames = append(attrNames, name)
		}
		sort.Strings(attrNames)
		for _, name := range attrNames {
			a := r.attrs[name]
			if name == "for_each" || name == "depends_on" || name == "lifecycle" || !usesVar(a.Expr) {
				continue
			}
			for _, env := range envs {
				if v, ok := evalWith(a.Expr, m.varsFor(env)); ok {
					if s, ok := scalarString(v); ok {
						r.data.EnvValues = append(r.data.EnvValues, graph.EnvValue{Env: env, Attr: name, Value: s})
					}
				}
			}
		}
		meta, isCount := r.attrs["count"]
		if !isCount {
			meta = r.attrs["for_each"]
		}
		if meta == nil {
			continue
		}
		r.data.Multiple = !isCount
		targets := envs
		if len(targets) == 0 {
			targets = []string{""}
		}
		for _, env := range targets {
			v, ok := evalWith(meta.Expr, m.varsFor(env))
			present, multi, known := countOf(v, ok, isCount)
			if !known {
				r.data.Undetermined = true
				continue
			}
			if multi {
				r.data.Multiple = true
			}
			if env != "" && usesVar(meta.Expr) {
				r.data.Presence = append(r.data.Presence, graph.EnvPresence{Env: env, Present: present})
			}
		}
	}
}

// countOf は count か for_each の値から、有無と、複数になりうるかを返す。
func countOf(v cty.Value, ok, isCount bool) (present, multi, known bool) {
	if !ok || !v.IsWhollyKnown() || v.IsNull() {
		return false, false, false
	}
	if isCount {
		if v.Type() != cty.Number {
			return false, false, false
		}
		n, _ := v.AsBigFloat().Int64()
		return n > 0, n > 1, true
	}
	if !v.CanIterateElements() {
		return false, false, false
	}
	n := v.LengthInt()
	return n > 0, true, true
}

func evalWith(e hcl.Expression, vars map[string]cty.Value) (cty.Value, bool) {
	obj := map[string]cty.Value{}
	for k, v := range vars {
		obj[k] = v
	}
	ctx := &hcl.EvalContext{Variables: map[string]cty.Value{"var": cty.ObjectVal(obj)}}
	v, diags := e.Value(ctx)
	if diags.HasErrors() || !v.IsWhollyKnown() {
		return cty.NilVal, false
	}
	return v, true
}

// scalarString は文字列、数、真偽値を文字列にする。リストやマップは JSON にする。
func scalarString(v cty.Value) (string, bool) {
	if v.IsNull() || !v.IsWhollyKnown() {
		return "", false
	}
	switch v.Type() {
	case cty.String:
		return v.AsString(), true
	case cty.Number:
		return v.AsBigFloat().Text('f', -1), true
	case cty.Bool:
		return strconv.FormatBool(v.True()), true
	}
	if v.Type().IsListType() || v.Type().IsTupleType() || v.Type().IsSetType() {
		b, err := ctyjson.Marshal(v, v.Type())
		if err == nil && len(b) <= 200 {
			return string(b), true
		}
	}
	return "", false
}
