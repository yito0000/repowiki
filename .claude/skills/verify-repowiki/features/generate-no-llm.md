# 事実だけの wiki の生成

`repowiki generate <リポジトリ> --out <出力先> --no-llm` は、LLM を呼ばずに、型解決済みの静的解析で集めた事実だけのページを書く。
根拠が見つかったページだけを作り、根拠の一覧 `.evidence.json` と図の補助データ `.diagrams.json` を出力先に置く。

## Sub-features

- `gen-pages` 目次、モジュール、パッケージ、設計書のページを書く
- `gen-evidence` `.evidence.json` と `.diagrams.json` を書く
- `gen-links` ページの宣言からソースの行へ相対リンクを張る
- `gen-build-config` `--goos` と `--goarch` で解析するビルド構成を選ぶ（既定は `linux` と `amd64`）
- `gen-no-repowiki-dir` `--no-llm` では対象に `.repowiki/` を作らない

## How to get to it (user POV)

- 対象のリポジトリで `repowiki generate . --out wiki --no-llm` を実行する
- ビルド構成を変えるときは `--goos windows` のようにフラグを足す

## Driving it with verify.sh

Preconditions:

- `ID=$($S setup)` で `simple` を対象にした直後である
- `$S doctor $ID` が `doctor: OK` を出す

- **生成する。** `$S run $ID gen-nollm -- generate . --out wiki --no-llm` を実行する。終了コード `0` で、標準出力に `repowiki: wrote 7 pages to wiki` が出る。
- **ページを残す。** `$S snap $ID gen-nollm-wiki wiki` を実行する。`files.txt` に、`wiki/index.md`、`wiki/modules/example.com/simple/index.md`、`wiki/modules/example.com/simple/pkg/cmd/app/index.md`、`wiki/modules/example.com/simple/pkg/internal/core/index.md`、`wiki/design/architecture.md`、`wiki/design/usecases.md`、`wiki/design/testing.md`、`wiki/.evidence.json`、`wiki/.diagrams.json` が並ぶ。
- **中身を確かめる。** 残した `wiki/modules/example.com/simple/pkg/internal/core/index.md` を読む。見出し `# example.com/simple/internal/core`、`## 公開 API` の表に `` `type Runner struct` `` と `` `func Open() string` ``（`foo_linux.go` へのリンク）、`## テスト設計` に `テスト関数は Test 2。` がある。
- **リンクが行を指す。** 同じページの `` `type Runner struct` `` のリンクが `internal/core/a.go#L22` で終わり、対象の `internal/core/a.go` の 22 行目が `type Runner struct{}` である。
- **`.repowiki/` を作らない。** `ls -a .verify/runs/$ID/target` に `.repowiki` がない。
- **ビルド構成を変える。** `$S run $ID gen-windows -- generate . --out wiki-win --no-llm --goos windows` を実行し、`wiki-win/modules/example.com/simple/pkg/internal/core/index.md` の `func Open() string` のリンクが `foo_windows.go` を指す。

## Gotchas

- 対象が git リポジトリでないと、リポジトリのルートを決められない。テストデータを直接 `--out` の対象にせず、`setup` のコピーを使う
- `simple` のテストデータの行末は LF だが、Git for Windows の `core.autocrlf` によって、対象のコピーでコミットしたあと CRLF に変わることがある。行番号は変わらないが、ソースを書き換えて `check` を試すときは `git checkout` で戻す
- `GOROOT` と `PATH` の `go` の版が違うと、解析を始めずに失敗する。`doctor` の出力で確かめる
- `--no-llm` では `domain-model.md` と `business-logic.md` を作らない。これが欠けていても失敗ではない
