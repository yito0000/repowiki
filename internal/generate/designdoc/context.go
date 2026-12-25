package designdoc

import (
	"slices"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/generate/mermaid"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
)

// システムの外側の図の、中央の箱と外部の相手の ID。図の中だけで使い、構造グラフのノード ID とは重ならない。
const (
	contextRepoID  = "context:repo"
	contextActorID = "context:ext:"
)

// contextMaxDecls は、表の一つのセルに並べる入口か呼ばれた宣言の数の上限。超えた分は数だけを書く。
const contextMaxDecls = 8

// externalRule は、呼ばれた外部の宣言を外部の相手に分類する規則の一つ。
type externalRule struct {
	// pkgs はパッケージのパス。names が空なら、そのパスかその下のパッケージの宣言すべてに当てる。
	// names があれば、そのパスのパッケージの、その名前の宣言だけに当てる。
	pkgs  []string
	names []string
	key   string
	label func(i18n.Lang) string
	queue bool
}

// named は訳さない製品の名前を返す関数を返す。
func named(s string) func(i18n.Lang) string { return func(i18n.Lang) string { return s } }

// externalRules は外部の相手の分類の表（docs/design/design-docs.md の「システムの外側」）。
var externalRules = []externalRule{
	{pkgs: []string{"database/sql", "github.com/jackc/pgx", "github.com/jmoiron/sqlx", "gorm.io/gorm", "github.com/uptrace/bun", "go.mongodb.org/mongo-driver/mongo", "go.mongodb.org/mongo-driver/v2/mongo", "github.com/gocql/gocql"}, key: "database", label: func(l i18n.Lang) string { return l.T("データベース") }},
	{pkgs: []string{"github.com/redis/go-redis", "github.com/go-redis/redis", "github.com/gomodule/redigo"}, key: "redis", label: named("Redis")},
	{pkgs: []string{"github.com/bradfitz/gomemcache"}, key: "memcached", label: named("Memcached")},
	{pkgs: []string{"github.com/segmentio/kafka-go", "github.com/IBM/sarama", "github.com/Shopify/sarama", "github.com/confluentinc/confluent-kafka-go"}, key: "kafka", label: named("Kafka"), queue: true},
	{pkgs: []string{"github.com/nats-io/nats.go"}, key: "nats", label: named("NATS"), queue: true},
	{pkgs: []string{"github.com/rabbitmq/amqp091-go", "github.com/streadway/amqp"}, key: "rabbitmq", label: named("RabbitMQ"), queue: true},
	{pkgs: []string{"net/http"}, names: []string{"Get", "Post", "PostForm", "Head", "Client.Do", "Client.Get", "Client.Post", "Client.PostForm", "Client.Head"}, key: "http-api", label: func(l i18n.Lang) string { return l.T("HTTP の API") }},
	{pkgs: []string{"net/http/httputil"}, names: []string{"NewSingleHostReverseProxy", "ReverseProxy", "ReverseProxy.ServeHTTP"}, key: "http-api", label: func(l i18n.Lang) string { return l.T("HTTP の API") }},
	{pkgs: []string{"github.com/go-resty/resty"}, key: "http-api", label: func(l i18n.Lang) string { return l.T("HTTP の API") }},
	{pkgs: []string{"google.golang.org/grpc"}, names: []string{"Dial", "DialContext", "NewClient"}, key: "grpc-server", label: func(l i18n.Lang) string { return l.T("gRPC のサーバ") }},
	{pkgs: []string{"net/smtp"}, names: []string{"SendMail", "Dial"}, key: "smtp", label: func(l i18n.Lang) string { return l.T("メールサーバ") }},
	{pkgs: []string{"os/exec"}, names: []string{"Command", "CommandContext"}, key: "command", label: func(l i18n.Lang) string { return l.T("外部のコマンド") }},
}

// notExternal は、分類の表のパスの下にあっても外部と通信しない補助のパッケージ（値の型、内部の実装、認証の部品）。
// このパスかその下のパッケージの宣言は、どの相手にも分類しない。
var notExternal = []string{
	"database/sql/driver",
	"github.com/jackc/pgx/v4/pgtype", "github.com/jackc/pgx/v5/pgtype",
	"cloud.google.com/go/civil", "cloud.google.com/go/internal", "cloud.google.com/go/auth",
	"cloud.google.com/go/iam", "cloud.google.com/go/longrunning", "cloud.google.com/go/compute/metadata", "cloud.google.com/go/rpcreplay",
}

// underPath は、パッケージのパス pkg が p そのものか、その下のパッケージかを返す。
func underPath(pkg, p string) bool { return pkg == p || strings.HasPrefix(pkg, p+"/") }

// cloudSDKs は、サービスごとにパッケージを分けたクラウドの SDK。パスの次の要素をサービスの名前にする。
var cloudSDKs = []struct {
	prefix, key, name string
	queues            []string
}{
	{"github.com/aws/aws-sdk-go-v2/service/", "aws", "AWS", []string{"sqs", "sns", "kinesis"}},
	{"github.com/aws/aws-sdk-go/service/", "aws", "AWS", []string{"sqs", "sns", "kinesis"}},
	{"cloud.google.com/go/", "gcp", "Google Cloud", []string{"pubsub"}},
}

// キューの宣言の名前（メソッドなら型名を除いた部分）の語。受け取る語ならキューから、送る語ならキューへ矢印を引く。
// consumeHeads と produceHeads は名前の頭に、consumeParts は名前のどこかに現れる語（QueueSubscribe、PullSubscribe）。
// Read と Fetch は、メタデータを取る名前（ReadPartitions、FetchOffset）も拾うので、メッセージを読む名前に絞る。
// Consume を含む語は、消費する側のクライアントを作る名前（NewConsumer）や管理の名前（AddConsumer）も拾い、受け取る向きにする。
var (
	consumeHeads = []string{"Consume", "Subscribe", "Receive", "ReadMessage", "ReadBatch", "FetchMessage", "Poll", "GetRecords"}
	consumeParts = []string{"Subscribe", "Consume"}
	produceHeads = []string{"Publish", "Produce", "Send", "Write", "PutRecord"}
)

// externalSystem は呼ばれた宣言の外部の相手。当たる規則がなければ ok は false。
type externalSystem struct {
	key, label string
	queue      bool
}

func classifyExternal(lang i18n.Lang, pkg, name string) (externalSystem, bool) {
	for _, p := range notExternal {
		if underPath(pkg, p) {
			return externalSystem{}, false
		}
	}
	for _, r := range externalRules {
		for _, p := range r.pkgs {
			if len(r.names) > 0 {
				if pkg != p || !slices.Contains(r.names, name) {
					continue
				}
			} else if !underPath(pkg, p) {
				continue
			}
			return externalSystem{key: r.key, label: r.label(lang), queue: r.queue}, true
		}
	}
	for _, c := range cloudSDKs {
		rest, ok := strings.CutPrefix(pkg, c.prefix)
		if !ok {
			continue
		}
		svc, _, _ := strings.Cut(rest, "/")
		if svc == "" {
			continue
		}
		return externalSystem{key: c.key + ":" + svc, label: lang.F("%s（%s）", c.name, svc), queue: slices.Contains(c.queues, svc)}, true
	}
	return externalSystem{}, false
}

// queueDirection は、キューの宣言の名前から向きを返す。受け取るなら in、送るなら out、どちらでもなければ両方 false。
func queueDirection(name string) (in, out bool) {
	if i := strings.LastIndex(name, "."); i >= 0 {
		name = name[i+1:]
	}
	for _, w := range consumeHeads {
		if strings.HasPrefix(name, w) {
			return true, false
		}
	}
	for _, w := range consumeParts {
		if strings.Contains(name, w) {
			return true, false
		}
	}
	for _, w := range produceHeads {
		if strings.HasPrefix(name, w) {
			return false, true
		}
	}
	return false, false
}

// contextActor は図の外部の相手の一つ。
type contextActor struct {
	key, label, page string
	in, out          bool
	// decls は表に並べる入口か呼ばれた宣言の、表示の文字列から並べる順のキーへの対応。ev はその根拠のノード ID。
	decls map[string]string
	ev    map[string]bool
	// pkgs は受けるか呼ぶリポジトリのパッケージのノード ID。
	pkgs map[string]bool
}

// add は宣言を足す。text は表に書く文字列（リンクを含みうる）、name は並べる順のキーにする名前。
func (a *contextActor) add(text, name, id, pkg string) {
	if a.decls == nil {
		a.decls, a.ev, a.pkgs = map[string]string{}, map[string]bool{}, map[string]bool{}
	}
	a.decls[text] = name
	if id != "" {
		a.ev[id] = true
	}
	if pkg != "" {
		a.pkgs[pkg] = true
	}
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// declPackage は宣言（関数かメソッド）のノード ID から、そのパッケージのノード ID を返す。
func declPackage(g *graph.Graph, id string) string {
	if n, ok := g.Node(id); ok {
		if dd, ok := graph.Data[*graph.DeclData](n); ok {
			return dd.Package
		}
	}
	return ""
}

// filePackage はファイルのノード ID から、そのファイルを含むパッケージのノード ID を返す。
func filePackage(g *graph.Graph, id string) string {
	for _, e := range g.Incoming(id, graph.EdgeContains) {
		if n, ok := g.Node(e.From); ok && n.Kind == graph.KindPackage {
			return n.ID
		}
	}
	return ""
}

// contextActors は、入口から決めた相手（HTTP、gRPC、コマンドの順）を先に、外部の宣言から決めた相手を key の順に後に返す。
// 外部の宣言から決めた相手には、受け取るだけのキューのように、入ってくる向きだけを持つものもある。
func contextActors(g *graph.Graph, lang i18n.Lang) []*contextActor {
	var incoming []*contextActor
	httpIn := &contextActor{key: "http-client", label: lang.T("HTTP のクライアント"), in: true, page: APIPath}
	for _, n := range apiEndpoints(g) {
		d, _ := graph.Data[*graph.EndpointData](n)
		httpIn.add(code(d.Method+" "+d.Path), d.Path+" "+d.Method, n.ID, declPackage(g, d.Registrar))
	}
	grpc := &contextActor{key: "grpc-client", label: lang.T("gRPC のクライアント"), in: true, page: APIPath}
	for _, n := range g.NodesOfKind(graph.KindService) {
		d, _ := graph.Data[*graph.ServiceData](n)
		grpc.add(code(d.Name), d.Name, n.ID, "")
		for _, e := range g.Incoming(d.Register, graph.EdgeCalls) {
			grpc.add(code(d.Name), d.Name, n.ID, declPackage(g, e.From))
		}
	}
	cmd := &contextActor{key: "operator", label: lang.T("コマンドを実行する人"), in: true}
	for _, n := range g.NodesOfKind(graph.KindCommand) {
		d, _ := graph.Data[*graph.CommandData](n)
		cmd.add(code(d.Path), d.Path, n.ID, declPackage(g, enclosingFunc(g, n.Location)))
	}
	for _, id := range mainFuncs(g) {
		cmd.add(code(shortDecl(g, id)), shortDecl(g, id), id, declPackage(g, id))
	}
	for _, a := range []*contextActor{httpIn, grpc, cmd} {
		if len(a.decls) > 0 {
			incoming = append(incoming, a)
		}
	}

	// 外部の宣言を使う辺を辿る。材料は三つある。
	// 一つは関数から外部の宣言への呼び出しの辺で、インターフェースを通して外部の型のメソッドが呼ばれる辺も、
	// 値の流れが見えれば入る。その呼ばれる側の宣言はノードにないことがあるので、辺の行き先の ID からパッケージと名前を読む。
	// 二つめは、エンドポイントから外部のハンドラへの handles の辺で、構造体リテラルで作って登録した httputil.ReverseProxy を拾う。
	// 三つめは、テストでないファイルから外部の関数やメソッドへの参照の辺である。外部のインターフェースのメソッド
	// （sarama の ConsumerGroup.Consume など）を呼んでも、実装の値が外部で作られると呼び出しの辺はできないので、参照で補う。
	byKey := map[string]*contextActor{}
	use := func(from, to, pkg string, ref bool) {
		n, exists := g.Node(to)
		if exists && n.Kind != graph.KindExternal {
			return
		}
		xd, _ := graph.Data[*graph.ExternalData](n)
		if ref && (xd == nil || !strings.HasPrefix(xd.Signature, "func")) {
			return // 型の参照は使い方を表さない
		}
		ext, name, ok := strings.Cut(to, "#")
		if !ok {
			return
		}
		sys, ok := classifyExternal(lang, ext, name)
		if !ok {
			return
		}
		a := byKey[sys.key]
		if a == nil {
			a = &contextActor{key: sys.key, label: sys.label}
			byKey[sys.key] = a
		}
		if sys.queue {
			in, out := queueDirection(name)
			a.in = a.in || in
			a.out = a.out || out
		} else {
			a.out = true
		}
		short := shortDecl(g, to)
		text, ev := code(short), from
		if xd != nil {
			text, ev = mdLink(text, xd.PkgGoDevURL()), to
		}
		a.add(text, short, ev, pkg)
	}
	for _, e := range g.Edges() {
		switch e.Kind {
		case graph.EdgeCalls:
			use(e.From, e.To, declPackage(g, e.From), false)
		case graph.EdgeHandles:
			n, _ := g.Node(e.From)
			if d, ok := graph.Data[*graph.EndpointData](n); ok && !(d.ViaImport && d.Exposure == graph.NotExposed) {
				use(e.From, e.To, declPackage(g, d.Registrar), false)
			}
		case graph.EdgeReferences:
			f, ok := g.Node(e.From)
			fd, _ := graph.Data[*graph.FileData](f)
			if !ok || fd == nil || fd.Test || fd.Excluded != "" {
				continue
			}
			use(e.From, e.To, filePackage(g, e.From), true)
		}
	}
	keys := map[string]bool{}
	for k := range byKey {
		keys[k] = true
	}
	out := incoming
	for _, k := range sortedKeys(keys) {
		a := byKey[k]
		if !a.in && !a.out {
			// キューの、向きの分からない宣言だけを呼んでいる。つながっていることだけを描く
			a.out = true
		}
		out = append(out, a)
	}
	return out
}

// contextCenterLabel は図の中央の箱の名前を返す。モジュールが一つならそのパスの最後の要素（メジャーバージョンの /vN を除く）、
// 複数なら「このリポジトリ」。
func contextCenterLabel(g *graph.Graph, lang i18n.Lang) string {
	mods := g.NodesOfKind(graph.KindModule)
	if len(mods) == 1 {
		if md, ok := graph.Data[*graph.ModuleData](mods[0]); ok && md.Path != "" {
			return graph.LastPathElem(md.Path)
		}
	}
	return lang.T("このリポジトリ")
}

// contextSection はシステムの外側の節を足す。入ってくる相手も呼び出す相手もなければ何も足さず false を返す。
func (p *Page) contextSection(g *graph.Graph, l Links, pkgLink func(id string) string) bool {
	lang := l.Lang()
	actors := contextActors(g, lang)
	if len(actors) == 0 {
		return false
	}
	nodes := []mermaid.Node{{ID: contextRepoID, Label: contextCenterLabel(g, lang)}}
	var edges []mermaid.Edge
	seen := map[string]bool{}
	type row struct {
		cells []string
		ev    []string
	}
	var rows []row
	for _, a := range actors {
		id := contextActorID + a.key
		nodes = append(nodes, mermaid.Node{ID: id, Label: a.label, Page: a.page})
		var dir []string
		if a.in {
			edges = append(edges, mermaid.Edge{From: id, To: contextRepoID})
			dir = append(dir, lang.T("入ってくる"))
		}
		if a.out {
			edges = append(edges, mermaid.Edge{From: contextRepoID, To: id})
			dir = append(dir, lang.T("呼び出す"))
		}
		texts := make([]string, 0, len(a.decls))
		for t := range a.decls {
			texts = append(texts, t)
		}
		sort.Slice(texts, func(i, j int) bool {
			if a.decls[texts[i]] != a.decls[texts[j]] {
				return a.decls[texts[i]] < a.decls[texts[j]]
			}
			return texts[i] < texts[j]
		})
		ev := sortedKeys(a.ev)
		declCell := lang.Join(texts)
		if len(texts) > contextMaxDecls {
			declCell = lang.F("%s ほか %d 件", lang.Join(texts[:contextMaxDecls]), len(texts)-contextMaxDecls)
		}
		if a.page != "" {
			declCell = lang.F("%s（%s）", declCell, mdLink(lang.T("API 仕様"), l.Page(ArchitecturePath, a.page)))
		}
		var links []string
		for _, id := range sortedKeys(a.pkgs) {
			links = append(links, pkgLink(id))
			ev = append(ev, id)
		}
		for _, id := range ev {
			seen[id] = true
		}
		rows = append(rows, row{cells: []string{a.label, lang.Join(dir), declCell, lang.Join(links)}, ev: ev})
	}

	all := sortedKeys(seen)
	p.heading(2, lang.T("システムの外側"))
	p.para(lang.T("入口（HTTP のエンドポイント、gRPC のサービス、CLI のコマンド）と、外部パッケージの関数やメソッドを使う箇所から、このリポジトリに入ってくる相手と、このリポジトリが呼び出す相手を示す。"+
		"呼び出す相手は呼ばれたパッケージの種類から決めたもので、接続先のホストや、どのデータベースかは読み取っていない。"), all...)
	p.diagram(mermaid.FlowchartDiagram("LR", nodes, edges), all...)
	p.header(lang.T("相手"), lang.T("向き"), lang.T("入口か呼び出す宣言"), lang.Plural("パッケージ"))
	for _, r := range rows {
		p.row(r.cells, r.ev...)
	}
	p.para(lang.T("呼び出す相手は、repowiki が種類を知っているパッケージ（データベース、キャッシュ、キュー、HTTP、gRPC、メール、外部のコマンド、AWS と Google Cloud の SDK）への呼び出しだけから描く。図にない相手を呼び出していないとは限らない。"), all...)
	return true
}
