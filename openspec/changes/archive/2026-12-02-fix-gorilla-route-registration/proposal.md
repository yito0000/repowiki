# Proposal

## Why

gorilla/mux の `PathPrefix(...).Handler(h)` で登録したエンドポイントが、`design/api.md` にも `design/usecases.md` にも載らない
（[issue 1](https://github.com/yito0000/repowiki/issues/1)）。
静的ファイルの配信やリバースプロキシをこの形で登録するリポジトリでは、主要な入口が抜け落ちる。

## What Changes

- `Route` に続けて書く登録（`PathPrefix(p).Handler(h)`、`Methods(m).Path(p).HandlerFunc(f)` など）を検出する
- `Subrouter` の前置きとメソッドを、多段のものも含めて一つの関数の中で合成する
- 前置きで登録したエンドポイントのパスは、末尾に `*` を付けて表す（`/static/*`）
- `HandleFunc(...).Name(...).Methods(...)` のように、間に別のメソッドを挟んだ `Methods` も読む

## Non-goals

- `Host`、`Queries`、`Headers`、`Schemes`、`MatcherFunc` の条件を構造グラフに入れること。これらの条件は読み飛ばす
- 構造体のフィールドや引数で別の関数に渡した `Router` の前置きを追うこと
- `Handler` の後ろに `Path` や `PathPrefix` を書く形（`NewRoute().Handler(h).Path("/x")`）
- `NotFoundHandler` と `MethodNotAllowedHandler`
- `http.StripPrefix` などのラッパーの中のハンドラを取り出すこと

## Capabilities

### New Capabilities

なし。

### Modified Capabilities

- `entrypoint-extraction`: gorilla/mux の `Route` の登録と、`Subrouter` の合成と、前置きの表記を足す

## Impact

- 新設ファイル: なし
- 更新ファイル:
  - `internal/analyze/golang/entry/http.go`（`RouterDef`、`prefix`、`walk`、`bind`、`prefixOf`、`registration`）
  - `internal/analyze/golang/testdata/stubs/mux/mux.go`、`internal/analyze/golang/testdata/entry/api/gorilla.go`
  - `internal/analyze/golang/entry_test.go`
  - `docs/design/entrypoints.md`（前置きの表記）
- golden の再生成: なし
- 出力・設定の形の変更: gorilla/mux を使うリポジトリの wiki でエンドポイントとユースケースが増える。設定項目は変わらない
- 後続 proposal への引き継ぎ: `Host` などの条件の表示は、必要になった時点で別の change にする
- 前提：`fix-mock-endpoint-detection` を先に実装する（同じ関数を変えるため）
