# Proposal

## Why

repowiki は、他人が書いたリポジトリを解析し、その内容を LLM に渡して、wiki と閲覧用の HTML を書き出す。
解析対象のリポジトリと LLM の応答は信頼できない入力だが、二つの経路でその前提が守られていない。

- 本文中の `[x](javascript:...)` が、HTML でそのままリンクになる。リポジトリの文書や LLM の応答にこの書き方が入ると、公開した HTML を開いた人のブラウザでスクリプトが動く
- docs、SQL、IaC、CI などの解析が、シンボリックリンクを辿ってリポジトリの外のファイルを読む。
  `docs/x.md` が `~/.aws/credentials` を指すリポジトリを生成すると、その中身が LLM のプロンプトと wiki に入る

あわせて、リリースのワークフローのサプライチェーンの守りが弱い。
action をタグで参照しているので、タグを付け替えられると `contents: write` のトークンで動く処理を差し替えられる。
依存の脆弱性の検査も、手作業でしか行っていない。
シークレットの検査は手元の pre-commit フックだけで、フックを入れていない環境からのコミットは検査されない。
依存の脆弱性はコードを変えなくても後から見つかるので、変更のたびの検査に加えて、定期的な検査も要る。

## What Changes

- 閲覧用の HTML では、`http`、`https`、`mailto` 以外のスキームを持つリンクを、リンクにせず文字として出す
- 解析と要約の入力にするファイルのうち、実体がリポジトリの外にあるもの（外を指すシンボリックリンク）は読まず、パスを示して警告する。
  リポジトリの中を指すシンボリックリンクは今までどおり読む
- ワークフローの action を、今の major 版の最新のコミット SHA で固定し、版をコメントで残す。goreleaser 本体の版も固定する
- `.github/dependabot.yml` を足し、`github-actions` と `gomod` の更新を週に一度提案させる
- release.yml の `actions/checkout` に `persist-credentials: false` を付ける
- ci.yml に `govulncheck` の検査を足す。`govulncheck` は gitleaks と同じく `go tool` で版を固定する
- ci.yml に gitleaks の検査を足し、push と PR のたびに、そのコミットの差分を `.gitleaks.toml` で検査する
- ci.yml に週に一度の `schedule` を足し、コードの変更がなくても `govulncheck` を走らせる
- `.github/workflows/codeql.yml` を足し、push、PR、週に一度の CodeQL の静的解析（Go と GitHub Actions）を走らせる
- release.yml で、Release のアーカイブに build provenance の attestation を付ける

## Capabilities

### New Capabilities

- `repository-input`: 解析対象のリポジトリから読むファイルの範囲（リポジトリの外の実体を読まないこと）

### Modified Capabilities

- `html-viewer`: リンクに書き換える宛先から、安全でないスキームを除く要件を足す

## Non-goals

- Go のソースファイルの読み込み（`go/packages` によるもの）の扱いは変えない。Go のツールチェーンと同じ挙動にする。
  ただし、要約のプロンプトのために repowiki が自分で読むファイルの本文には、この変更の制限を適用する
- Markdown の wiki 自体（`--out` のページ）のリンクは変えない。GitHub などの Markdown の表示側で無害化されるうえ、Markdown の本文を書き換えると `check` の照合にも影響する
- action の major 版を上げること（checkout v7 など）。固定した後に Dependabot の提案として個別に検討する
- Release のアーカイブへの署名（cosign など）。attestation で出どころは確かめられるので、署名の鍵の管理は持ち込まない
- `--with-coverage` でテストを実行するときの隔離。README のとおり、信頼できるリポジトリにだけ使う

## Impact

- 新設ファイル:
  - `internal/repofs/repofs.go`（リポジトリの中の実体だけを読む `ReadFile`）
  - `internal/repofs/repofs_test.go`
  - `.github/dependabot.yml`
  - `.github/workflows/codeql.yml`
- 更新ファイル:
  - `internal/htmlview/htmlview.go`（`Link` でスキームを判定し、許すスキーム以外は空を返す）
  - `internal/htmlview/inline.go`（リンクの宛先が空ならリンクにせず文字として出す）
  - `internal/htmlview/htmlview_test.go`（テスト）
  - `internal/analyze/docs/docs.go`、`internal/analyze/sql/migrate.go`、`internal/analyze/infra/infra.go`、`internal/analyze/infra/terraform.go`、
    `internal/analyze/ci/ci.go`、`internal/analyze/ci/build.go`、`internal/analyze/apidef/openapi.go`、`internal/reference/pages.go`、
    `internal/summarize/summarize.go`、`internal/analyze/golang/tests/table.go`（`os.ReadFile` を `repofs.ReadFile` に替える）
  - `.github/workflows/ci.yml`、`.github/workflows/release.yml`（SHA での固定、`persist-credentials`、`govulncheck`、attestation）
  - `go.mod`、`go.sum`（`govulncheck` の `tool` 行）
  - `README.md`（開発の節に `govulncheck`、既知の制限にシンボリックリンクの扱い、Releases の検証方法）
- golden の再生成: `internal/htmlview` の golden に `javascript:` のリンクがあれば変わる（現状の golden にはない見込み）
- 出力と設定の形の変更: なし。外を指すシンボリックリンクがあるリポジトリでは、その文書の節やテーブルがページから消える
- 後の proposal への引き継ぎ:
  - CLI の使い勝手の change（`improve-generate-cli`）は、この change の後に main から取り込み直す
  - 自分自身の wiki を CI で `check` する change は、この change で固定した SHA の action を使う
