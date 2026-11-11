# Tasks

## 1. グラフの拡張

- [x] 1.1 `internal/graph` にエンドポイント、CLI のコマンドとフラグ、gRPC のサービス、設定のキー、外部の宣言のノードの種類と属性、エンドポイントからハンドラへの辺と設定の読み取りの辺を足し、直列化のテストを書く

## 2. HTTP の入口

- [x] 2.1 `net/http` の登録と Go 1.22 のパターンの分解を実装し、`testdata` で ID と辺を確かめる
- [x] 2.2 ハンドラ型と文字列定数の引数による登録の検出と、chi と gorilla/mux の定義表を実装し、`r.Get` の Scenario をテストにする
- [x] 2.3 前置きの追跡（関数内、戻り値の一段）と「前置きを特定できない」属性を実装し、二つの Scenario をテストにする
- [x] 2.4 ハンドラ内の `r.Method` の分岐の取り出しとメソッドごとのノードへの分割を実装し、`switch` と `if` の両方のテストを書く
- [x] 2.5 直接 import した外部パッケージの `init` の登録と、`net/http/pprof` と `expvar` の推移的な import の確認を実装し、テストで確かめる
- [x] 2.6 `DefaultServeMux` の公開の判定を実装し、三つの判定のそれぞれを `testdata` で確かめる
- [x] 2.7 同じ関数が別々の `ServeMux` に同じパスを登録した場合の警告とまとめを実装し、テストで確かめる

## 3. CLI と gRPC の入口

- [x] 3.1 `flag` のフラグ定義の検出を実装し、`testdata` で確かめる
- [x] 3.2 cobra のコマンドの木とフラグの検出を実装し、サブコマンドの Scenario をテストにする
- [x] 3.3 `Register<サービス名>Server` の検出を実装し、`testdata` の生成コードで確かめる

## 4. 設定のキー

- [x] 4.1 struct タグからの設定のキーの検出（入れ子、型、既定値）を実装し、テストで確かめる
- [x] 4.2 `os.Getenv` と `os.LookupEnv`、viper の定数のキー、定数でないキーの数の検出を実装し、各 Scenario をテストにする

## 5. 外部パッケージ

- [x] 5.1 参照している外部の宣言の集合を作ってノードにし、doc コメントを取り出す処理を実装し、`http.FileServer` の doc コメントが入るテストを書く
- [x] 5.2 外部の宣言の内容ハッシュ（モジュールのバージョン、標準ライブラリは Go の版）を実装し、テストで確かめる

## 6. 結合の確認

- [x] 6.1 このリポジトリ自身を解析し、`generate` と `check` のフラグがすべてノードとして入ることを確かめる
- [x] 6.2 chi を使う公開リポジトリを一つ選び、ビルドタグ `entryprobe` のテスト（`internal/analyze/golang/endpoints_probe_test.go`）でエンドポイントの一覧を書き出す。完了の判定：一覧の TSV ができる
- [x] 6.3 6.2 のリポジトリのルータの登録を読み、エンドポイントの一覧を手で作る。完了の判定：手で作った一覧ができる
- [x] 6.4 6.2 と 6.3 の一覧を比べ、取りこぼしと誤検出の原因を design.md に記録する。完了の判定：design.md に記録がある
- [x] 6.5 `internal/analyze/golang/entry/entry.go` と `internal/analyze/golang/entry/http.go` を更新し、`Mount` した関数自体が別の関数で `Mount` されている（二段の）場合に、前置きをつないだうえで「前置きを特定できない」属性を付ける（6.4 で、go-base の `/admin` → `/accounts` が属性のない `/accounts/…` になったため）。テストのケースを `internal/analyze/golang/entry_test.go` と `internal/analyze/golang/testdata/entry/api/chi.go` に足す
  - 一段の関数の中で `Mount` したルータのエンドポイントは、前置きが決まる
  - その関数の中でさらに `Mount` したルータのエンドポイントは、前置きをつないだパスで、前置きを特定できない属性を持つ
  完了の判定：`go test ./internal/analyze/golang/...` が通る

## 7. テストの確認

- [x] 7.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 7.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 7.3 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0 で、ページが書き出される
