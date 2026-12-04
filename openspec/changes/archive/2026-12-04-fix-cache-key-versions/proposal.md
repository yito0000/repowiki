# Proposal

## Why

要約のキャッシュキーに repowiki の版と Go のツールチェーンの版（パッチ版まで）が入っている。
そのため、repowiki のパッチ版を上げるか Go のパッチ版を上げるだけで、すべての要約が作り直される。
千ファイル規模のリポジトリでは数百回の呼び出しになり、利用上限の多くを使う。
GoReleaser でリリースを自動化して版の更新が増える前に、版の更新で作り直す範囲を、実際にプロンプトが変わった呼び出しの種類に絞る。

## What Changes

- 要約のキャッシュキーから repowiki の版を外す
- プロンプトのテンプレートの版を、呼び出しの種類（ファイル要約、パッケージ要約、モジュール要約、各設計書、機能別リファレンス、プロダクト概要など）ごとに持つ。
  ある種類のプロンプトを変えたときは、その種類の版だけを上げる
- 種類ごとの版の値は、その種類のプロンプトの golden のハッシュとし、一致しなければテストで失敗させる。
  repowiki の版を外しても、プロンプトの変更に気づかず古い要約を使い続けることがないようにする
- キャッシュキーに入れる Go のツールチェーンの版を、メジャーとマイナー（`go1.27`）までにする
- キャッシュが使えなくなった呼び出しの数を出すログの理由の一覧から、repowiki の版を外す
- リリースのワークフローで、go.mod の `go` 行の版（`1.27.0`）ではなく、1.27 系の最新のパッチ版でビルドする
- この変更を入れた版への更新では、キーの組み立てが変わるので、既存のキャッシュは一度だけすべて使えなくなる

## Capabilities

### New Capabilities

なし。

### Modified Capabilities

- `generation-cache`: 「キャッシュキー」の要件で、すべてのキーに含めるものから repowiki の版を外し、テンプレートの版を呼び出しの種類ごとにし、Go のツールチェーンの版をマイナー版までにする

## Non-goals

- `.evidence.json` に記録する repowiki の版と Go のツールチェーンの版は変えない（パッチ版まで記録する）
- `check` の判定（生成時と検査時の Go の版の違いの報告）は変えない
- キャッシュを CI で引き継ぐ運用（`docs/design/llm.md` の案）は作らない
- 既存のキャッシュを新しいキーへ移し替える処理は作らない。作り直しは一度だけなので、移行の仕組みは割に合わない
- ci.yml の Go の版の選び方は変えない。テストは go.mod の版で通ることを確かめる目的なので、今のままでよい

## Impact

- 新設ファイル:
  - `internal/summarize/templates.go`（呼び出しの種類ごとのテンプレートの版）
  - `internal/summarize/templates_test.go`（プロンプトの golden と版の照合）
  - `internal/summarize/testdata/prompts/` の下に、呼び出しの種類ごとのプロンプトの golden
- 更新ファイル:
  - `internal/summarize/summarize.go`（`TemplateVersion` を種類ごとの版に置き換え、`Common` のコメントを直す）
  - `internal/summarize/api.go`、`builddeploy.go`、`components.go`、`database.go`、`domain.go`、`features.go`、
    `infrastructure.go`、`overview.go`、`testdesign.go`、`usecase.go`（キーの部品を種類ごとの版に替える）
  - `internal/summarize/*_test.go`（プロンプトを golden に書き出す）
  - `cmd/repowiki/llm.go`（`Common` から repowiki の版を外し、Go の版をマイナー版までにし、ログの文言を直す）
  - `.github/workflows/release.yml`（Go の版の指定）
  - `docs/design/llm.md`（キャッシュが使えなくなる条件の説明）
  - `openspec/specs/generation-cache/spec.md`（archive のときに delta を反映する）
- golden の再生成: `internal/summarize/testdata/file_prompt.golden` と `usecase_prompt.golden` は `testdata/prompts/` に移す
- 出力と設定の形の変更: wiki のページと `.repowiki/*.yaml` は変わらない。`.repowiki/cache/` は一度だけすべて作り直しになる
- 後の proposal への引き継ぎ:
  - 見出しの言語の切り替え（別の change）でプロンプトの用語集や見出しが変わる場合は、該当する種類の版を上げる
  - `--dry-run`（別の change）が出す見積もりは、この変更後のキーで計算する
