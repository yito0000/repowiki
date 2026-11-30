package entry

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/yito0000/repowiki/internal/graph"
)

const viperPkg = "github.com/spf13/viper"

// decoders は、引数の構造体に設定を読み込む関数の名前。構造体を設定構造体の候補にする。
var decoders = []string{"Unmarshal", "UnmarshalKey", "UnmarshalExact", "Decode", "Process", "Parse", "Load"}

// configLibs は、設定を読み込むためのライブラリ。これらの関数に渡した構造体は、名前によらず設定構造体の候補にする。
var configLibs = []string{
	viperPkg,
	"github.com/kelseyhightower/envconfig",
	"github.com/sethvargo/go-envconfig",
	"github.com/ilyakaznacheev/cleanenv",
	"github.com/knadh/koanf",
	"github.com/knadh/koanf/v2",
	"github.com/caarlos0/env",
}

// configNameRe は、設定構造体らしい型の名前かパッケージの名前。
// encoding/json や yaml のような汎用の読み込み関数に渡した構造体は、この名前のものだけを設定構造体の候補にする。
// 汎用の読み込み関数は、キャッシュや出力の一覧、解析対象のファイル（マニフェストなど）を読むのにも使われるため。
var configNameRe = regexp.MustCompile(`(?i)(config|conf$|^cfg$|settings?$|options$|^opts$|^env$)`)

// isConfigLib は、関数が設定を読み込むためのライブラリのものかを返す。メジャーバージョンの接尾辞（/v11 など）は無視する。
func isConfigLib(fn *types.Func) bool {
	if fn.Pkg() == nil {
		return false
	}
	p := majorSuffix.ReplaceAllString(fn.Pkg().Path(), "")
	for _, lib := range configLibs {
		if p == lib || p == majorSuffix.ReplaceAllString(lib, "") {
			return true
		}
	}
	return false
}

var majorSuffix = regexp.MustCompile(`/v[0-9]+$`)

// isConfigStruct は、汎用の読み込み関数に渡した構造体を設定構造体とみなすかを返す。
func isConfigStruct(tn *types.TypeName) bool {
	return configNameRe.MatchString(tn.Name()) || (tn.Pkg() != nil && configNameRe.MatchString(tn.Pkg().Name()))
}

// configTags は設定のキーに使う struct タグ。前にあるものを優先する。
var configTags = []string{"yaml", "toml", "json", "env", "envconfig", "mapstructure"}

// config は環境変数と viper の設定のキーと、設定構造体の候補を検出する。
func (w *walker) config(call *ast.CallExpr, fn *types.Func) {
	switch {
	case isFunc(fn, "os", "Getenv", "LookupEnv") && len(call.Args) == 1:
		name, ok := constString(w.info, call.Args[0])
		if !ok {
			w.x.dynamic[w.p.PkgPath]++
			return
		}
		id := graph.EnvConfigID(name)
		w.x.add(graph.Node{ID: id, Kind: graph.KindConfigKey, Name: name, Location: w.x.loc(call.Pos()), Data: &graph.ConfigKeyData{Source: graph.ConfigEnv, Key: name}})
		if w.fn != "" {
			w.x.g.AddEdge(graph.Edge{From: w.fn, To: id, Kind: graph.EdgeReads})
		}
	case fn.Pkg() != nil && fn.Pkg().Path() == viperPkg && len(call.Args) >= 1 &&
		(strings.HasPrefix(fn.Name(), "Get") || fn.Name() == "IsSet" || fn.Name() == "SetDefault" || fn.Name() == "BindEnv"):
		key, ok := constString(w.info, call.Args[0])
		if !ok {
			w.x.dynamic[w.p.PkgPath]++
			return
		}
		id := graph.ViperConfigID(key)
		w.x.add(graph.Node{ID: id, Kind: graph.KindConfigKey, Name: key, Location: w.x.loc(call.Pos()), Data: &graph.ConfigKeyData{Source: graph.ConfigViper, Key: key}})
		if fn.Name() == "SetDefault" && len(call.Args) == 2 {
			if v, ok := constText(w.info, call.Args[1]); ok {
				if n, ok := w.x.g.Node(id); ok {
					if d, ok := graph.Data[*graph.ConfigKeyData](n); ok {
						d.Default = v
					}
				}
			}
		} else if w.fn != "" {
			w.x.g.AddEdge(graph.Edge{From: w.fn, To: id, Kind: graph.EdgeReads})
		}
	case contains(decoders, fn.Name()):
		for _, a := range call.Args {
			if tn := repoStruct(w.x, w.info.TypeOf(a)); tn != nil && (isConfigLib(fn) || isConfigStruct(tn)) {
				w.x.cfgStructs[tn] = true
			}
		}
	}
}

// repoStruct は、t がリポジトリの名前付きの構造体（かそのポインタ）なら、その型名を返す。
func repoStruct(x *extractor, t types.Type) *types.TypeName {
	if t == nil {
		return nil
	}
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok || named.Obj().Pkg() == nil || !x.inRepo[named.Obj().Pkg().Path()] {
		return nil
	}
	if _, ok := named.Underlying().(*types.Struct); !ok {
		return nil
	}
	return named.Origin().Obj()
}

// packageLevel はパッケージレベルの変数の宣言（var out = flag.String(...)、var rootCmd = &cobra.Command{...}）を辿る。
func (x *extractor) packageLevel(p *packages.Package) {
	for _, f := range p.Syntax {
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			w := &walker{x: x, p: p, info: p.TypesInfo, pass: 2, env: map[types.Object]prefix{}, params: map[*types.Var]bool{}}
			w.walk(gd)
		}
	}
	// 名前が Config で終わる構造体と、env のタグを持つ構造体も設定構造体の候補にする
	scope := p.Types.Scope()
	for _, name := range scope.Names() {
		tn, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || tn.IsAlias() {
			continue
		}
		st, ok := tn.Type().Underlying().(*types.Struct)
		if !ok {
			continue
		}
		if strings.HasSuffix(name, "Config") || hasTag(st, "env") || hasTag(st, "envconfig") {
			x.cfgStructs[tn] = true
		}
	}
}

func hasTag(st *types.Struct, key string) bool {
	for i := 0; i < st.NumFields(); i++ {
		if _, ok := reflect.StructTag(st.Tag(i)).Lookup(key); ok {
			return true
		}
	}
	return false
}

// configStructs は設定構造体の候補のフィールドから、struct タグの設定のキーを作る。入れ子の構造体のキーは . でつなぐ。
func (x *extractor) configStructs() {
	// ほかの候補のフィールドの型として入れ子になっている構造体は、外側の構造体のキーとして扱う
	nested := map[*types.TypeName]bool{}
	for tn := range x.cfgStructs {
		st := tn.Type().Underlying().(*types.Struct)
		for i := 0; i < st.NumFields(); i++ {
			t := st.Field(i).Type()
			if p, ok := t.(*types.Pointer); ok {
				t = p.Elem()
			}
			if named, ok := t.(*types.Named); ok && named.Origin().Obj() != tn {
				nested[named.Origin().Obj()] = true
			}
		}
	}
	var tns []*types.TypeName
	for tn := range x.cfgStructs {
		if !nested[tn] {
			tns = append(tns, tn)
		}
	}
	sort.Slice(tns, func(i, j int) bool { return objID(tns[i]) < objID(tns[j]) })
	for _, tn := range tns {
		structID := objID(tn)
		st := tn.Type().Underlying().(*types.Struct)
		qual := func(p *types.Package) string { return p.Name() }
		var walk func(st *types.Struct, prefix string, depth int)
		walk = func(st *types.Struct, prefix string, depth int) {
			if depth > 8 {
				return
			}
			for i := 0; i < st.NumFields(); i++ {
				f := st.Field(i)
				tag := reflect.StructTag(st.Tag(i))
				key, tagName := "", ""
				for _, t := range configTags {
					if v, ok := tag.Lookup(t); ok {
						key, tagName = strings.Split(v, ",")[0], t
						break
					}
				}
				if key == "-" {
					continue
				}
				nested := nestedStruct(x, f.Type())
				if tagName == "" {
					if f.Embedded() && nested != nil {
						walk(nested, prefix, depth+1)
					}
					continue
				}
				if key == "" {
					key = f.Name()
				}
				full := prefix + key
				if nested != nil {
					walk(nested, full+".", depth+1)
					continue
				}
				d := &graph.ConfigKeyData{Source: graph.ConfigStruct, Key: full, Struct: structID, Tag: tagName, Type: types.TypeString(f.Type(), qual)}
				if v, ok := tag.Lookup("default"); ok {
					d.Default = v
				} else if v, ok := tag.Lookup("envDefault"); ok {
					d.Default = v
				}
				id := graph.StructConfigID(structID, full)
				if x.add(graph.Node{ID: id, Kind: graph.KindConfigKey, Name: full, Location: x.loc(f.Pos()), Data: d}) {
					x.g.AddEdge(graph.Edge{From: structID, To: id, Kind: graph.EdgeContains})
				}
			}
		}
		walk(st, "", 0)
	}
}

// nestedStruct は、フィールドの型がリポジトリの構造体か無名の構造体なら、その構造体を返す。
func nestedStruct(x *extractor, t types.Type) *types.Struct {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	switch tt := t.(type) {
	case *types.Struct:
		return tt
	case *types.Named:
		if tt.Obj().Pkg() != nil && x.inRepo[tt.Obj().Pkg().Path()] {
			st, _ := tt.Underlying().(*types.Struct)
			return st
		}
	}
	return nil
}
