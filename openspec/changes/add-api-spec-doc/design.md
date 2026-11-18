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

## Risks / Trade-offs

- [パスの書き方の違い（末尾の `/`、`{id}` と `:id`）で結び付きが外れる] → パラメータの名前と書き方の違いを正規化して比べ、3.1 で食い違いを数える
- [外部のハンドラ（ReverseProxy など）の振る舞いを LLM が推測で書く] → 外部のハンドラはプロンプトに渡さず、リポジトリ側の使い方だけを事実として載せる
- [import による登録の公開の判定が `unknown` に偏る] → `unknown` も載せたうえで、判定できなかったことを行に書く
