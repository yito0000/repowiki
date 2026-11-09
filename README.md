# repowiki

リポジトリから wiki を生成するツール（DeepWiki や CodeWiki と同系統）。
最初の対象言語は Go で、型解決済みの静的解析を使えることを活かす。

## 構成

- `cmd/repowiki`：CLI の入口
- `internal/graph`：言語に依存しないコード構造グラフ。言語ごとの解析器はこの型に変換する
- `internal/analyze/golang`：Go のリポジトリを型情報付きで読み、構造グラフに変換する
- `internal/render`：構造グラフからページを組み立て、Markdown と根拠の一覧 `.evidence.json` を書き出す
- `internal/config`：解析対象のリポジトリに置く `.repowiki/config.yaml` の読み取り

設計の判断と未決事項は [docs/design/](docs/design/README.md) にまとめている。

## 使い方

今のところ、LLM を呼ばずに事実だけで書けるモジュールとパッケージのページを出せる。
解析には Go のツールチェーンが要る。
依存モジュールはダウンロードしないので、先に対象のリポジトリで `go mod download` を実行しておく。

```bash
go run ./cmd/repowiki generate <リポジトリのパス> --out wiki --no-llm
```

`wiki/modules/<モジュールパス>/index.md` にモジュールのページが、`wiki/modules/<モジュールパス>/pkg/<相対パス>/index.md` にパッケージのページができる。
根拠の一覧は `wiki/.evidence.json` に書き出される。

| フラグ | 意味 |
| --- | --- |
| `--out` | 出力先（必須） |
| `--no-llm` | LLM を呼ばず、事実だけのページを書く |
| `--goos`、`--goarch` | 解析するビルド構成（既定は `linux` と `amd64`。実行する環境の値は使わない） |
| `--pkgsite` | pkg.go.dev へのリンクの判定。`auto`、`always`、`never`、または社内の pkgsite の URL |

同じ指定は、対象のリポジトリの `.repowiki/config.yaml` にも書ける。
両方で指定した場合は、コマンドラインの指定が優先される。

```yaml
goos: linux
goarch: amd64
pkgsite: auto
# タグのないコミットでも疑似バージョン付きで pkg.go.dev にリンクする
pkgsite_pseudo_version: false
```

## 予定している工程

1. 静的解析で構造グラフを作る（Go は `go/packages`、`go/types`、`go/callgraph`）
2. 依存の下流から順に要約する（パッケージ依存の DAG をトポロジカル順に辿る）
3. パッケージ、モジュール、全体アーキテクチャの順にページを生成する
4. 各記述に構造グラフのノード ID で根拠を付け、実在と版を検査する（`file:line` へのリンクは ID から変換する）
5. 入力のハッシュをキーにしたキャッシュによる差分更新

質問応答（埋め込み検索とグラフ探索の併用）は初期スコープから外している。

## 開発

```bash
go build ./...
go test ./...
```

### シークレットと個人情報の検査

[gitleaks](https://github.com/gitleaks/gitleaks) を `go tool` でピン留めしている。clone 後に次のコマンドを 1 回実行すると、`.githooks/pre-commit` がコミットのたびにステージ済みの差分を検査する。

```bash
git config core.hooksPath .githooks
```

全履歴を検査するときは次を実行する。

```bash
go tool gitleaks git --no-banner --redact --config .gitleaks.toml
```

- 共有ルールは [.gitleaks.toml](.gitleaks.toml) に置く。中身は gitleaks の既定ルール（API キー、トークン、秘密鍵など）にメールアドレスの検出を足したもの
- 氏名や住所など個人固有の文字列は、書くこと自体が漏洩になる。gitignore 済みの `.gitleaks.local.toml` に書く。雛形は [.gitleaks.local.toml.example](.gitleaks.local.toml.example)。このファイルがあると、pre-commit は `.gitleaks.toml` の代わりにこちらを使う。全履歴の検査では `--config .gitleaks.local.toml` を指定する
- 誤検知は該当行に `gitleaks:allow` コメントを付けて回避する
