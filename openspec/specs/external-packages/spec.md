# external-packages Specification

## Purpose
リポジトリのコードが参照する外部パッケージの宣言を、要約しないノードとして構造グラフに入れる。
外部の処理に任せた機能の説明と注意点を、その宣言の doc コメントを根拠に書けるようにする。

## Requirements

### Requirement: 参照している外部の宣言だけをノードにする

リポジトリの外のパッケージ（標準ライブラリ、`golang.org/x`、サードパーティ）の宣言のうち、リポジトリのコードが参照しているものだけを、外部の属性を持つノードにしなければならない（SHALL）。
ID は Go の宣言と同じ形式（`<インポートパス>#<宣言名>`）としなければならない（SHALL）。

#### Scenario: ReverseProxy を使う

- **WHEN** リポジトリのコードが `httputil.NewSingleHostReverseProxy` を呼ぶ
- **THEN** `net/http/httputil#NewSingleHostReverseProxy` のノードが外部の属性を持って入り、`httputil` のほかの宣言のノードは入らない

### Requirement: 外部の宣言の doc コメント

外部の宣言のノードには、その宣言の doc コメントを属性として持たせなければならない（SHALL）。
doc コメントは、モジュールキャッシュか `vendor/` にある外部パッケージのソースから取り出さなければならない（SHALL）。

#### Scenario: FileServer の doc コメント

- **WHEN** リポジトリのコードが `http.FileServer` を呼ぶ
- **THEN** `net/http#FileServer` のノードは、`/index.html` で終わるリクエストのリダイレクトに触れた doc コメントを属性に持つ

### Requirement: 外部の宣言の版

外部の宣言のノードの内容ハッシュは、`go.mod` に書かれたそのモジュールのバージョンから計算しなければならない（SHALL）。
標準ライブラリの宣言は、Go のツールチェーンの版から計算しなければならない（SHALL）。

#### Scenario: 依存のバージョンを上げる

- **WHEN** `go.mod` の `github.com/go-chi/chi/v5` のバージョンを上げる
- **THEN** chi の宣言のノードの内容ハッシュが変わり、標準ライブラリの宣言のノードの内容ハッシュは変わらない

### Requirement: 外部の宣言は要約しない

外部の宣言のノードを、ファイル要約、パッケージ要約、モジュール要約の対象にしてはならない（MUST NOT）。
外部の宣言へのリンクは、pkg.go.dev のページへのリンクとしなければならない（SHALL）。

#### Scenario: 外部のハンドラを登録する

- **WHEN** リポジトリのコードが `promhttp.Handler()` を登録する
- **THEN** `promhttp` のパッケージの要約は作られず、ページ上の `promhttp.Handler` へのリンクは pkg.go.dev を指す
