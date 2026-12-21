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

// contextGraph は、HTTP のエンドポイント、CLI のコマンドを持たない main、データベースと Kafka と NATS への呼び出しを持つグラフを返す。
func contextGraph() *graph.Graph {
	g := pkgGraph("cmd/app", "cmd/worker", "api", "store", "queue")
	g.AddNode(graph.Node{ID: "m", Kind: graph.KindModule, Data: &graph.ModuleData{Path: "example.com/shop"}})
	fn := func(pkg, name string) string {
		id := "m/" + pkg + "#" + name
		g.AddNode(graph.Node{ID: id, Kind: graph.KindFunction, Name: name, Data: &graph.DeclData{Package: "m/" + pkg}})
		return id
	}
	for _, d := range []string{"cmd/app", "cmd/worker"} {
		n, _ := g.Node("m/" + d)
		n.Data.(*graph.PackageData).Name = "main"
	}
	appMain, workerMain := fn("cmd/app", "main"), fn("cmd/worker", "main")
	routes, find, consume, notify := fn("api", "Routes"), fn("store", "Find"), fn("queue", "Consume"), fn("queue", "Notify")
	g.AddEdge(graph.Edge{From: appMain, To: routes, Kind: graph.EdgeCalls})
	g.AddEdge(graph.Edge{From: workerMain, To: consume, Kind: graph.EdgeCalls})
	g.AddNode(graph.Node{ID: "endpoint:GET /items", Kind: graph.KindEndpoint, Data: &graph.EndpointData{Method: "GET", Path: "/items", Registrar: routes}})
	g.AddNode(graph.Node{ID: "database/sql#DB.QueryContext", Kind: graph.KindExternal, Data: &graph.ExternalData{Package: "database/sql", Name: "DB.QueryContext", Standard: true}})
	g.AddEdge(graph.Edge{From: find, To: "database/sql#DB.QueryContext", Kind: graph.EdgeCalls})
	// sarama の送る側はインターフェース越しに非公開の型のメソッドが呼ばれるので、呼ばれる側のノードはない
	g.AddEdge(graph.Edge{From: notify, To: "github.com/IBM/sarama#syncProducer.SendMessage", Kind: graph.EdgeCalls, Data: graph.CallsData{Candidate: true}})
	g.AddNode(graph.Node{ID: "github.com/segmentio/kafka-go#Reader.ReadMessage", Kind: graph.KindExternal, Data: &graph.ExternalData{Package: "github.com/segmentio/kafka-go", Name: "Reader.ReadMessage"}})
	g.AddEdge(graph.Edge{From: consume, To: "github.com/segmentio/kafka-go#Reader.ReadMessage", Kind: graph.EdgeCalls})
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
	want := "flowchart LR\n" +
		`  n0["データベース"]` + "\n" +
		`  n1["HTTP のクライアント"]` + "\n" +
		`  n2["Kafka"]` + "\n" +
		`  n3["NATS"]` + "\n" +
		`  n4["コマンドを実行する人"]` + "\n" +
		`  n5["shop"]` + "\n" +
		"  n1 --> n5\n" +
		"  n2 --> n5\n" +
		"  n4 --> n5\n" +
		"  n5 --> n0\n" +
		"  n5 --> n2\n" +
		"  n5 --> n3\n"
	if diagram != want {
		t.Errorf("diagram:\n%s\nwant:\n%s", diagram, want)
	}

	// 入ってくる相手を先に、呼び出す相手を key の順に並べる
	var order []string
	for _, b := range blocks {
		if b.Kind == block.Row && !b.Header {
			order = append(order, b.Cells[0])
		}
	}
	if got := strings.Join(order, ","); got != "HTTP のクライアント,コマンドを実行する人,データベース,Kafka,NATS" {
		t.Errorf("rows = %s", got)
	}

	// cmd/app の main はエンドポイントの登録に届くので、コマンドの入口に数えない
	op := rows["コマンドを実行する人"]
	if op.Cells[2] != "`worker.main`" || !slices.Contains(op.Evidence, "m/cmd/worker#main") || slices.Contains(op.Evidence, "m/cmd/app#main") {
		t.Errorf("operator row = %+v", op)
	}
	http := rows["HTTP のクライアント"]
	if http.Cells[1] != "入ってくる" || !strings.Contains(http.Cells[2], "`GET /items`（[API 仕様](design/api.md)）") || !strings.Contains(http.Cells[3], "m/api") {
		t.Errorf("http row = %+v", http)
	}
	kafka := rows["Kafka"]
	if kafka.Cells[1] != "入ってくる、呼び出す" || !strings.Contains(kafka.Cells[3], "m/queue") {
		t.Errorf("kafka row = %+v", kafka)
	}
	// ノードのある宣言は pkg.go.dev にリンクして根拠にし、ノードのない宣言は呼び出した関数を根拠にする
	if !strings.Contains(kafka.Cells[2], "[`kafka-go.Reader.ReadMessage`](https://pkg.go.dev/github.com/segmentio/kafka-go#Reader.ReadMessage)") ||
		!strings.Contains(kafka.Cells[2], "`sarama.syncProducer.SendMessage`") ||
		!slices.Contains(kafka.Evidence, "github.com/segmentio/kafka-go#Reader.ReadMessage") ||
		!slices.Contains(kafka.Evidence, "m/queue#Notify") {
		t.Errorf("kafka row = %+v", kafka)
	}
	db := rows["データベース"]
	if db.Cells[1] != "呼び出す" || !slices.Contains(db.Evidence, "database/sql#DB.QueryContext") || !strings.Contains(db.Cells[3], "m/store") || strings.Contains(db.Cells[3], "m/api") {
		t.Errorf("database row = %+v", db)
	}
	for _, b := range blocks {
		for _, id := range b.Evidence {
			if strings.HasPrefix(id, "github.com/IBM/sarama") || strings.HasPrefix(id, "strings#") {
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
