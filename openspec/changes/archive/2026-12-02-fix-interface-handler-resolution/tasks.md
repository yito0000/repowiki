# Tasks

## 1. 実装の候補

- [x] 1.1 `internal/graph/data.go` を更新し、`handles` の辺の属性 `HandlesData`（インターフェースの ID と候補の ID）を足す。完了の判定：`go build ./...` が通る
- [x] 1.2 `internal/analyze/golang/testdata/ifacehandler/` を新設し、1.6 の各ケースの fixture を書く。完了の判定：1.6 のテストが読み込める
- [x] 1.3 `internal/analyze/golang/calls.go` の `addCalls` を更新し、メソッド値のラッパーからの辺を、インターフェースのメソッドの ID ごとの候補として集める。完了の判定：1.6 のテストが通る
- [x] 1.4 `internal/analyze/golang/analyze.go` と `internal/analyze/golang/entry/entry.go` を更新し、全モジュールの候補を合わせて渡す。完了の判定：`go build ./...` が通る
- [x] 1.5 `internal/analyze/golang/entry/http.go` を更新し、生成コードを除いた候補が一つなら実装への辺を、それ以外なら `HandlesData` を付けた辺を張る。完了の判定：1.6 のテストが通る
- [x] 1.6 `internal/analyze/golang/entry_test.go` にテストを足す。完了の判定：`go test ./internal/analyze/golang/...` が通る
  - 実装が一つなら、その実装のメソッドへの辺になる
  - 生成コードのモックも渡されていても、実装のメソッドへの辺になる
  - 生成コードのモックだけが渡されていれば、インターフェースとして候補なしになる
  - 二つの実装が渡されていれば、インターフェースへの辺に二つの候補が付く
  - 呼ばれない関数の中の登録は、インターフェースとして候補なしになる
  - CHA でも、生成コードでない実装が一つなら（値レシーバを含む）その実装への辺になる
  - 実装の中の `r.Method` の分岐でエンドポイントが分かれる
  - リポジトリの外のインターフェースのメソッドは、属性のない辺のままになる

## 2. API 仕様のページ

- [x] 2.1 `internal/designdoc/api.go` の `endpointRow` を更新し、`HandlesData` のある辺を、インターフェースの宣言へのリンクと候補の備考で書く。完了の判定：2.2 のテストが通る
- [x] 2.2 `internal/designdoc/api_test.go` にテストを足す。完了の判定：`go test ./internal/designdoc/...` が通る
  - 候補が二つの行に、`（インターフェース）` と二つの候補が載り、「外部の」が載らない
  - 候補のない行に、実装を決められなかったことだけが載る
- [x] 2.3 `internal/summarize/api_test.go` に、`HandlesData` のある辺を持つエンドポイントが `UndefinedEndpoints` に入らないテストを足す。完了の判定：`go test ./internal/summarize/...` が通る
- [x] 2.4 `docs/design/entrypoints.md` に、インターフェースのメソッドのハンドラの決め方を足す。完了の判定：目視

## 3. テストの確認

- [x] 3.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 3.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 3.3 issue 3 の再現手順のリポジトリで `generate --no-llm` を実行する。完了の判定：`POST /items` の行のハンドラの列が `handler.PostItem` になる
- [x] 3.4 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0
