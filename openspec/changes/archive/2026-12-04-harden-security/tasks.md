# Tasks

## 1. HTML のリンクのスキーム

- [x] 1.1 `internal/htmlview/htmlview.go` の `Link` を更新し、宛先の前後の空白と制御文字を取り除いた後、スキームが `http`、`https`、`mailto`（大文字と小文字を区別しない）以外なら空の文字列を返す。
  完了の判定：1.3 のテストが通る
- [x] 1.2 `internal/htmlview/inline.go` の `inline` を更新し、`link` が空の文字列を返したらリンクにせず、`[text](target)` を `html.EscapeString` して文字として出す。完了の判定：1.3 のテストが通る
- [x] 1.3 `internal/htmlview/htmlview_test.go` の `TestLink` と `internal/htmlview/inline_test.go` の `TestInline` にケースを足す。完了の判定：`go test ./internal/htmlview/...` が通る
  - `javascript:alert(1)` は `Link` で空になり、`inline` の出力に `href` が現れない
  - ` JavaScript:alert(1)`、`java\tscript:alert(1)`、`data:text/html,x`、`vbscript:x` も空になる
  - `https://example.com`、`HTTP://example.com`、`mailto:a@example.com` はそのまま返る
  - 相対リンク、`#` で始まる宛先、wiki の中の `.md` への宛先は今までどおり書き換わる
- [x] 1.4 `go test ./internal/htmlview/... -update` を実行し、`git diff internal/htmlview/testdata` で golden に差分がないことを確かめる。完了の判定：目視

## 2. リポジトリの外を読まない

- [x] 2.1 `internal/repofs/repofs.go` を新設し、`ReadFile(root, rel string) ([]byte, error)` と `ErrOutside` を置く。
  ルートの実体のパスは `sync.Map` でキャッシュする。完了の判定：2.3 のテストが通る
- [x] 2.2 `internal/repofs/repofs.go` に `OutsideLinks(root string, skip []string) ([]string, error)` を足し、`.git` と `skip`（出力先）を除いて走査し、
  実体がルートの外にあるシンボリックリンクのパス（ルートからの相対、`/` 区切り）を返す。完了の判定：2.3 のテストが通る
- [x] 2.3 `internal/repofs/repofs_test.go` を新設する。シンボリックリンクを作れない環境では `t.Skip` する。完了の判定：`go test ./internal/repofs/...` が通る
  - 通常のファイルは読める
  - ルートの中のファイルを指すリンク（相対と絶対の両方）は読める
  - ルートの外のファイルを指すリンクは `ErrOutside` になる
  - ルートの中のリンクを経てルートの外を指す二段のリンクは `ErrOutside` になる
  - `../` で始まる `rel` は `ErrOutside` になる
  - ルート自体がシンボリックリンクでも、その中のファイルは読める
  - `OutsideLinks` は外を指すリンクだけを返し、`.git` と `skip` の下は見ない
- [x] 2.4 次のファイルの `os.ReadFile` を `repofs.ReadFile` に替える。`ErrOutside` のファイルは飛ばす（ほかの読み取りの誤りは今までどおり解析を止める。`readSource` は中身を空とする）。完了の判定：`grep -rn "os.ReadFile" ` の結果が下の箇所に現れない
  - `internal/analyze/docs/docs.go`
  - `internal/analyze/sql/migrate.go`（`p` をルートからの相対に直してから渡す）
  - `internal/analyze/infra/infra.go`、`internal/analyze/infra/terraform.go`（2 箇所）
  - `internal/analyze/ci/ci.go`、`internal/analyze/ci/build.go`
  - `internal/analyze/apidef/openapi.go`
  - `internal/reference/pages.go`
  - `internal/summarize/summarize.go` の `readSource`
  - `internal/analyze/golang/tests/table.go`（`name` は絶対パスなので、`Analyze` に渡されたルートからの相対に直して渡す）
- [x] 2.5 `cmd/repowiki/check.go` の `analyzeRepo`（generate と check で共通）を更新し、解析の前に `repofs.OutsideLinks(repo, []string{out})` を呼んで、
  一件ずつ `<path> is a symbolic link to outside the repository; it is not read` と警告する。
  完了の判定：2.6 のテストが通る
- [x] 2.6 `cmd/repowiki/main_test.go` と `cmd/repowiki/llm_test.go` にテストを足す。シンボリックリンクを作れない環境では `t.Skip` する。完了の判定：`go test ./cmd/repowiki/...` が通る
  - `CHANGELOG.md` がリポジトリの外の `SECRET-TOKEN` を含むファイルを指すリポジトリを `--no-llm` で生成すると、終了コード 0 で、
    `--out` の下のどのファイルにも `SECRET-TOKEN` が現れず、標準エラーに `CHANGELOG.md` が出て、リンク先のパスは出ない（CHANGELOG の見出しはリリースのページにそのまま載る）
  - 同じリポジトリに、外の Go ファイル（関数の中のコメントに `SECRET-TOKEN`）を指す `core/secret.go` を足して偽の LLM で生成すると、どのプロンプトにも `SECRET-TOKEN` が現れない
  - Windows ではリンクを作れないので、Linux のコンテナ（`golang:1.27`）で実行し、修正を外すと両方が落ちることも確かめた

## 3. ワークフロー

- [x] 3.1 `.github/workflows/ci.yml` と `.github/workflows/release.yml` の action を次の SHA で固定し、行末に版をコメントで書く。完了の判定：目視
  - `actions/checkout@11d5960a326750d5838078e36cf38b85af677262 # v4.4.0`
  - `actions/setup-go@40f1582b2485089dde7abd97c1529aa768e1baff # v5.6.0`
  - `goreleaser/goreleaser-action@e435ccd777264be153ace6237001ef4d979d3a7a # v6.4.0`
- [x] 3.2 `.github/workflows/release.yml` を更新し、goreleaser の `version` を `"v2.20.4"` に固定する。完了の判定：目視
- [x] 3.3 `.github/workflows/release.yml` の `actions/checkout` に `persist-credentials: false` を足す。完了の判定：目視
- [x] 3.4 `.github/workflows/release.yml` の `permissions` をジョブの単位に移し、`contents: write`、`id-token: write`、`attestations: write` にする。
  goreleaser の後に `actions/attest-build-provenance@4d101475d8b20a2381f78447822ac1eab6504dd8 # v4.2.2` を置き、
  `subject-path` に `dist/*.tar.gz`、`dist/*.zip`、`dist/checksums.txt` を書く。完了の判定：目視
- [x] 3.5 `go get -tool golang.org/x/vuln/cmd/govulncheck@v1.10.0` を実行し、`go.mod` に `tool golang.org/x/vuln/cmd/govulncheck` を足す。
  完了の判定：`go tool govulncheck ./...` が手元で動く
- [x] 3.6 `.github/workflows/ci.yml` に `vuln` ジョブを足す。Go は `go-version: "1.27.x"` と `check-latest: true` で入れ、`go tool govulncheck ./...` を実行する。
  `on` に `schedule: - cron: "0 0 * * 1"` を足す。`test` ジョブは `schedule` では動かさない。完了の判定：目視
- [x] 3.7 `.github/workflows/ci.yml` に `secrets` ジョブを足し、`fetch-depth: 0` で checkout して `go tool gitleaks git --no-banner --redact --config .gitleaks.toml` を実行する。
  PR では `--log-opts "${{ github.event.pull_request.base.sha }}..${{ github.sha }}"`、push では `--log-opts "${{ github.event.before }}..${{ github.sha }}"` を付ける。
  `github.event.before` がすべて 0（新しいブランチ）のときは `--log-opts` を付けずに全履歴を検査する。`schedule` では動かさない。完了の判定：目視
- [x] 3.8 `.github/workflows/codeql.yml` を新設し、push（main）、PR、`schedule`（週に一度）で、`github/codeql-action/init` と `analyze` を
  `@915412ff23e8b7659517e607487dbeae018f2934 # v4.39.5` で固定して動かす。言語は `go` と `actions`、`build-mode` は `autobuild` と `none`。
  権限は `security-events: write`、`contents: read`、`actions: read`。完了の判定：目視
- [x] 3.9 `.github/dependabot.yml` を新設し、`github-actions`（`/`）と `gomod`（`/`）を `weekly` で確かめる。完了の判定：目視
- [ ] 3.10（未実施：手元に actionlint がなく、`go run` での取得は許可されなかった）`actionlint` があれば `.github/workflows/*.yml` に対して実行する（`go run github.com/rhysd/actionlint/cmd/actionlint@latest`）。完了の判定：何も報告されない
- [x] 3.11 `goreleaser check` を実行する。完了の判定：設定が検証される

## 4. 文書

- [x] 4.1 `README.md` の「シークレットと個人情報の検査」の節に、CI でも gitleaks が動くことと、`go tool govulncheck ./...` の実行方法を足す。完了の判定：目視
- [x] 4.2 `README.md` の「既知の制限」に、リポジトリの外を指すシンボリックリンクは読まないことを足す。完了の判定：目視
- [x] 4.3 `README.md` のインストールの節に、Releases のアーカイブを `gh attestation verify <アーカイブ> --repo yito0000/repowiki` で検証できることを足す。完了の判定：目視

## 5. テストの確認

- [x] 5.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 5.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 5.3 `go tool govulncheck ./...` を実行する。完了の判定：報告がないか、報告があれば内容を確かめて完了の報告に書く（呼んでいる箇所の脆弱性は 0 件。require のモジュールに 2 件あるが、呼んでいない）
- [x] 5.4 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0
- [ ] 5.5 push の後に、ci、codeql、Dependabot の各ワークフローが GitHub で成功することを確かめる。完了の判定：`gh run list` で成功を確かめる
