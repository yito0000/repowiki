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
	{pkgs: []string{"database/sql", "github.com/jackc/pgx", "github.com/jmoiron/sqlx", "gorm.io/gorm", "github.com/uptrace/bun", "go.mongodb.org/mongo-driver", "github.com/gocql/gocql"}, key: "database", label: func(l i18n.Lang) string { return l.T("データベース") }},
	{pkgs: []string{"github.com/redis/go-redis", "github.com/go-redis/redis", "github.com/gomodule/redigo"}, key: "redis", label: named("Redis")},
	{pkgs: []string{"github.com/bradfitz/gomemcache"}, key: "memcached", label: named("Memcached")},
	{pkgs: []string{"github.com/segmentio/kafka-go", "github.com/IBM/sarama", "github.com/Shopify/sarama", "github.com/confluentinc/confluent-kafka-go"}, key: "kafka", label: named("Kafka"), queue: true},
	{pkgs: []string{"github.com/nats-io/nats.go"}, key: "nats", label: named("NATS"), queue: true},
	{pkgs: []string{"github.com/rabbitmq/amqp091-go", "github.com/streadway/amqp"}, key: "rabbitmq", label: named("RabbitMQ"), queue: true},
	{pkgs: []string{"net/http"}, names: []string{"Get", "Post", "PostForm", "Head", "Client.Do", "Client.Get", "Client.Post", "Client.PostForm", "Client.Head"}, key: "http-api", label: func(l i18n.Lang) string { return l.T("HTTP の API") }},
	{pkgs: []string{"github.com/go-resty/resty"}, key: "http-api", label: func(l i18n.Lang) string { return l.T("HTTP の API") }},
	{pkgs: []string{"google.golang.org/grpc"}, names: []string{"Dial", "DialContext", "NewClient"}, key: "grpc-server", label: func(l i18n.Lang) string { return l.T("gRPC のサーバ") }},
	{pkgs: []string{"net/smtp"}, names: []string{"SendMail", "Dial"}, key: "smtp", label: func(l i18n.Lang) string { return l.T("メールサーバ") }},
	{pkgs: []string{"os/exec"}, names: []string{"Command", "CommandContext"}, key: "command", label: func(l i18n.Lang) string { return l.T("外部のコマンド") }},
}

// cloudSDKs は、サービスごとにパッケージを分けたクラウドの SDK。パスの次の要素をサービスの名前にする。
var cloudSDKs = []struct {
	prefix, key, name string
	queues            []string
}{
	{"github.com/aws/aws-sdk-go-v2/service/", "aws", "AWS", []string{"sqs", "sns", "kinesis"}},
	{"github.com/aws/aws-sdk-go/service/", "aws", "AWS", []string{"sqs", "sns", "kinesis"}},
	{"cloud.google.com/go/", "gcp", "Google Cloud", []string{"pubsub"}},
}

// キューの宣言の名前の頭の語。受け取る語ならキューから、送る語ならキューへ矢印を引く。
var (
	consumeWords = []string{"Consume", "Subscribe", "Receive", "Read", "Fetch", "Poll"}
	produceWords = []string{"Publish", "Produce", "Send", "Write"}
)

// externalSystem は呼ばれた宣言の外部の相手。当たる規則がなければ ok は false。
type externalSystem struct {
	key, label string
	queue      bool
}

func classifyExternal(lang i18n.Lang, pkg, name string) (externalSystem, bool) {
	for _, r := range externalRules {
		for _, p := range r.pkgs {
			if len(r.names) > 0 {
				if pkg != p || !slices.Contains(r.names, name) {
					continue
				}
			} else if pkg != p && !strings.HasPrefix(pkg, p+"/") {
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
	for _, w := range consumeWords {
		if strings.HasPrefix(name, w) {
			return true, false
		}
	}
	for _, w := range produceWords {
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

// contextActors は、入ってくる相手と呼び出す相手を、入ってくる相手を先に、それぞれ key の順に返す。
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
		pkg := ""
		for _, e := range g.Incoming(d.Register, graph.EdgeCalls) {
			pkg = declPackage(g, e.From)
			break
		}
		grpc.add(code(d.Name), d.Name, n.ID, pkg)
	}
	cmd := &contextActor{key: "operator", label: lang.T("コマンドを実行する人"), in: true}
	for _, n := range g.NodesOfKind(graph.KindCommand) {
		d, _ := graph.Data[*graph.CommandData](n)
		cmd.add(code(d.Path), d.Path, n.ID, declPackage(g, enclosingFunc(g, n.Location)))
	}
	for _, id := range mainFuncs(g) {
		cmd.add(code(shortDecl(id)), shortDecl(id), id, declPackage(g, id))
	}
	for _, a := range []*contextActor{httpIn, grpc, cmd} {
		if len(a.decls) > 0 {
			incoming = append(incoming, a)
		}
	}

	// 外部の宣言への呼び出しの辺を辿る。インターフェースを通して外部の非公開の型のメソッドが呼ばれる辺は、
	// 呼ばれる側の宣言がノードにないので、辺の行き先の ID からパッケージと名前を読む
	byKey := map[string]*contextActor{}
	for _, e := range g.Edges() {
		if e.Kind != graph.EdgeCalls {
			continue
		}
		n, exists := g.Node(e.To)
		if exists && n.Kind != graph.KindExternal {
			continue
		}
		pkg, name, ok := strings.Cut(e.To, "#")
		if !ok {
			continue
		}
		sys, ok := classifyExternal(lang, pkg, name)
		if !ok {
			continue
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
		short := shortDecl(e.To)
		text, ev := code(short), e.From
		if xd, ok := graph.Data[*graph.ExternalData](n); ok {
			text, ev = mdLink(text, xd.PkgGoDevURL()), e.To
		}
		a.add(text, short, ev, declPackage(g, e.From))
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

// contextCenterLabel は図の中央の箱の名前を返す。モジュールが一つならそのパスの最後の要素、複数なら「このリポジトリ」。
func contextCenterLabel(g *graph.Graph, lang i18n.Lang) string {
	mods := g.NodesOfKind(graph.KindModule)
	if len(mods) == 1 {
		if md, ok := graph.Data[*graph.ModuleData](mods[0]); ok && md.Path != "" {
			return md.Path[strings.LastIndex(md.Path, "/")+1:]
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
	p.para(lang.T("入口（HTTP のエンドポイント、gRPC のサービス、CLI のコマンド）と、外部パッケージの宣言への呼び出しから、このリポジトリに入ってくる相手と、このリポジトリが呼び出す相手を示す。"+
		"呼び出す相手は呼ばれたパッケージの種類から決めたもので、接続先のホストや、どのデータベースかは読み取っていない。"), all...)
	p.diagram(mermaid.FlowchartDiagram("LR", nodes, edges), all...)
	p.header(lang.T("相手"), lang.T("向き"), lang.T("入口か呼び出す宣言"), lang.Plural("パッケージ"))
	for _, r := range rows {
		p.row(r.cells, r.ev...)
	}
	p.para(lang.T("呼び出す相手は、repowiki が種類を知っているパッケージ（データベース、キャッシュ、キュー、HTTP、gRPC、メール、外部のコマンド、AWS と Google Cloud の SDK）への呼び出しだけから描く。図にない相手を呼び出していないとは限らない。"), all...)
	return true
}
