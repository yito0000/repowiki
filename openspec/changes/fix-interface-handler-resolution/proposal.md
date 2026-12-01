# Proposal

## Why

インターフェース型の値のメソッド（`h.PostItem`）をハンドラに登録すると、インターフェースも実装も同じリポジトリにあるのに、`design/api.md` に「外部の」ハンドラと書かれる
（[issue 3](https://github.com/yito0000/repowiki/issues/3)）。
事実と合わないうえ、入出力の説明とユースケースの対象からも外れる。

## What Changes

- リポジトリのインターフェースのメソッドを渡した登録は、呼び出しグラフで実装を調べ、生成コードを除いて一つに決まれば、その実装をハンドラにする
- 一つに決まらなければ、ハンドラの列にインターフェースのメソッドであることを書き、候補の実装を備考に並べる
- 「外部のハンドラの振る舞いは書かない」の備考は、リポジトリの外のハンドラにだけ付ける

## Non-goals

- 登録の行ごとに実装を区別すること。同じインターフェースのメソッドを渡した登録には、同じ候補を使う
- 実装が一つに決まらない登録の入出力とユースケースを書くこと
- インターフェース型の値そのもの（`mux.Handle("/x", h)`）の実装を調べること
- リポジトリの外で宣言されたインターフェースのメソッド（`http.Handler` の `ServeHTTP` など）の実装を調べること
- メソッド式（`api.Handler.PostItem`）を渡した登録

## Capabilities

### New Capabilities

なし。

### Modified Capabilities

- `entrypoint-extraction`: インターフェースのメソッドのハンドラから実装を決める要件を足す
- `api-spec-doc`: 実装が決まらないハンドラの載せ方を足す

## Impact

- 新設ファイル:
  - `internal/analyze/golang/testdata/ifacehandler/`（インターフェース、実装、生成コードのモック、登録）
- 更新ファイル:
  - `internal/analyze/golang/calls.go`（`addCalls` でメソッド値の候補を集める）
  - `internal/analyze/golang/analyze.go`（候補を `entry.Input` に渡す）
  - `internal/analyze/golang/entry/entry.go`、`internal/analyze/golang/entry/http.go`（候補の受け取り、ハンドラの決定、辺の属性）
  - `internal/graph/data.go`（`handles` の辺の属性 `HandlesData`）
  - `internal/designdoc/api.go`（ハンドラの列と備考）
  - `internal/analyze/golang/entry_test.go`、`internal/designdoc/api_test.go`、`internal/summarize/api_test.go`
  - `docs/design/entrypoints.md`（ハンドラの決め方）
- golden の再生成: なし（`internal/designdoc/testdata/api.md` は変えず、個別のケースで確かめる）
- 出力・設定の形の変更: `design/api.md` の該当する行の文言が変わる。実装が決まった行は、入出力の説明とユースケースの対象になる。設定項目は変わらない
- 後続 proposal への引き継ぎ: 登録の行ごとに実装を区別する解析は、候補が複数になる実例を集めてから別の change で決める
