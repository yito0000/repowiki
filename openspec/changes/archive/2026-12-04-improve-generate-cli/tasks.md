# Tasks

## 1. 設定ファイルの項目

- [x] 1.1 `internal/config/config.go` を更新し、`Config` に `CallGraph`、`Concurrency`、`UsageLimit` を足して `Load` で `callgraph`、`concurrency`、`usage_limit` を読む。
  完了の判定：1.4 のテストが通る
- [x] 1.2 `internal/config/config.go` に `ValidateCallGraph`、`ValidateConcurrency`、`ValidateUsageLimit` を足し、`Load` と `cmd/repowiki/main.go` のフラグの検査の両方から使う。
  完了の判定：1.4 のテストと `TestRun_LLMFlagRanges`、`TestGenerate_CallgraphFlag` が通る
- [x] 1.3 `internal/config/config.go` の `Load` を更新し、`allow_credits` を、`--allow-credits` を使うよう促す警告にして値は読まない。完了の判定：1.4 のテストが通る
- [x] 1.4 `internal/config/config_test.go` にテストを足す。完了の判定：`go test ./internal/config/...` が通る
  - `callgraph: cha`、`concurrency: 8`、`usage_limit: 30` が読まれる
  - `callgraph: rta` は、ファイル名、`callgraph`、`vta, cha` を含むエラーになる
  - `concurrency: 0` と `usage_limit: 150` は、項目名と範囲を含むエラーになる
  - `allow_credits: true` は `--allow-credits` を含む警告になり、エラーにならない
  - `user_settings: true` は未知の項目の警告になる

## 2. フラグと設定ファイルの組み合わせ

- [x] 2.1 `cmd/repowiki/main.go` の `runGenerate` を更新し、`--callgraph`、`--concurrency`、`--usage-limit` を指定しなかったときは設定ファイルの値を、どちらもなければ今の既定値（`vta`、4、50）を使う。
  フラグの検査は設定ファイルを読む前のまま、指定されたフラグにだけ行う。完了の判定：2.2 のテストが通る
- [x] 2.2 `cmd/repowiki/main_test.go` の `TestRun_ConfigAndFlagPriority` の近くにテストを足す。完了の判定：`go test ./cmd/repowiki/...` が通る
  - 設定ファイルに `callgraph: cha` と書くと、`call graph built with CHA` が標準出力に出る
  - 設定ファイルに `callgraph: cha` と書いても、`--callgraph vta` を指定すればその行は出ない
  - 設定ファイルに `usage_limit: 150` と書くと、終了コード 2 で `usage_limit` が標準エラーに出る

## 3. --dry-run

- [x] 3.1 `cmd/repowiki/main.go` を更新し、`generateFlags` に `dryRun` を、`parseGenerate` に `--dry-run` を、`generateUsage` に `[--dry-run]` を足す。
  `--dry-run` と `--no-llm` の同時指定は終了コード 2 にする。完了の判定：3.5 のテストが通る
- [x] 3.2 `cmd/repowiki/llm.go` を更新し、`summarizeRepo` の冒頭の見積もりのログを組み立てる部分を関数 `logEstimate` に切り出す。
  通常の実行と `--dry-run` の両方から呼ぶ。完了の判定：`TestRun_LLMGenerate` が通る
- [x] 3.3 `cmd/repowiki/llm.go` に関数 `estimateLLM` を新設し、`summarize.New` と `Plan`、`logEstimate`、ユースケースと規則の上限のログを出す。
  `config.WriteInitial` と `cache.EnsureGitignore` は呼ばない。完了の判定：3.5 のテストが通る
- [x] 3.4 `cmd/repowiki/main.go` の `runGenerate` を更新し、`--dry-run` のときは解析と一覧の読み込みの後に `estimateLLM` を呼び、
  `dry run: no LLM calls were made and nothing was written` を出して `exitOK` を返す。`--with-coverage` の実行と `pages.yaml` などの保存より前で戻る。
  完了の判定：3.5 のテストが通る
- [x] 3.5 `cmd/repowiki/llm_test.go` にテストを足す。完了の判定：`go test ./cmd/repowiki/...` が通る
  - `.repowiki/` のないリポジトリで `--dry-run` を付けると、終了コード 0 で、偽の LLM は一度も呼ばれず、`.repowiki/` と `--out` のディレクトリはできない
  - 一度生成した後に `--dry-run` を付けると、`0 of` で始まるキャッシュにない数のログが出て、`.repowiki/` の下のファイルの内容と更新日時が変わらない
  - `--dry-run --no-llm` は終了コード 2 で、標準エラーに両方のフラグ名が出る

## 4. 部分的な失敗の終了コード

- [x] 4.1 `cmd/repowiki/main.go` に `exitPartial = 4` を足し、`runGenerate` の末尾で `failed` のときに `exitError` の代わりに返す。完了の判定：4.2 のテストが通る
- [x] 4.2 `cmd/repowiki/llm_test.go` の `TestRun_LLMFailure` を更新し、終了コード 4 を期待する。`TestRun_LLMAuthFailure` は 1 のままであることを確かめる。
  完了の判定：`go test ./cmd/repowiki/...` が通る

## 5. 文書

- [x] 5.1 `README.md` の「generate のフラグ」の表に `--dry-run` を、「失敗したとき」の表に終了コード 4 を足し、呼び出しの失敗の行を 4 に直す。完了の判定：目視
- [x] 5.2 `README.md` の「設定」の例に `callgraph`、`concurrency`、`usage_limit` を足し、`allow_credits` は書けないことを一行足す。完了の判定：目視
- [x] 5.3 `docs/design/llm.md` の見積もりの説明に、`--dry-run` で見積もりだけを出せることを足す。完了の判定：目視

## 6. テストの確認

- [x] 6.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 6.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 6.3 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0
- [x] 6.4 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --dry-run` を実行する。完了の判定：終了コード 0 で、`git status` に変化がない
