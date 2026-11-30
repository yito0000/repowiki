# Proposal

## Why

使う人は機能から探し、パッケージの分け方は知らない（[生成する文書](../../../docs/design/documents.md)の「機能別リファレンス」）。
入口、設定のキー、公開 API の宣言は `add-entrypoint-config-extraction` で構造グラフに入ったが、それを機能へ束ねてページにする工程がまだない。
機能の束ねは LLM の判断が単位を決める工程なので、`add-architecture-design` で作った単位の固定の仕組みを使い、`features.yaml` に固定する。
roadmap の六番めの項目である。

## What Changes

- 入口（CLI、HTTP、gRPC）、設定のキー、公開 API の宣言を、LLM に機能へ束ねさせ、`.repowiki/features.yaml` に固定する。
  公開 API の宣言は、`main` でも `internal` 配下でもないパッケージの公開された関数と型とする。members にはパッケージの ID も書ける
- 機能ごとに `reference/<slug>.md` を作り、目的、使い方、設定項目、例、注意点の節を、根拠のあるものだけ書く。機能の一覧を `reference/index.md` に置く
- 設定項目の表のキー、型、既定値は事実から書き、意味の説明だけを LLM に書かせる
- 例の節のコードは、`Example` 関数のソース、`testdata` の設定ファイル、文書の節のコードブロックから事実として書き出す
- リリースの単位（独立したタグでリリースされるモジュール）ごとにリファレンスを分け、分けたことを `pages.yaml` に記録する
- 機能、コンポーネントの表示名を用語集として、機能別リファレンスと設計書のプロンプトに渡す
- `check` に、入口、設定のキー、公開 API の宣言のうちどのページの根拠にもなっていないものの報告を足す

## Non-goals

- `Example` 関数やテストの実行。例のコードは書かれたまま載せる
- 機能をまたぐチュートリアルや、使い方の手順書の生成
- 公開 API の宣言の一覧そのもの（パッケージのページと pkg.go.dev が担う）の作り直し
- 外部の仕様書（OpenAPI など）との突き合わせ（`add-api-spec-doc` で扱う）
- 機能の束ねの結果を LLM に後から自動で組み替えさせること。組み替えは `features.yaml` を人が書き換えて行う

## Capabilities

### New Capabilities

- `feature-reference`: 機能別リファレンスの機能の束ね方、ページの節と中身、リファレンスの分け方を扱う

### Modified Capabilities

- `evidence-check`: どのページにも載っていない入口、設定のキー、公開 API の宣言の報告を足す（`add-check-command` で導入）
- `generation-cache`: 機能の束ね、機能別リファレンス、用語集のキャッシュキーを足す（`add-llm-summaries` で導入）

## Impact

- 新設ファイル:
  - `internal/reference/targets.go`（束ねる対象の集め方）、`internal/reference/release.go`（リリースの単位の判定）
  - `internal/reference/pages.go`（機能のページ、`reference/index.md`、未分類のページ）と各 `_test.go`、`internal/reference/testdata/`
  - `internal/summarize/features.go`（機能の束ねと機能のページの呼び出し）、`internal/summarize/glossary.go`（用語集）
- 更新ファイル:
  - `cmd/repowiki/llm.go`（`features.yaml` の読み書き、束ね、ページの呼び出し）、`cmd/repowiki/main.go`（`--frozen` で `features.yaml` を書き換えない）
  - `internal/registry/registry.go`（members のパッケージの ID を公開 API の宣言へ展開する関数）
  - `internal/render/summaries.go`（`pages.yaml` に `split_reference` を足す）、`internal/render/site.go`（`reference/` のページを足す）
  - `internal/summarize/prompt.go`（用語集をプロンプトに入れる）、`internal/summarize/components.go`（コンポーネントの説明にも用語集を渡す）
  - `internal/verify/verify.go`（載っていないノードの報告）、`cmd/repowiki/check.go`（報告の表示と終了コード）
  - `README.md`（構成の一覧、`features.yaml` の説明、出力されるページ、`check` の報告の種類）
- golden の再生成:
  - `internal/render/testdata/golden_llm`（`reference/` のページの追加）
  - `internal/summarize/testdata/`（用語集を含むプロンプトのテンプレート）
  - `internal/verify/testdata/report.txt`、`internal/verify/testdata/report.json`（報告の種類の追加）
- 出力・設定の形の変更:
  - wiki に `reference/index.md`、`reference/<slug>.md`、分けた場合の `reference/<モジュールパス>/`、`--frozen` の下の `reference/unsorted.md` が増える
  - `.repowiki/features.yaml` を新たに書き出す。`.repowiki/pages.yaml` に `split_reference`（分けたかどうか）が増える
- 後続 proposal への引き継ぎ:
  - 用語集は、後続の設計書（API 仕様、ユースケース、ドメインモデル）のプロンプトにも渡す差し替え点として残す
  - リリースの単位の判定は `add-product-overview` がリファレンスへの入口を作るときに使う
  - 載っていないノードの報告の `excluded` の扱いは、`domain.yaml` でも同じにする
- 前提：`add-entrypoint-config-extraction`、`add-architecture-design`（実装済み）、`add-build-and-release-docs`（タグと文書の節）
