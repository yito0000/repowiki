# Proposal

## Why

mockgen が生成した `http.Handler` のモックが、パス `ServeHTTP` のエンドポイントとして `design/api.md` と `design/usecases.md` に載る
（[issue 2](https://github.com/yito0000/repowiki/issues/2)）。
ハンドラ型の引数と文字列定数を受け取るメソッド呼び出しを、文字列の中身を見ずに登録とみなしているためである。

## What Changes

- 定義表にないルータのメソッド呼び出しは、文字列定数の引数にパスの形（`/` を含む）のものがある場合に限り、登録として扱う
- パスより前に HTTP のメソッド名の文字列定数があれば（`Handler("GET", "/x", h)`）、そのメソッドのエンドポイントにする。
  これまではメソッド名がパスとして載っていた

## Non-goals

- 生成コードの登録をすべて外すこと。ルータへの登録を生成するツールの出力には、本物のエンドポイントがある
- 定義表に新しいルータ（echo、gin、httprouter など）を足すこと
- `net/http` と、定義表にあるルータの登録の判定を変えること

## Capabilities

### New Capabilities

なし。

### Modified Capabilities

- `entrypoint-extraction`: 「ハンドラを受け取る登録メソッド」に、パスの形の条件とメソッド名の引数の扱いを足す

## Impact

- 新設ファイル:
  - `internal/analyze/golang/testdata/entry/api/mock.go`（モックと、定義表にないルータの fixture）
- 更新ファイル:
  - `internal/analyze/golang/entry/http.go`（`registration`）
  - `internal/analyze/golang/entry_test.go`
  - `docs/design/entrypoints.md`（登録メソッドの判定の説明）
- golden の再生成: なし
- 出力・設定の形の変更: モックの呼び出しから作られていたエンドポイントと、そのユースケースの節がなくなる。設定項目は変わらない
- 後続 proposal への引き継ぎ: `fix-gorilla-route-registration` が同じ関数を変える。この change を先に実装する
