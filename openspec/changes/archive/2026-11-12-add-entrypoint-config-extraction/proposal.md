# Proposal

## Why

機能別リファレンスと API 仕様は、入口（CLI、HTTP、gRPC）と設定のキーを根拠にする（[生成する文書](../../../docs/design/documents.md)）。
これらは型情報や構文木がないと取り出せないので、解析の段階でノードとしてグラフに入れておく必要がある（[処理の流れと構成要素](../../../docs/design/pipeline.md)）。
roadmap の二番めの項目にあたり、このリポジトリ自身の CLI のフラグで確かめられる。

## What Changes

- `internal/analyze/golang/entry` を新設し、入口と設定のキーを型情報で検出してノードにする
- HTTP：`net/http` の登録（Go 1.22 のパターンを含む）と、`http.Handler` か `func(http.ResponseWriter, *http.Request)` を受け取る登録メソッドを検出する。ルータごとの差（メソッド名と HTTP メソッドの対応、前置きを作るメソッド）は定義表に閉じ込め、chi と gorilla/mux を最初に載せる
- HTTP：ハンドラの中の `r.Method` の分岐を一段だけ辿り、エンドポイントをメソッドごとに分ける
- HTTP：直接 import した外部パッケージの `init` による `DefaultServeMux` への登録と、`net/http/pprof`、`expvar` の推移的な import を検出し、公開されるかを判定する
- CLI：`flag` と cobra のコマンドとフラグを検出する
- gRPC：生成コードの `RegisterXxxServer` の呼び出しを検出する
- 設定：struct タグ（`yaml`、`json`、`env`、envconfig、caarlos0/env）、`os.Getenv`、viper の定数のキーを検出し、定数でないキーは数を数える
- 外部パッケージ：リポジトリのコードが参照している外部の宣言だけをノードにし、doc コメントと版（`go.mod` のバージョン、標準ライブラリは Go の版）を持たせる

gin と echo、urfave/cli は、この change の対象外とする。

## Capabilities

### New Capabilities

- `entrypoint-extraction`: CLI、HTTP、gRPC の入口を検出し、構造グラフに入れる
- `config-key-extraction`: 設定のキーを検出し、構造グラフに入れる
- `external-packages`: リポジトリが参照する外部パッケージの宣言をノードにし、doc コメントと版を持たせる

### Modified Capabilities

なし

## Impact

- 新規パッケージ：`internal/analyze/golang/entry`
- `internal/graph`：入口、設定のキー、外部の宣言のノードの種類と属性、エンドポイントからハンドラへの辺、設定のキーの読み取り元の辺を足す
- 実行時間：参照している外部パッケージのソースを別に構文解析する分だけ増える
- 前提：`add-go-structure-graph`。ハンドラの分岐を辿るのに `add-architecture-design` の呼び出しグラフは使わない
