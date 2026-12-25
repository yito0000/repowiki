package designdoc

import (
	"slices"
	"strings"
	"testing"

	"github.com/yito0000/repowiki/internal/generate/block"
	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/i18n"
)

func TestClassifyExternal(t *testing.T) {
	cases := []struct {
		id, key, label string
		queue          bool
	}{
		{"database/sql#DB.QueryContext", "database", "データベース", false},
		{"github.com/jackc/pgx/v5/pgxpool#Pool.Query", "database", "データベース", false},
		{"github.com/redis/go-redis/v9#Client.Get", "redis", "Redis", false},
		{"net/http#Client.Do", "http-api", "HTTP の API", false},
		{"net/http#Get", "http-api", "HTTP の API", false},
		{"google.golang.org/grpc#NewClient", "grpc-server", "gRPC のサーバ", false},
		{"os/exec#CommandContext", "command", "外部のコマンド", false},
		{"net/smtp#SendMail", "smtp", "メールサーバ", false},
		{"github.com/IBM/sarama#syncProducer.SendMessage", "kafka", "Kafka", true},
		{"github.com/aws/aws-sdk-go-v2/service/s3#Client.PutObject", "aws:s3", "AWS（s3）", false},
		{"github.com/aws/aws-sdk-go-v2/service/sqs#Client.ReceiveMessage", "aws:sqs", "AWS（sqs）", true},
		{"cloud.google.com/go/pubsub#Topic.Publish", "gcp:pubsub", "Google Cloud（pubsub）", true},
		// 送る関数でない net/http と、サーバの側の grpc は呼び出す相手にしない
		{"net/http#NewRequest", "", "", false},
		{"net/http#ListenAndServe", "", "", false},
		{"google.golang.org/grpc#NewServer", "", "", false},
		{"os/exec#LookPath", "", "", false},
		// パスの区切りでだけ前方一致させる
		{"github.com/jackc/pgxfoo#Open", "", "", false},
		{"database/sqlite#Open", "", "", false},
		// サービスの名前のないクラウドの SDK のパス
		{"cloud.google.com/go#Version", "", "", false},
		{"net/http/httputil#NewSingleHostReverseProxy", "http-api", "HTTP の API", false},
		{"net/http/httputil#ReverseProxy.ServeHTTP", "http-api", "HTTP の API", false},
		{"net/http/httputil#ReverseProxy.ModifyResponse", "", "", false},
		{"go.mongodb.org/mongo-driver/v2/mongo#Collection.Find", "database", "データベース", false},
		// 分類の表のパスの下にある、外部と通信しない補助のパッケージ
		{"go.mongodb.org/mongo-driver/bson/primitive#NewObjectID", "", "", false},
		{"github.com/jackc/pgx/v5/pgtype#Text.Scan", "", "", false},
		{"database/sql/driver#IsValue", "", "", false},
		{"cloud.google.com/go/civil#DateOf", "", "", false},
		{"cloud.google.com/go/compute/metadata#ProjectID", "", "", false},
	}
	for _, c := range cases {
		pkg, name, _ := strings.Cut(c.id, "#")
		got, ok := classifyExternal(i18n.Ja, pkg, name)
		if ok != (c.key != "") || got.key != c.key || got.label != c.label || got.queue != c.queue {
			t.Errorf("%s: got %+v, %v; want key %q label %q queue %v", c.id, got, ok, c.key, c.label, c.queue)
		}
	}
}

func TestQueueDirection(t *testing.T) {
	cases := []struct {
		name    string
		in, out bool
	}{
		{"Reader.ReadMessage", true, false},
		{"ConsumerGroup.Consume", true, false},
		{"Conn.Subscribe", true, false},
		{"Client.ReceiveMessage", true, false},
		{"Writer.WriteMessages", false, true},
		{"Conn.Publish", false, true},
		{"syncProducer.SendMessage", false, true},
		{"Conn.QueueSubscribe", true, false},
		{"JetStreamContext.PullSubscribe", true, false},
		{"Client.GetRecords", true, false},
		{"Client.SubscribeToShard", true, false},
		{"Client.PutRecord", false, true},
		// メタデータを読む名前は受け取る語に当てない
		{"Conn.ReadPartitions", false, false},
		{"Broker.FetchOffset", false, false},
		{"Consumer.FetchMessage", true, false},
		// 型の名前は見ない（Reader の Close は向きが分からない）
		{"Reader.Close", false, false},
		{"Connect", false, false},
		{"NewReader", false, false},
	}
	for _, c := range cases {
		in, out := queueDirection(c.name)
		if in != c.in || out != c.out {
			t.Errorf("%s: got in=%v out=%v, want in=%v out=%v", c.name, in, out, c.in, c.out)
		}
	}
}

// TestShortDecl は、外部のパッケージとモジュールのルートからはメジャーバージョンを除き、
// リポジトリ内の api/v2 のようなディレクトリの名前は残すことを確かめる。
func TestShortDecl(t *testing.T) {
	g := graph.New()
	for _, p := range []string{"example.com/shop/v3", "example.com/shop/v3/api/v1", "example.com/shop/v3/api/v2"} {
		g.AddNode(graph.Node{ID: p, Kind: graph.KindPackage, Data: &graph.PackageData{ImportPath: p, Module: "example.com/shop/v3"}})
	}
	for id, want := range map[string]string{
		"github.com/redis/go-redis/v9#Client.Get": "go-redis.Client.Get",
		"example.com/shop/v3#main":                "shop.main",
		"example.com/shop/v3/api/v1#Orders.List":  "v1.Orders.List",
		"example.com/shop/v3/api/v2#Orders.List":  "v2.Orders.List",
	} {
		if got := shortDecl(g, id); got != want {
			t.Errorf("%s: got %q, want %q", id, got, want)
		}
	}
}

// TestFuncLabel は、リポジトリ内の関数の表示名が shortDecl と同じ規則でパッケージ名を付けることを確かめる。
// ビジネスロジックの見出しと、API 仕様やアーキテクチャ設計の表で、同じ関数が別の名前にならないようにするためである。
func TestFuncLabel(t *testing.T) {
	g := graph.New()
	for _, p := range []string{"example.com/shop/v3", "example.com/shop/v3/api/v2"} {
		g.AddNode(graph.Node{ID: p, Kind: graph.KindPackage, Data: &graph.PackageData{ImportPath: p, Module: "example.com/shop/v3"}})
	}
	for _, c := range []struct{ pkg, name, want string }{
		{"example.com/shop/v3", "Order.Validate", "shop.Order.Validate"},
		{"example.com/shop/v3/api/v2", "Orders.List", "v2.Orders.List"},
	} {
		id := c.pkg + "#" + c.name
		g.AddNode(graph.Node{ID: id, Kind: graph.KindMethod, Name: c.name, Data: &graph.DeclData{Package: c.pkg}})
		if got := funcLabel(g, id); got != c.want || got != shortDecl(g, id) {
			t.Errorf("%s: got %q, want %q (shortDecl %q)", id, got, c.want, shortDecl(g, id))
		}
	}
}

// TestTypeLabel は、DB 設計の「対応する型」の名前も、関数と同じ規則でパッケージ名を付けることを確かめる。
func TestTypeLabel(t *testing.T) {
	g := graph.New()
	for _, p := range []string{"example.com/shop/v3", "example.com/shop/v3/api/v2"} {
		g.AddNode(graph.Node{ID: p, Kind: graph.KindPackage, Data: &graph.PackageData{ImportPath: p, Module: "example.com/shop/v3"}})
	}
	for pkg, want := range map[string]string{"example.com/shop/v3": "shop.Order", "example.com/shop/v3/api/v2": "v2.Order"} {
		n := graph.Node{ID: pkg + "#Order", Kind: graph.KindType, Name: "Order", Data: &graph.DeclData{Package: pkg}}
		if got := typeLabel(g, n); got != want {
			t.Errorf("%s: got %q, want %q", n.ID, got, want)
		}
	}
}

// TestArchitecture_ContextReverseProxy は、構造体リテラルで作った ReverseProxy をハンドラに登録しただけでも、
// HTTP の API を呼び出す相手に描き、公開されない登録と、型への参照だけでは描かないことを確かめる。
func TestArchitecture_ContextReverseProxy(t *testing.T) {
	const proxy = "net/http/httputil#ReverseProxy"
	for _, c := range []struct {
		name string
		data graph.EndpointData
		kind graph.EdgeKind
		want bool
	}{
		{"ハンドラに登録", graph.EndpointData{}, graph.EdgeHandles, true},
		{"公開されない import による登録", graph.EndpointData{ViaImport: true, Exposure: graph.NotExposed}, graph.EdgeHandles, false},
		{"型への参照だけ", graph.EndpointData{}, graph.EdgeReferences, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := pkgGraph("api")
			g.AddNode(graph.Node{ID: "m/api#Routes", Kind: graph.KindFunction, Data: &graph.DeclData{Package: "m/api"}})
			g.AddNode(graph.Node{ID: proxy, Kind: graph.KindExternal, Data: &graph.ExternalData{Package: "net/http/httputil", Name: "ReverseProxy", Signature: "type httputil.ReverseProxy struct{...}"}})
			d := c.data
			d.Method, d.Path, d.Registrar = "ANY", "/up/", "m/api#Routes"
			g.AddNode(graph.Node{ID: "endpoint:ANY /up/", Kind: graph.KindEndpoint, Data: &d})
			from := "endpoint:ANY /up/"
			if c.kind == graph.EdgeReferences {
				from = graph.FileID("api/routes.go")
				g.AddNode(graph.Node{ID: from, Kind: graph.KindFile, Data: &graph.FileData{Path: "api/routes.go"}})
				g.AddEdge(graph.Edge{From: "m/api", To: from, Kind: graph.EdgeContains})
			}
			g.AddEdge(graph.Edge{From: from, To: proxy, Kind: c.kind})
			var row *block.Block
			for _, b := range sectionBlocks(Architecture(input(g)), "システムの外側") {
				if b.Kind == block.Row && b.Cells[0] == "HTTP の API" {
					row = &b
				}
			}
			if (row != nil) != c.want {
				t.Fatalf("row = %+v, want %v", row, c.want)
			}
			if row != nil && (row.Cells[1] != "呼び出す" || !strings.Contains(row.Cells[2], "httputil.ReverseProxy") || !strings.Contains(row.Cells[3], "m/api")) {
				t.Errorf("row = %+v", *row)
			}
		})
	}
}

// contextGraph は、HTTP のエンドポイント、gRPC のサービス、CLI のコマンド、ほかの入口に届かない main と、
// データベース、Kafka、NATS を使うリポジトリのグラフを返す。外部の宣言の辺は、解析器が作る形に合わせる。
func contextGraph() *graph.Graph {
	g := pkgGraph("cmd/app", "cmd/worker", "cmd/admin", "api", "pb", "store", "queue", "consumer")
	g.AddNode(graph.Node{ID: "m", Kind: graph.KindModule, Data: &graph.ModuleData{Path: "example.com/shop/v2"}})
	fn := func(pkg, name string) string {
		id := "m/" + pkg + "#" + name
		g.AddNode(graph.Node{ID: id, Kind: graph.KindFunction, Name: name, Data: &graph.DeclData{Package: "m/" + pkg}})
		return id
	}
	file := func(pkg, path string, test bool) string {
		id := graph.FileID(path)
		g.AddNode(graph.Node{ID: id, Kind: graph.KindFile, Data: &graph.FileData{Path: path, Test: test}})
		g.AddEdge(graph.Edge{From: "m/" + pkg, To: id, Kind: graph.EdgeContains})
		return id
	}
	ext := func(id, sig string) string {
		pkg, name, _ := strings.Cut(id, "#")
		g.AddNode(graph.Node{ID: id, Kind: graph.KindExternal, Data: &graph.ExternalData{Package: pkg, Name: name, Signature: sig}})
		return id
	}
	for _, d := range []string{"cmd/app", "cmd/worker"} {
		n, _ := g.Node("m/" + d)
		n.Data.(*graph.PackageData).Name = "main"
	}
	appFile := file("cmd/app", "cmd/app/main.go", false)
	g.AddNode(graph.Node{ID: "m/cmd/app#main", Kind: graph.KindFunction, Name: "main", Location: graph.Location{File: "cmd/app/main.go", StartLine: 1, EndLine: 20}, Data: &graph.DeclData{Package: "m/cmd/app"}})
	g.AddEdge(graph.Edge{From: appFile, To: "m/cmd/app#main", Kind: graph.EdgeContains})
	appMain, workerMain := "m/cmd/app#main", fn("cmd/worker", "main")
	routes, find, consume, notify := fn("api", "Routes"), fn("store", "Find"), fn("queue", "Consume"), fn("queue", "Notify")
	register, adminServe := fn("pb", "RegisterOrdersServer"), fn("cmd/admin", "Serve")
	g.AddEdge(graph.Edge{From: appMain, To: routes, Kind: graph.EdgeCalls})
	g.AddEdge(graph.Edge{From: workerMain, To: consume, Kind: graph.EdgeCalls})
	g.AddNode(graph.Node{ID: "endpoint:GET /items", Kind: graph.KindEndpoint, Data: &graph.EndpointData{Method: "GET", Path: "/items", Registrar: routes}})
	// CLI のコマンドは、定義の行を含む関数（cmd/app の main）のパッケージで受ける
	g.AddNode(graph.Node{ID: "command:shop serve", Kind: graph.KindCommand, Location: graph.Location{File: "cmd/app/main.go", StartLine: 5}, Data: &graph.CommandData{Path: "shop serve"}})
	// gRPC のサービスは、登録の関数を呼ぶすべてのパッケージで受ける
	g.AddNode(graph.Node{ID: "service:shop.Orders", Kind: graph.KindService, Data: &graph.ServiceData{Name: "shop.Orders", Register: register}})
	g.AddEdge(graph.Edge{From: appMain, To: register, Kind: graph.EdgeCalls})
	g.AddEdge(graph.Edge{From: adminServe, To: register, Kind: graph.EdgeCalls})

	g.AddEdge(graph.Edge{From: find, To: ext("database/sql#DB.QueryContext", "func (*sql.DB).QueryContext(...)"), Kind: graph.EdgeCalls})
	// kafka-go の Writer をリポジトリのインターフェースに入れて送る。値の流れが見えるので呼び出しの辺はできるが、
	// メソッドはリポジトリから名前で参照されないので、呼ばれる側のノードはない
	g.AddEdge(graph.Edge{From: notify, To: "github.com/segmentio/kafka-go#Writer.WriteMessages", Kind: graph.EdgeCalls, Data: graph.CallsData{Candidate: true}})
	// sarama の ConsumerGroup はインターフェースで、実装の値は sarama の中で作られるので、呼び出しの辺はできない。
	// ファイルからインターフェースのメソッドへの参照の辺だけがある
	// 参照の辺の元のパッケージ（consumer）は、呼び出しの辺を持たなくても表のパッケージの列に出る
	consumerFile := file("consumer", "consumer/consume.go", false)
	g.AddEdge(graph.Edge{From: consumerFile, To: ext("github.com/IBM/sarama#ConsumerGroup.Consume", "func (sarama.ConsumerGroup).Consume(...) error"), Kind: graph.EdgeReferences})
	queueFile := file("queue", "queue/types.go", false)
	// 型だけの参照と、テストのファイルからの参照は、使い方を表さないので描かない
	g.AddEdge(graph.Edge{From: queueFile, To: ext("github.com/redis/go-redis/v9#Client", "type redis.Client struct{...}"), Kind: graph.EdgeReferences})
	testFile := file("queue", "queue/consume_test.go", true)
	g.AddEdge(graph.Edge{From: testFile, To: ext("os/exec#Command", "func exec.Command(...) *exec.Cmd"), Kind: graph.EdgeReferences})
	// NATS はつなぐ関数だけを呼ぶので、向きは分からない
	g.AddEdge(graph.Edge{From: notify, To: "github.com/nats-io/nats.go#Connect", Kind: graph.EdgeCalls})
	// 表にないパッケージと、リポジトリの中の関数への呼び出しは描かない
	g.AddEdge(graph.Edge{From: find, To: "strings#Cut", Kind: graph.EdgeCalls})
	g.AddEdge(graph.Edge{From: routes, To: find, Kind: graph.EdgeCalls})
	return g
}

func sectionBlocks(p *Page, heading string) []block.Block {
	var out []block.Block
	in := false
	for _, b := range p.Blocks {
		if b.Kind == block.Heading && b.Level <= 2 {
			in = b.Text == heading
			continue
		}
		if in {
			out = append(out, b)
		}
	}
	return out
}

func TestArchitecture_ContextSection(t *testing.T) {
	g := contextGraph()
	p := Architecture(input(g))
	if !strings.Contains(p.Blocks[1].Text, "このリポジトリに入ってくる相手") {
		t.Errorf("intro = %q", p.Blocks[1].Text)
	}
	if p.Blocks[2].Text != "システムの外側" {
		t.Fatalf("the section does not follow the intro: %q", p.Blocks[2].Text)
	}
	blocks := sectionBlocks(p, "システムの外側")
	var diagram string
	rows := map[string]block.Block{}
	for _, b := range blocks {
		if b.Kind == block.Code {
			diagram = b.Text
		}
		if b.Kind == block.Row && !b.Header {
			rows[b.Cells[0]] = b
		}
	}
	// 中央の箱は、モジュールのパスの最後の要素から /v2 を除いた名前にする
	want := "flowchart LR\n" +
		`  n0["データベース"]` + "\n" +
		`  n1["gRPC のクライアント"]` + "\n" +
		`  n2["HTTP のクライアント"]` + "\n" +
		`  n3["Kafka"]` + "\n" +
		`  n4["NATS"]` + "\n" +
		`  n5["コマンドを実行する人"]` + "\n" +
		`  n6["shop"]` + "\n" +
		"  n1 --> n6\n" +
		"  n2 --> n6\n" +
		"  n3 --> n6\n" +
		"  n5 --> n6\n" +
		"  n6 --> n0\n" +
		"  n6 --> n3\n" +
		"  n6 --> n4\n"
	if diagram != want {
		t.Errorf("diagram:\n%s\nwant:\n%s", diagram, want)
	}

	// 入口から決めた相手を先に、外部の宣言から決めた相手を key の順に並べる
	var order []string
	for _, b := range blocks {
		if b.Kind == block.Row && !b.Header {
			order = append(order, b.Cells[0])
		}
	}
	if got := strings.Join(order, ","); got != "HTTP のクライアント,gRPC のクライアント,コマンドを実行する人,データベース,Kafka,NATS" {
		t.Errorf("rows = %s", got)
	}

	// cmd/app の main はエンドポイントの登録に届くので、コマンドの入口に数えない
	op := rows["コマンドを実行する人"]
	if op.Cells[2] != "`shop serve`、`worker.main`" || op.Cells[3] != "[m/cmd/app](modules/m/cmd/app/index.md)、[m/cmd/worker](modules/m/cmd/worker/index.md)" ||
		!slices.Contains(op.Evidence, "command:shop serve") || !slices.Contains(op.Evidence, "m/cmd/worker#main") || slices.Contains(op.Evidence, "m/cmd/app#main") {
		t.Errorf("operator row = %+v", op)
	}
	grpc := rows["gRPC のクライアント"]
	if grpc.Cells[1] != "入ってくる" || grpc.Cells[2] != "`shop.Orders`（[API 仕様](design/api.md)）" ||
		grpc.Cells[3] != "[m/cmd/admin](modules/m/cmd/admin/index.md)、[m/cmd/app](modules/m/cmd/app/index.md)" || !slices.Contains(grpc.Evidence, "service:shop.Orders") {
		t.Errorf("grpc row = %+v", grpc)
	}
	http := rows["HTTP のクライアント"]
	if http.Cells[1] != "入ってくる" || !strings.Contains(http.Cells[2], "`GET /items`（[API 仕様](design/api.md)）") || !strings.Contains(http.Cells[3], "m/api") {
		t.Errorf("http row = %+v", http)
	}
	kafka := rows["Kafka"]
	if kafka.Cells[1] != "入ってくる、呼び出す" || kafka.Cells[3] != "[m/consumer](modules/m/consumer/index.md)、[m/queue](modules/m/queue/index.md)" {
		t.Errorf("kafka row = %+v", kafka)
	}
	// ノードのある宣言は pkg.go.dev にリンクして根拠にし、ノードのない宣言は呼び出した関数を根拠にする
	if !strings.Contains(kafka.Cells[2], "[`sarama.ConsumerGroup.Consume`](https://pkg.go.dev/github.com/IBM/sarama#ConsumerGroup.Consume)") ||
		!strings.Contains(kafka.Cells[2], "`kafka-go.Writer.WriteMessages`") ||
		!slices.Contains(kafka.Evidence, "github.com/IBM/sarama#ConsumerGroup.Consume") ||
		!slices.Contains(kafka.Evidence, "m/queue#Notify") {
		t.Errorf("kafka row = %+v", kafka)
	}
	if _, ok := rows["Redis"]; ok {
		t.Errorf("a type reference made a row: %+v", rows["Redis"])
	}
	if _, ok := rows["外部のコマンド"]; ok {
		t.Errorf("a reference from a test file made a row: %+v", rows["外部のコマンド"])
	}
	db := rows["データベース"]
	if db.Cells[1] != "呼び出す" || !slices.Contains(db.Evidence, "database/sql#DB.QueryContext") || !strings.Contains(db.Cells[3], "m/store") || strings.Contains(db.Cells[3], "m/api") {
		t.Errorf("database row = %+v", db)
	}
	for _, b := range blocks {
		for _, id := range b.Evidence {
			if _, ok := g.Node(id); !ok {
				t.Errorf("evidence %q has no node: %+v", id, b)
			}
		}
	}
}

func TestArchitecture_NoContext(t *testing.T) {
	g := pkgGraph("lib")
	g.AddNode(graph.Node{ID: "m/lib#F", Kind: graph.KindFunction, Data: &graph.DeclData{Package: "m/lib"}})
	g.AddEdge(graph.Edge{From: "m/lib#F", To: "strings#Cut", Kind: graph.EdgeCalls})
	p := Architecture(input(g))
	if p.Blocks[1].Text != "パッケージの import の関係から、リポジトリの構成と依存の向きを示す。" {
		t.Errorf("intro = %q", p.Blocks[1].Text)
	}
	for _, b := range p.Blocks {
		if b.Text == "システムの外側" {
			t.Errorf("a section without parties: %+v", p.Blocks)
		}
	}
}

type enLinks struct{ nopLinks }

func (enLinks) Lang() i18n.Lang { return i18n.En }

// TestArchitecture_ContextEnglish は、英語の対訳が揃っていて、モジュールが複数なら中央の箱を「このリポジトリ」にすることを確かめる。
func TestArchitecture_ContextEnglish(t *testing.T) {
	g := contextGraph()
	g.AddNode(graph.Node{ID: "m2", Kind: graph.KindModule, Data: &graph.ModuleData{Path: "example.com/tools"}})
	g.AddEdge(graph.Edge{From: "m/store#Find", To: "github.com/aws/aws-sdk-go-v2/service/s3#Client.PutObject", Kind: graph.EdgeCalls})
	in := input(g)
	in.Links = enLinks{}
	got := block.Write(Architecture(in).Blocks)
	for _, s := range []string{"## Outside the repository", `["This repository"]`, `["AWS (s3)"]`, "| Kafka | Incoming, Outgoing |", "People running commands"} {
		if !strings.Contains(got, s) {
			t.Errorf("missing %q:\n%s", s, got)
		}
	}
}

// TestArchitecture_ContextDecls は、受け取るだけのキューに中央への矢印だけを引くこと、宣言を名前の順に並べること、
// セルに並べる宣言の数に上限があることを確かめる。
func TestArchitecture_ContextDecls(t *testing.T) {
	for _, endpoints := range []int{contextMaxDecls, contextMaxDecls + 1} {
		g := pkgGraph("api", "sub")
		g.AddNode(graph.Node{ID: "m/api#Routes", Kind: graph.KindFunction, Data: &graph.DeclData{Package: "m/api"}})
		g.AddNode(graph.Node{ID: "m/sub#Run", Kind: graph.KindFunction, Data: &graph.DeclData{Package: "m/sub"}})
		for i := range endpoints {
			path := "/p" + string(rune('a'+i))
			g.AddNode(graph.Node{ID: "endpoint:GET " + path, Kind: graph.KindEndpoint, Data: &graph.EndpointData{Method: "GET", Path: path, Registrar: "m/api#Routes"}})
		}
		g.AddEdge(graph.Edge{From: "m/sub#Run", To: "cloud.google.com/go/pubsub#Subscription.Receive", Kind: graph.EdgeCalls})
		for _, name := range []string{"CommandContext", "Command"} {
			id := "os/exec#" + name
			g.AddNode(graph.Node{ID: id, Kind: graph.KindExternal, Data: &graph.ExternalData{Package: "os/exec", Name: name, Standard: true}})
			g.AddEdge(graph.Edge{From: "m/sub#Run", To: id, Kind: graph.EdgeCalls})
		}
		p := Architecture(input(g))
		rows := map[string]block.Block{}
		var diagram string
		for _, b := range sectionBlocks(p, "システムの外側") {
			if b.Kind == block.Row && !b.Header {
				rows[b.Cells[0]] = b
			}
			if b.Kind == block.Code {
				diagram = b.Text
			}
		}
		if ps := rows["Google Cloud（pubsub）"]; ps.Cells == nil || ps.Cells[1] != "入ってくる" {
			t.Errorf("pubsub row = %+v", ps)
		}
		// モジュールのノードがないので中央の箱は「このリポジトリ」（n3）。pubsub（n1）からの矢印だけがあり、pubsub への矢印はない
		if !strings.Contains(diagram, `n1["Google Cloud（pubsub）"]`) || !strings.Contains(diagram, `n3["このリポジトリ"]`) ||
			!strings.Contains(diagram, "n1 --> n3") || strings.Contains(diagram, "n3 --> n1") {
			t.Errorf("diagram:\n%s", diagram)
		}
		ex := rows["外部のコマンド"].Cells[2]
		if i, j := strings.Index(ex, "exec.Command`"), strings.Index(ex, "exec.CommandContext`"); i < 0 || j < 0 || i > j {
			t.Errorf("declarations are not in name order: %s", ex)
		}
		http := rows["HTTP のクライアント"].Cells[2]
		more := strings.Contains(http, "ほか")
		if more != (endpoints > contextMaxDecls) || (more && !strings.Contains(http, "ほか 1 件")) || strings.Count(http, "`GET ") != contextMaxDecls {
			t.Errorf("%d endpoints: %s", endpoints, http)
		}
	}
}
