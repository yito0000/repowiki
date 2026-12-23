package golang

import (
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/graph"
)

func outgoing(g *graph.Graph, id string, kind graph.EdgeKind) []string {
	var out []string
	for _, e := range g.Outgoing(id, kind) {
		out = append(out, e.To)
	}
	return out
}

func endpoint(t *testing.T, g *graph.Graph, id string) *graph.EndpointData {
	t.Helper()
	n, ok := g.Node(id)
	if !ok {
		var ids []string
		for _, n := range g.NodesOfKind(graph.KindEndpoint) {
			ids = append(ids, n.ID)
		}
		t.Fatalf("no endpoint %s; have:\n%s", id, strings.Join(ids, "\n"))
	}
	d, _ := graph.Data[*graph.EndpointData](n)
	return d
}

func TestEntry_HTTP(t *testing.T) {
	var warns []string
	res := analyzeFixture(t, "entry", Options{Warn: func(s string) { warns = append(warns, s) }})
	g := res.Graph
	const api = "example.com/entry/api"

	// Go 1.22 のパターン
	id := "http:" + api + "#NewRouter GET /orders/{id}"
	if d := endpoint(t, g, id); d.Method != "GET" || d.Path != "/orders/{id}" || !slices.Equal(outgoing(g, id, graph.EdgeHandles), []string{api + "#getOrder"}) {
		t.Errorf("pattern endpoint = %+v", d)
	}
	// switch と if の分岐をメソッドごとに分ける
	for _, c := range []struct{ method, path, handler string }{
		{"GET", "/orders", "listOrders"}, {"POST", "/orders", "createOrder"},
		{"PUT", "/items", "putItem"}, {"DELETE", "/items", "deleteItem"},
	} {
		id := "http:" + api + "#NewRouter " + c.method + " " + c.path
		if d := endpoint(t, g, id); d.FallbackStatus != 405 || !slices.Equal(outgoing(g, id, graph.EdgeHandles), []string{api + "#" + c.handler}) {
			t.Errorf("%s = %+v %v", id, d, outgoing(g, id, graph.EdgeHandles))
		}
	}
	// chi：Get、Route、Mount（一段と二段）
	endpoint(t, g, "http:"+api+"#ChiRouter GET /health")
	endpoint(t, g, "http:"+api+"#ChiRouter GET /orders/{id}")
	if d := endpoint(t, g, "http:"+api+"#adminRouter GET /admin/stats"); d.PrefixUnknown {
		t.Error("one-level Mount must resolve the prefix")
	}
	if d := endpoint(t, g, "http:"+api+"#legacyRouter GET /legacy/old"); !d.PrefixUnknown {
		t.Error("two-level Mount must be marked as an unknown prefix")
	}
	// Mount した関数の中でさらに Mount する：一段めは決まり、二段めは前置きをつないで特定できないものとする
	if d := endpoint(t, g, "http:"+api+"#v2Router GET /v2/ping"); d.PrefixUnknown {
		t.Error("the router mounted once must resolve the prefix")
	}
	if d := endpoint(t, g, "http:"+api+"#usersRouter GET /v2/users/list"); !d.PrefixUnknown {
		t.Error("a Mount inside a mounted router must join the prefixes and be marked as unknown")
	}
	// gorilla/mux：Methods と PathPrefix
	endpoint(t, g, "http:"+api+"#Gorilla GET /users")
	endpoint(t, g, "http:"+api+"#Gorilla POST /users")
	endpoint(t, g, "http:"+api+"#Gorilla ANY /api/v1")
	// 別々の関数の healthz は別々のノード、同じ関数の二つの ServeMux は一つにまとめて警告する
	endpoint(t, g, "http:"+api+"#NewRouter ANY /healthz")
	endpoint(t, g, "http:example.com/entry/cmd/admin#main GET /healthz")
	if !slices.ContainsFunc(warns, func(s string) bool { return strings.Contains(s, "ANY /healthz more than once") }) {
		t.Errorf("warnings = %v", warns)
	}
	// import による登録
	if d := endpoint(t, g, "http:net/http/pprof#init ANY /debug/pprof/"); !d.ViaImport || d.Source != "net/http/pprof" || d.Exposure != graph.NotExposed {
		t.Errorf("pprof = %+v", d)
	}
	if d := endpoint(t, g, "http:github.com/example/lib#init ANY /lib/status"); !d.ViaImport || !slices.Equal(d.ImportChain, []string{"example.com/entry/cmd/admin", "github.com/example/lib"}) {
		t.Errorf("lib = %+v", d)
	}
}

func TestEntry_UnlistedRouter(t *testing.T) {
	g := analyzeFixture(t, "entry", Options{}).Graph
	const api = "example.com/entry/api"
	for _, n := range g.NodesOfKind(graph.KindEndpoint) {
		if strings.Contains(n.ID, "ServeHTTP") {
			t.Errorf("a call of a mock must not be a registration: %s", n.ID)
		}
	}
	endpoint(t, g, "http:"+api+"#Unlisted GET /reports")
	endpoint(t, g, "http:"+api+"#Unlisted ANY /plain")
}

func TestEntry_GorillaRoutes(t *testing.T) {
	var warns []string
	g := analyzeFixture(t, "entry", Options{Warn: func(s string) { warns = append(warns, s) }}).Graph
	const api = "example.com/entry/api"
	want := map[string]string{
		"ANY /static/*":   "#fileHandler",
		"ANY /assets*":    "#fileHandler",
		"POST /orders":    "#health",
		"GET /ping":       "#health",
		"GET /files/*":    "#fileHandler",
		"GET /files/list": "#health",
		"HEAD /docs/*":    "#fileHandler",
		"ANY /hosted":     "#fileHandler",
		"ANY /inline/x":   "#health",
		"PUT /*":          "#fileHandler",
		"ANY /*":          "#fileHandler",
	}
	prefix := "http:" + api + "#GorillaRoutes "
	for ep, h := range want {
		d := endpoint(t, g, prefix+ep)
		if got := outgoing(g, prefix+ep, graph.EdgeHandles); !slices.Equal(got, []string{api + h}) {
			t.Errorf("%s handles %v", ep, got)
		}
		if d.PrefixUnknown != (ep == "ANY /*") {
			t.Errorf("%s: PrefixUnknown = %v", ep, d.PrefixUnknown)
		}
	}
	for _, n := range g.NodesOfKind(graph.KindEndpoint) {
		if ep, ok := strings.CutPrefix(n.ID, prefix); ok && want[ep] == "" {
			t.Errorf("unexpected endpoint %s", n.ID)
		}
	}
	if !slices.ContainsFunc(warns, func(s string) bool { return strings.Contains(s, "/files/conflict") }) {
		t.Errorf("conflicting methods must be warned: %v", warns)
	}
}

// checkRoutes は、関数 fn が登録したエンドポイントが want とちょうど一致し、それぞれが want の処理本体への辺だけを持つことを確かめる。
// 処理本体が空なら辺を持たない。unknown に入れたものだけが、前置きを特定できない属性を持つ。
func checkRoutes(t *testing.T, g *graph.Graph, fn string, want map[string]string, unknown ...string) {
	t.Helper()
	prefix := "http:" + fn + " "
	for ep, h := range want {
		d := endpoint(t, g, prefix+ep)
		got := outgoing(g, prefix+ep, graph.EdgeHandles)
		if (h == "" && len(got) != 0) || (h != "" && !slices.Equal(got, []string{h})) {
			t.Errorf("%s handles %v, want %q", ep, got, h)
		}
		if d.PrefixUnknown != slices.Contains(unknown, ep) {
			t.Errorf("%s: PrefixUnknown = %v", ep, d.PrefixUnknown)
		}
	}
	for _, n := range g.NodesOfKind(graph.KindEndpoint) {
		if ep, ok := strings.CutPrefix(n.ID, prefix); ok {
			if _, listed := want[ep]; !listed {
				t.Errorf("unexpected endpoint %s", n.ID)
			}
		}
	}
}

func TestEntry_GinRoutes(t *testing.T) {
	g := analyzeFixture(t, "entry", Options{}).Graph
	const api = "example.com/entry/api"
	checkRoutes(t, g, api+"#GinRouter", map[string]string{
		"GET /users/:id":        api + "#ginGetUser",
		"GET /me":               api + "#ginGetMe", // ミドルウェアの ginRequireLogin には辺を張らない
		"PUT /items/:id":        api + "#ginPutItem",
		"GET /search":           api + "#ginSearch",
		"POST /search":          api + "#ginSearch",
		"ANY /proxy/*path":      api + "#ginProxy",
		"GET /api/v1/users":     api + "#ginListUsers",
		"GET /api/v1":           api + "#ginListUsers", // 空のパスは前置きそのもの
		"GET /version":          api + "#ginGetMe",     // / で始まらないパス
		"GET /api/current/user": api + "#ginGetMe",     // ハンドラのない r.OPTIONS("/*any") は登録にならない
		"GET /x":                api + "#ginGetMe",
		"GET /admin/lists":      api + "#ginSearch", // path.Join(uriAdmin, "/lists")。定数でない引数を含む path.Join は登録にならない
		"GET /assets/*":         "",
		"GET /favicon.ico":      "",
	}, "GET /x")
}

func TestEntry_EchoRoutes(t *testing.T) {
	g := analyzeFixture(t, "entry", Options{}).Graph
	const api = "example.com/entry/api"
	checkRoutes(t, g, api+"#EchoRouter", map[string]string{
		"POST /users":             api + "#echoUsers.CreateUser",
		"GET /me":                 api + "#echoGetMe", // echoRequireLogin は MiddlewareFunc
		"PATCH /users/:id":        api + "#echoPatch",
		"DELETE /admin/users/:id": api + "#echoDelete",
		"ANY /proxy/*":            api + "#echoProxy",
		"GET /favicon.ico":        "",
		"GET /static/*":           "",
	})
	checkRoutes(t, g, api+"#Echo5Router", map[string]string{
		"GET /health":    api + "#echo5Health",
		"GET /api/lists": api + "#echo5Lists",
	})
}

func TestEntry_RouterArgsAndWrappers(t *testing.T) {
	g := analyzeFixture(t, "entry", Options{}).Graph
	const api = "example.com/entry/api"
	// 引数で渡したルータの前置き：一段めは決まり、呼び出し元ごとに違えば付けず、二段めは特定できない
	checkRoutes(t, g, api+"#registerUsers", map[string]string{"GET /users/:id": api + "#ginGetUser"})
	checkRoutes(t, g, api+"#registerCRUD", map[string]string{"GET /": api + "#ginSearch"}, "GET /")
	checkRoutes(t, g, api+"#registerNested", map[string]string{"GET /api/nested": api + "#ginGetMe"})
	checkRoutes(t, g, api+"#registerDeep", map[string]string{"GET /v2/deep": api + "#ginGetMe"}, "GET /v2/deep")
	checkRoutes(t, g, api+"#registerChi", map[string]string{"GET /api/ping": api + "#health"})
	checkRoutes(t, g, api+"#plug.RegisterWebhook", map[string]string{"GET /echo": api + "#ginGetMe"}, "GET /echo") // 呼び出し元が見つからない
	// ハンドラを包む関数：一つだけ受け取るものは内側へ辿り、ハンドラを作る関数と二つ受け取る関数はその関数にする
	checkRoutes(t, g, api+"#GinRegistry", map[string]string{
		"GET /api/lists/:id": api + "#ginListUsers",
		"GET /login":         api + "#loginHandler",
		"GET /either":        api + "#pick",
	})
	checkRoutes(t, g, api+"#NetWrapped", map[string]string{"ANY /wrapped": api + "#health"})
}

func TestEntry_InterfaceHandler(t *testing.T) {
	const mod = "example.com/ifacehandler"
	const api = mod + "/api"
	for _, mode := range []CallGraphMode{CallGraphVTA, CallGraphCHA} {
		t.Run(string(mode), func(t *testing.T) {
			g := analyzeFixture(t, "ifacehandler", Options{CallGraph: mode}).Graph
			edge := func(reg, ep string) graph.Edge {
				t.Helper()
				id := "http:" + mod + "#" + reg + " " + ep
				endpoint(t, g, id)
				es := g.Outgoing(id, graph.EdgeHandles)
				if len(es) != 1 {
					t.Fatalf("%s handles %v", id, es)
				}
				return es[0]
			}
			// 生成コードのモックと testing.TB を持つ偽物も渡されているが、実装は一つに決まる
			e := edge("setupOne", "POST /one")
			if _, ok := graph.EdgeAttr[graph.HandlesData](e); ok || e.To != api+"#one.Post" {
				t.Errorf("one = %+v", e)
			}
			// 実装の中の r.Method の分岐
			for _, m := range []string{"GET", "POST"} {
				if e := edge("setupOne", m+" /items"); e.To != api+"#list" {
					t.Errorf("items = %+v", e)
				}
			}
			unresolved := func(reg, ep, to, iface string, cands ...string) {
				t.Helper()
				e := edge(reg, ep)
				d, ok := graph.EdgeAttr[graph.HandlesData](e)
				if !ok || e.To != to || d.Interface != iface || !slices.Equal(d.Candidates, cands) {
					t.Errorf("%s: edge = %+v", ep, e)
				}
			}
			e = edge("setupExternal", "ANY /external")
			if _, ok := graph.EdgeAttr[graph.HandlesData](e); ok || e.To != "net/http#Handler.ServeHTTP" {
				t.Errorf("external = %+v", e)
			}
			if mode == CallGraphCHA {
				return // CHA は、シグネチャの同じ Post を持つ型をすべて候補にする
			}
			unresolved("setupTwo", "POST /two", api+"#Two.Post", api+"#Two", api+"#TwoA.Post", api+"#TwoB.Post")
			unresolved("setupMocked", "POST /mocked", api+"#Mocked.Post", api+"#Mocked")
			unresolved("setupUncalled", "POST /uncalled", api+"#Uncalled.Post", api+"#Uncalled")
		})
	}
}

// TestEntry_InterfaceValueHandler は、ServeHTTP を持つインターフェース型の値を Handle に渡す登録を、
// メソッド値（h.ServeHTTP）を HandleFunc に渡す登録と同じに扱うことを確かめる。
func TestEntry_InterfaceValueHandler(t *testing.T) {
	const mod = "example.com/handlervalue"
	const api = mod + "/api"
	for _, mode := range []CallGraphMode{CallGraphVTA, CallGraphCHA} {
		t.Run(string(mode), func(t *testing.T) {
			g := analyzeFixture(t, "handlervalue", Options{CallGraph: mode}).Graph
			edge := func(reg, ep string) graph.Edge {
				t.Helper()
				id := "http:" + mod + "#" + reg + " " + ep
				endpoint(t, g, id)
				es := g.Outgoing(id, graph.EdgeHandles)
				if len(es) != 1 {
					t.Fatalf("%s handles %v", id, es)
				}
				return es[0]
			}
			// 外部のインターフェースの値は、外部のハンドラのまま
			if e := edge("setupExternal", "GET /external"); e.Data != nil || e.To != "net/http#Handler" {
				t.Errorf("external = %+v", e)
			}
			// 候補を求めるために足した呼び出しは、calls の辺にしない
			for _, reg := range []string{"setupTwo", "setupSame", "setupEmbedded"} {
				for _, e := range g.Outgoing(mod+"#"+reg, graph.EdgeCalls) {
					if strings.HasSuffix(e.To, ".ServeHTTP") {
						t.Errorf("%s calls %s", reg, e.To)
					}
				}
			}
			if mode == CallGraphCHA {
				// CHA は、メソッドの集合が合う型をすべて候補にする
				d, _ := graph.EdgeAttr[graph.HandlesData](edge("setupTwo", "GET /two"))
				if want := []string{api + "#TwoA.ServeHTTP", api + "#TwoB.ServeHTTP", api + "#TwoUnused.ServeHTTP"}; !slices.Equal(d.Candidates, want) {
					t.Errorf("two = %v", d.Candidates)
				}
				return
			}
			// 実装が一つに決まれば、その ServeHTTP の r.Method の分岐まで読む
			for _, m := range []string{"GET", "POST"} {
				if e := edge("setupOne", m+" /one"); e.Data != nil || e.To != api+"#list" {
					t.Errorf("one = %+v", e)
				}
			}
			for _, c := range []struct {
				reg, ep, iface string
				cands          []string
			}{
				{"setupTwo", "GET /two", "Two", []string{"TwoA", "TwoB"}},
				{"setupWrapped", "GET /wrapped", "Two", []string{"TwoA", "TwoB"}},
				{"server.routes", "GET /field", "Two", []string{"TwoA", "TwoB"}},
				{"setupSame", "GET /same", "Same", []string{"SameA", "SameB"}},
				{"setupEmbedded", "GET /embedded", "Embedded", []string{"EmbeddedA", "EmbeddedB"}},
				// 最後の呼び出しが値を返す関数でも、VTA は止まらない
				{"newHandler", "GET /returned", "Two", []string{"TwoA", "TwoB"}},
				{"setupConverted", "GET /converted", "Converted", []string{"SameA", "SameB"}},
				{"generic.routes", "GET /generic", "Generic", []string{"SameA", "SameB"}},
				{"setupAlias", "GET /alias", "Aliased", []string{"SameA", "SameB"}},
				{"setupMocked", "GET /mocked", "Mocked", nil},
				{"setupUncalled", "GET /uncalled", "Uncalled", nil},
			} {
				var want []string
				for _, s := range c.cands {
					want = append(want, api+"#"+s+".ServeHTTP")
				}
				e := edge(c.reg, c.ep)
				d, ok := graph.EdgeAttr[graph.HandlesData](e)
				if !ok || e.To != api+"#"+c.iface+".ServeHTTP" || d.Interface != api+"#"+c.iface || !slices.Equal(d.Candidates, want) {
					t.Errorf("%s: edge = %+v", c.ep, e)
				}
			}
			// リポジトリの別のモジュールにあるインターフェース
			e := edge("setupShared", "GET /shared")
			if d, _ := graph.EdgeAttr[graph.HandlesData](e); d.Interface != "example.com/handlerlib#Shared" || !slices.Equal(d.Candidates, []string{api + "#SameA.ServeHTTP", api + "#SameB.ServeHTTP"}) {
				t.Errorf("shared = %+v", e)
			}
		})
	}
}

func TestEntry_TransitivePprof(t *testing.T) {
	g := analyzeFixture(t, "transitive", Options{}).Graph
	d := endpoint(t, g, "http:net/http/pprof#init ANY /debug/pprof/")
	if !slices.Equal(d.ImportChain, []string{"example.com/transitive", "github.com/example/lib", "net/http/pprof"}) || d.Exposure != graph.ExposureUnknown {
		t.Errorf("pprof = %+v", d)
	}
}

func TestEntry_Exposure(t *testing.T) {
	for fixture, want := range map[string]string{"expose_nil": graph.Exposed, "expose_custom": graph.NotExposed, "expose_param": graph.ExposureUnknown} {
		t.Run(fixture, func(t *testing.T) {
			g := analyzeFixture(t, fixture, Options{}).Graph
			if d := endpoint(t, g, "http:net/http/pprof#init ANY /debug/pprof/"); d.Exposure != want {
				t.Errorf("exposure = %s, want %s", d.Exposure, want)
			}
		})
	}
}

func TestEntry_CLIAndGRPC(t *testing.T) {
	g := analyzeFixture(t, "entry", Options{}).Graph
	flag := func(id string) *graph.FlagData {
		n, ok := g.Node(id)
		if !ok {
			t.Fatalf("no flag %s", id)
		}
		d, _ := graph.Data[*graph.FlagData](n)
		return d
	}
	if d := flag("cli:app --addr"); d.Type != "string" || d.Default != ":8080" || d.Usage != "listen address" {
		t.Errorf("addr = %+v", d)
	}
	if d := flag("cli:app serve --timeout"); d.Type != "duration" || d.Default != "5s" {
		t.Errorf("timeout = %+v", d)
	}
	// cobra のサブコマンド
	if !slices.Contains(outgoing(g, "cli:tool", graph.EdgeContains), "cli:tool generate") {
		t.Error("cli:tool must contain the generate subcommand")
	}
	if d := flag("cli:tool generate --out"); d.Type != "string" || d.Default != "wiki" {
		t.Errorf("out = %+v", d)
	}
	flag("cli:tool --verbose")
	// gRPC
	if got := outgoing(g, "grpc:example.com/entry/pb#OrderService", graph.EdgeServes); !slices.Equal(got, []string{"example.com/entry/cmd/app#orderServer"}) {
		t.Errorf("serves = %v", got)
	}
	// grpc-gateway の Register<サービス名>HandlerServer はサービス名から Handler を外し、第 3 引数を実装に読む
	if got := outgoing(g, "grpc:example.com/entry/pb#InvoiceService", graph.EdgeServes); !slices.Equal(got, []string{"example.com/entry/cmd/app#invoiceServer"}) {
		t.Errorf("gateway serves = %v", got)
	}
	if _, ok := g.Node("grpc:example.com/entry/pb#InvoiceServiceHandler"); ok {
		t.Error("a gateway registration must not keep the Handler suffix in the service name")
	}
}

// TestEntry_FlagSetWithoutFlags は、フラグを一つも定義しない flag.FlagSet のサブコマンドも、
// フラグを持つサブコマンドと同じく入口になることを確かめる。
// ユースケースの図はコマンドの位置を含む関数から始まるので、位置がサブコマンドの関数の中にあることも見る。
func TestEntry_FlagSetWithoutFlags(t *testing.T) {
	g := analyzeFixture(t, "subcommands", Options{}).Graph
	funcs := map[string]string{"cli:todo add": "runAdd", "cli:todo done": "runDone", "cli:todo init": "runInit", "cli:todo list": "runList"}
	got := []string{}
	for _, n := range g.NodesOfKind(graph.KindCommand) {
		if n.ID == "cli:todo" {
			continue
		}
		got = append(got, n.ID)
		fn, ok := g.Node("example.com/todo#" + funcs[n.ID])
		if !ok {
			continue
		}
		if n.Location.File != fn.Location.File || n.Location.StartLine < fn.Location.StartLine || n.Location.StartLine > fn.Location.EndLine {
			t.Errorf("%s is at %+v, want inside %s", n.ID, n.Location, funcs[n.ID])
		}
	}
	slices.Sort(got)
	if want := []string{"cli:todo add", "cli:todo done", "cli:todo init", "cli:todo list"}; !slices.Equal(got, want) {
		t.Errorf("subcommands = %q, want %q", got, want)
	}
	children := outgoing(g, "cli:todo", graph.EdgeContains)
	for id := range funcs {
		if !slices.Contains(children, id) {
			t.Errorf("cli:todo must contain %s; have %q", id, children)
		}
	}
}

func TestEntry_Config(t *testing.T) {
	g := analyzeFixture(t, "entry", Options{}).Graph
	n, ok := g.Node("config:example.com/entry/config#Config server.port")
	if d, _ := graph.Data[*graph.ConfigKeyData](n); !ok || d.Type != "int" || d.Default != "8080" {
		t.Errorf("server.port = %+v", n)
	}
	if _, ok := g.Node("config:example.com/entry/config#ServerConfig port"); ok {
		t.Error("a nested struct must not have keys of its own")
	}
	if _, ok := g.Node("config:example.com/entry/config#Config Secret"); ok {
		t.Error("a field tagged with - must be skipped")
	}
	// 汎用の読み込み関数（encoding/json）に渡した構造体は、名前が設定らしいものだけを設定構造体にする
	if _, ok := g.Node("config:example.com/entry/store#Entry blocks"); ok {
		t.Error("a cache entry decoded with encoding/json is not configuration")
	}
	if _, ok := g.Node("config:example.com/entry/store#AppSettings theme"); !ok {
		t.Error("a struct named like settings decoded with encoding/json is configuration")
	}
	var readers []string
	for _, e := range g.Incoming("config:env:PORT", graph.EdgeReads) {
		readers = append(readers, e.From)
	}
	if !slices.Equal(readers, []string{"example.com/entry/cmd/admin#main", "example.com/entry/cmd/app#main"}) {
		t.Errorf("PORT readers = %v", readers)
	}
	n, _ = g.Node("config:viper:server.port")
	if d, _ := graph.Data[*graph.ConfigKeyData](n); d == nil || d.Default != "8080" {
		t.Errorf("viper key = %+v", n)
	}
	n, _ = g.Node("example.com/entry/config")
	if pd, _ := graph.Data[*graph.PackageData](n); pd.DynamicConfigKeys != 2 {
		t.Errorf("dynamic keys = %d", pd.DynamicConfigKeys)
	}
}

func TestEntry_External(t *testing.T) {
	res := analyzeFixture(t, "entry", Options{})
	g := res.Graph
	fs, ok := g.Node("net/http#FileServer")
	xd, _ := graph.Data[*graph.ExternalData](fs)
	if !ok || fs.Kind != graph.KindExternal || !strings.Contains(xd.Doc, "/index.html") || xd.Version != res.GoVersion || !xd.Standard {
		t.Fatalf("FileServer = %+v", xd)
	}
	if _, ok := g.Node("net/http#NotFound"); ok {
		t.Error("unreferenced external declarations must not be nodes")
	}
	n, _ := g.Node("github.com/go-chi/chi/v5#NewRouter")
	cd, _ := graph.Data[*graph.ExternalData](n)
	if cd == nil || cd.Version != "v5.0.0" || cd.PkgGoDevURL() != "https://pkg.go.dev/github.com/go-chi/chi/v5#NewRouter" {
		t.Fatalf("chi = %+v", cd)
	}
	// 版が変われば内容ハッシュが変わる。doc コメントはハッシュに入らない
	before := graph.ContentHash(n)
	cd.Version = "v5.1.0"
	if graph.ContentHash(n) == before {
		t.Error("version must change the hash")
	}
	h := graph.ContentHash(fs)
	xd.Doc = "changed"
	if graph.ContentHash(fs) != h {
		t.Error("the doc comment must not change the hash")
	}
}

func TestEntry_Self(t *testing.T) {
	res, err := Analyze(t.Context(), Options{RepoRoot: "../../.."})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"cli:repowiki generate --out", "cli:repowiki generate --no-llm", "cli:repowiki generate --frozen", "cli:repowiki check --out", "cli:repowiki check --format"} {
		if _, ok := res.Graph.Node(id); !ok {
			t.Errorf("missing %s", id)
		}
	}
}

// TestEntry_StripPrefixMount は、http.StripPrefix で前置きを外して渡した別の ServeMux の登録が、
// 外した前置きを付けたパスで載ることを確かめる（#35）。登録した関数の ID には依らず、メソッドとパスで探す。
func TestEntry_StripPrefixMount(t *testing.T) {
	g := analyzeFixture(t, "entry", Options{}).Graph
	const api = "example.com/entry/api"
	want := map[string]string{
		"ANY /legacy/orders":     api + "#legacyOrders", // gorilla/mux の PathPrefix(...).Handler
		"GET /legacy/items/{id}": api + "#legacyItem",   // メソッド付きのパターン
		"ANY /v1/users":          api + "#v1Users",      // net/http の Handle
	}
	handlers := map[string]bool{}
	for _, h := range want {
		handlers[h] = true
	}
	found := map[string]bool{}
	for _, n := range g.NodesOfKind(graph.KindEndpoint) {
		d, _ := graph.Data[*graph.EndpointData](n)
		ep := d.Method + " " + d.Path
		got := outgoing(g, n.ID, graph.EdgeHandles)
		if h, ok := want[ep]; ok && slices.Equal(got, []string{h}) {
			found[ep] = true
			if d.PrefixUnknown {
				t.Errorf("%s: PrefixUnknown = true", ep)
			}
			continue
		}
		// 前置きのないパスで、同じ処理本体を指す行が残ってはいけない
		for _, h := range got {
			if handlers[h] {
				t.Errorf("%s (%s) handles %s, want it only under the stripped prefix", ep, n.ID, h)
			}
		}
	}
	for ep := range want {
		if !found[ep] {
			t.Errorf("no endpoint %s handled by %s", ep, want[ep])
		}
	}
}
