# Tasks

## 1. 呼び出しの種類ごとのプロンプトの golden

- [x] 1.1 `internal/summarize/prompt_golden_test.go` を新設し、プロンプトを `testdata/prompts/<種類>.golden` と比べ、`-update` で書き直す補助関数を置く。
  完了の判定：1.2 以降のテストから使える
- [x] 1.2 `internal/summarize/testdata/file_prompt.golden` と `usecase_prompt.golden` を `testdata/prompts/file.golden` と `usecase.golden` に `git mv` し、
  `summarize_test.go` と `usecase_test.go` の比較を 1.1 の補助関数に替える。完了の判定：`go test ./internal/summarize/...` が通る
- [x] 1.3 次の既存のテストを更新し、偽の LLM が受け取った最初のプロンプトを 1.1 の補助関数で golden と比べる。
  完了の判定：`go test ./internal/summarize/... -update` の後に `testdata/prompts/` に 14 個の golden ができる
  - `summarize_test.go`：`package` と `module`
  - `api_test.go`：`api`
  - `builddeploy_test.go`：`build-deploy`
  - `features_test.go`：`components` と `feature`
  - `database_test.go`：`database`
  - `domain_test.go`：`domain`
  - `infrastructure_test.go`：`infrastructure`
  - `overview_test.go`：`overview`
  - `testdesign_test.go`：`testdesign`
  - `usecase_test.go`：`rules`
- [x] 1.4 `git diff --stat internal/summarize/testdata` で、既存の 2 つの golden の中身が移動のほかに変わっていないことを確かめる。完了の判定：目視

## 2. 種類ごとの版

- [x] 2.1 `internal/summarize/templates.go` を新設し、14 の種類それぞれの版（golden の SHA-256 の先頭 12 桁）の表と、種類から版を引く関数を置く。
  完了の判定：2.3 のテストが通る
- [x] 2.2 `internal/summarize/summarize.go` を更新し、`TemplateVersion` を消して `keyOf` で段階に応じた `file`、`package`、`module` の版を使う。
  `Common` のコメントから repowiki の版を外す。完了の判定：`go build ./...` が通る
- [x] 2.3 `internal/summarize/templates_test.go` を新設する。完了の判定：`go test ./internal/summarize/...` が通る
  - `testdata/prompts/` の各 golden のハッシュの先頭 12 桁が、`templates.go` の表の値と一致する
  - 一致しないときのエラーに、種類の名前と新しいハッシュが含まれる
  - 表の種類と `testdata/prompts/` の golden のファイルが一対一に対応する（どちらかにしかないものがあれば失敗する）
- [x] 2.4 次のファイルのキーの部品を、`TemplateVersion` から 2.1 の関数で引いた種類ごとの版に替える。完了の判定：`grep -rn TemplateVersion internal` が何も返さない
  - `internal/summarize/api.go`（`api`）
  - `internal/summarize/builddeploy.go`（`build-deploy`）
  - `internal/summarize/components.go`（`components`）
  - `internal/summarize/database.go`（`database`）
  - `internal/summarize/domain.go`（`domain`）
  - `internal/summarize/features.go`（`feature`）
  - `internal/summarize/infrastructure.go`（`infrastructure`）
  - `internal/summarize/overview.go`（`overview`）
  - `internal/summarize/testdesign.go`（`testdesign`）
  - `internal/summarize/usecase.go`（`usecase` と `rules`）
- [x] 2.5 `internal/summarize/summarize.go` の `Run` は変えない。版が変わればキーだけが変わり入力のハッシュは変わらないので、今の `Plan` のまま「使えなくなった」と数えられる（design の 3）。完了の判定：2.6 の三つめのケースが通る
- [x] 2.6 `internal/summarize/summarize_test.go` に、版の表をテストのあいだだけ書き換えるキャッシュのテストを足す。完了の判定：`go test ./internal/summarize/...` が通る
  - `api` の版だけを変えると、要約の段階は一度も呼ばない
  - `module` の版だけを変えると、モジュール要約だけを作り直す
  - `file` の版だけを変えると、前回と同じ入力の 5 つの呼び出しが「使えなくなった」として数えられる

## 3. 共通の部品

- [x] 3.1 `cmd/repowiki/llm.go` に、`go env GOVERSION` の値からメジャー版とマイナー版（`go1.27`）を取り出す関数を足す。完了の判定：3.3 のテストが通る
- [x] 3.2 `cmd/repowiki/llm.go` を更新し、`Common` から `version` を外し、`res.GoVersion` を 3.1 の関数の結果に替える。
  キャッシュが使えなくなった理由のログから `repowiki version` を外し、`Go version` を `Go minor version` にする。完了の判定：`go build ./...` が通る
- [x] 3.3 `cmd/repowiki/llm_test.go` に 3.1 の関数のテストを足す。完了の判定：`go test ./cmd/repowiki/...` が通る
  - `go1.27.3` は `go1.27` になる
  - `go1.27` は `go1.27` のまま
  - `go1.28rc1` は `go1.28` になる
  - `go1.27.3 X:jsonv2` は `go1.27` になる
  - `devel go1.28-abcdef` のように取り出せない値はそのまま返す
- [x] 3.4 `cmd/repowiki/llm_test.go` に、版の文字列だけを変えて二回 `generate` を実行すると二回目は LLM を呼ばないテストを足す。
  完了の判定：`go test ./cmd/repowiki/...` が通る

## 4. リリースのワークフローと文書

- [x] 4.1 `.github/workflows/release.yml` を更新し、`actions/setup-go` を `go-version: "1.27.x"` と `check-latest: true` にする。
  go.mod の `go` 行を上げたらここも上げる旨のコメントを付ける。完了の判定：目視
- [x] 4.2 `docs/design/llm.md` の 155 行めと 252 行め付近を更新し、キャッシュが使えなくなる条件から repowiki の版を外し、
  種類ごとのテンプレートの版と Go のマイナー版の説明に替える。完了の判定：目視
- [x] 4.3 `README.md` の「利用上限で止まったとき」の節に、repowiki や Go のパッチ版を上げてもキャッシュは使える旨を一行足す。完了の判定：目視

## 5. テストの確認

- [x] 5.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 5.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 5.3 `goreleaser check` を実行する。完了の判定：設定が検証される
- [x] 5.4 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0
