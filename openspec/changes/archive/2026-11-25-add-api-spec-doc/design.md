# Design

## Context

判断は [生成する文書](../../../docs/design/documents.md) の「API 仕様」と、[入口と設定の抽出](../../../docs/design/entrypoints.md) にある。
エンドポイントのノードは、import による登録の登録元（`Source`）と公開の判定（`exposed`、`not-exposed`、`unknown`）を既に持つ。

## Goals / Non-Goals

**Goals:**

- エンドポイントの一覧を事実として書き、入出力は定義ファイルがあれば事実、なければ判断として分けて書く
- import による登録のエンドポイントを見落とさないようにする

**Non-Goals:**

- proposal の Non-goals のとおり

## Decisions

### OpenAPI は既存の YAML の依存で読む

**選択肢:**

- (a) `github.com/getkin/kin-openapi` — Pros: 検証と `$ref` の解決がそろう / Cons: 依存が大きく、外部の `$ref` を取りに行く設定を避ける手間がある
- (b) `gopkg.in/yaml.v3` で必要なキーだけを読む ← 採用 — Pros: 依存が増えない。JSON も YAML として読める / Cons: 定義の誤りを検証しない

**採用: (b)**。理由: 必要なのはパス、メソッド、スキーマの参照の名前、説明だけで、定義の検証は repowiki の役割ではないため。

### `.proto` は `github.com/emicklei/proto` で読む

**選択肢:**

- (a) `protoc` を呼ぶ — Pros: 正確 / Cons: 外部コマンドが要る
- (b) `github.com/bufbuild/protocompile` — Pros: 型の解決まで行う / Cons: import の解決に依存の `.proto` が要る
- (c) `github.com/emicklei/proto` ← 採用 — Pros: 純粋な Go で依存が小さく、構文だけを読める / Cons: 型の解決はしない

**採用: (c)**。理由: サービス、メソッド、メッセージの名前だけを使い、解析対象の依存をダウンロードしない方針に合うため。

### パッケージを `internal/analyze/apidef` に置く

`internal/analyze/golang/entry` に足す案も検討したが、定義ファイルは Go のコードではなく、解析器の並び（`internal/analyze/<対象>`）に揃える。

### 呼び出し回数・費用・キャッシュキー

- 入出力の説明は、定義ファイルと結ばれていないエンドポイントについてだけ書かせる。パッケージごとに一回まとめて呼ぶ
- モデルは `page` の段階を使う。入力はハンドラのソースで、エンドポイントの多いパッケージでは 20 ごとに分ける
- キャッシュキーは、共通の部品に、エンドポイントのノードとハンドラの関数の内容ハッシュを加えて作る
- 定義ファイルと結ばれたエンドポイントは LLM に渡さないので、OpenAPI を整えたリポジトリほど呼び出しが減る
- 利用上限で止まったときは、残りの呼び出しの数に説明の分を足して出す
- `--no-llm` では、結ばれていないエンドポイントの入出力の列を空にする

### 実装で決めたこと

- 外部のハンドラの行には、ハンドラの宣言へのリンク（pkg.go.dev）を載せ、入出力の列を空にして LLM にも渡さない。
  転送先の URL は、エンドポイントのノードもハンドラの辺も持たない値で、構造グラフから事実として取り出せないので載せない。spec の ReverseProxy のシナリオをこれに合わせた
- RFC への言及は、外部のハンドラの doc コメントにある `RFC <番号>` を rfc-editor.org の URL にする
- 定義にだけあって、コードの入口と結ばれなかったオペレーションとメソッドは「API 定義にだけあるもの」の節に並べる。3.1 で食い違いを数えるときの手がかりにする
- メソッドが ANY のエンドポイント（メソッドで分岐しないハンドラ）は、どのメソッドのオペレーションとも結ぶ
- 解析のテストは `internal/analyze/apidef/apidef_test.go` の一つのファイルにまとめた（OpenAPI、`.proto`、結び付きが同じ testdata を使うため）

## Risks / Trade-offs

- [パスの書き方の違い（末尾の `/`、`{id}` と `:id`）で結び付きが外れる] → パラメータの名前と書き方の違いを正規化して比べ、3.1 で食い違いを数える
- [外部のハンドラ（ReverseProxy など）の振る舞いを LLM が推測で書く] → 外部のハンドラはプロンプトに渡さず、リポジトリ側の使い方だけを事実として載せる
- [import による登録の公開の判定が `unknown` に偏る] → `unknown` も載せたうえで、判定できなかったことを行に書く

## 公開リポジトリでの食い違い（3.1、2026-11-25）

OpenAPI 定義を持つ二つの公開リポジトリで `generate --no-llm` を実行し、定義とコードの片方にしかないものを数えた。

| リポジトリ（コミット） | 定義 | コードの入口 | 定義にだけあるもの | コードにだけあるもの |
| --- | --- | --- | --- | --- |
| usememos/memos（c10ef18） | `proto/gen/openapi.yaml` の 94 オペレーション、`proto/api/*.proto` の 94 メソッド | HTTP 10、gRPC のサービス 8 | オペレーション 94（修正前はメソッドの 94 も） | HTTP 10 |
| knadh/listmonk（e735e0b） | `docs/swagger/collections.yaml` の 72 オペレーション | 0（`design/api.md` を作らない） | 72（ページに出ない） | 0 |

主な原因は三つである。

- memos は grpc-gateway の `Register<サービス名>HandlerServer(ctx, mux, server)` だけでサービスを登録している。
  gRPC の登録の検出が名前を `Register(\w+)Server` で読んでいたので、サービス名が `MemoServiceHandler` になり、
  `.proto` の `MemoService` と結び付かなかった。あわせて、実装を第 2 引数（gateway の mux）から読んでいた。
  `Handler` を外して第 3 引数を実装に読むように直し（`internal/analyze/golang/entry/cli.go`）、94 メソッドすべてが結ばれた
- memos の 94 オペレーションは、`.proto` の `google.api.http` から生成された OpenAPI 定義である。
  HTTP のパスは grpc-gateway が実行時に組むので、コードの入口としては検出されない。対応付けは Non-goals に挙げたとおり別の change で扱う。
  コードにだけある HTTP の 10（`/healthz`、`/file/...`、フロントエンドの配信など）は、定義に載っていない本当の食い違いである
- listmonk は echo（`labstack/echo/v5`）のルータで約 190 の登録（`cmd/` の `g.GET(` などの数）をしているが、ルータの定義表は chi と gorilla/mux だけなので、入口が一つも検出されない。
  コードの入口がないと `design/api.md` を作らないので、OpenAPI の 72 オペレーションもどのページにも出ない

後続への引き継ぎは二つある。echo と gin をルータの定義表に足すことと、コードの入口がなく定義だけがある場合に、定義だけの `design/api.md` を出すかを決めることである。
`check` に食い違いを報告させるかは、上の数のうちルータの対応不足による分が大きいので、ルータを足してから測り直して決める。
