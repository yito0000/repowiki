# repowiki

リポジトリから wiki を生成するツール（DeepWiki や CodeWiki と同系統）。
最初の対象言語は Go で、型解決済みの静的解析を使えることを活かす。

## 構成

- `cmd/repowiki`：CLI の入口
- `internal/graph`：言語に依存しないコード構造グラフ。言語ごとの解析器はこの型に変換する
- `internal/analyze/golang`：Go のリポジトリを型情報付きで読み、構造グラフに変換する
- `internal/render`：構造グラフからページを組み立て、Markdown と根拠の一覧 `.evidence.json`、図の補助データ `.diagrams.json` を書き出す
- `internal/htmlview`：生成済みの wiki から、図を操作できる閲覧用の静的な HTML を書き出す（`html`）。Mermaid を同梱する
- `internal/analyze/golang/tests`：テスト関数（`Test`、`Benchmark`、`Fuzz`、`Example`）、テスト関数が呼ぶ本体の関数、`t.Parallel`、`testdata` の参照、テーブル駆動テストのケース、テスト用の代替実装を構造グラフに入れる。`--with-coverage` のときだけ `go test -coverprofile` を実行する
- `internal/analyze/golang/entry`：HTTP、CLI、gRPC の入口と設定のキー、参照している外部パッケージの宣言を検出する
- `internal/registry`：LLM が束ねた単位（`.repowiki/components.yaml` など）の読み書き
- `internal/verify`：生成済みの文書を現在のリポジトリに照らして検査する（`check`）
- `internal/analyze/ci`：GitHub Actions のワークフロー、ジョブ、ステップ、ジョブの依存、トリガーと、Makefile、Dockerfile、GoReleaser の設定を構造グラフに入れ、ステップから呼ぶビルドの設定へ辺を張る
- `internal/analyze/vcs`：解析時のクローンにある git のタグを構造グラフに入れる
- `internal/analyze/docs`：リポジトリ内の Markdown を見出しごとの節として構造グラフに入れる
- `internal/analyze/infra`：Terraform、Kubernetes のマニフェスト（Kustomize の overlay を含む）、Compose、Helm のチャートのリソースと参照を構造グラフに入れる。外部のモジュールは展開せず、Helm のテンプレートは描画しない
- `internal/analyze/apidef`：リポジトリ内の OpenAPI 定義（OpenAPI 3 と Swagger 2）と `.proto` のオペレーションとメソッドを構造グラフに入れ、コードから検出したエンドポイントと gRPC のサービスに結ぶ。外部の `$ref` は辿らない
- `internal/analyze/sql`：PostgreSQL のマイグレーション（golang-migrate、goose）、スキーマ定義、ORM のモデルからテーブル、列、インデックス、外部キーを組み立てる
- `internal/designdoc`：設計書（`design/` の下）のページを組み立てる
- `internal/testdesign`：パッケージのページのテスト設計の節と、設計書「テスト設計」（`design/testing.md`）を組み立てる
- `internal/reference`：入口、設定のキー、公開 API を束ねた機能ごとの機能別リファレンス（`reference/` の下）のページを組み立てる
- `internal/llm`、`internal/llm/claudecode`：LLM の呼び出しと、Claude Code を子プロセスとして呼ぶ実装
- `internal/summarize`：ファイル、パッケージ、モジュールの要約を依存の下流から順に作る
- `internal/cache`：要約のキャッシュ（`.repowiki/cache/`）
- `internal/config`：解析対象のリポジトリに置く `.repowiki/config.yaml` の読み取り

設計の判断と未決事項は [docs/design/](docs/design/README.md) にまとめている。

## インストール

Go 1.27 以降で、次のコマンドを実行する。

```bash
go install github.com/yito0000/repowiki/cmd/repowiki@latest
repowiki --version
```

以下の例は、リポジトリを clone して `go run ./cmd/repowiki` で動かす形で書いている。インストールした場合は `repowiki` に読み替える。

## 使い方

`--no-llm` を付けると、LLM を呼ばずに、事実だけで書けるモジュールとパッケージのページと、ビルドとデプロイのページを出す。
解析には Go のツールチェーンが要る。
依存モジュールはダウンロードしないので、先に対象のリポジトリで `go mod download` を実行しておく。

```bash
go run ./cmd/repowiki generate <リポジトリのパス> --out wiki --no-llm
```

`wiki/index.md` はプロダクト概要で、機能別リファレンス、設計書、モジュールのページへの目次を、その生成で実際に作ったページだけで組み立てる。
モジュールが複数あれば、`go.mod` の `require` とリポジトリ内を指す `replace` から描いたモジュール間の依存の図も載せる。
LLM を使う生成では、目次の前に、リポジトリの目的と入口（コマンド、サーバ、ライブラリとしての公開 API）の説明が付く（`--no-llm` では付かない）。
`wiki/modules/<モジュールパス>/index.md` にモジュールのページが、`wiki/modules/<モジュールパス>/pkg/<相対パス>/index.md` にパッケージのページができる。
`.github/workflows/` があれば、`wiki/design/build-deploy.md` にワークフローごとのトリガー、ジョブ、ジョブの依存の図を載せる。
Makefile、Dockerfile、`.goreleaser.yaml` があれば、同じページのビルドの手順の節に、ターゲット、ステージ、リリースの対象と配布先を載せ、どのジョブが呼ぶかを結ぶ。
CI のトリガー、git のタグ、リリースの設定、CHANGELOG のいずれかがあれば、`wiki/design/release.md` にブランチの運用、リリースの手順、バージョニングを載せる。
タグは解析時のクローンにあるものだけを読むので、CI では `actions/checkout` に `fetch-depth: 0` を指定する。
マイグレーション（golang-migrate、goose）、スキーマ定義の `.sql`、ORM のモデルのいずれかからテーブルを組み立てられれば、`wiki/design/database.md` に ER 図とテーブル定義書を載せる。
Terraform、Kubernetes のマニフェスト、Compose、Helm のチャートがあれば、`wiki/design/infrastructure.md` に IaC が意図する構成のネットワーク構成図、環境ごとの違い、図に含まれないもの、リソースの一覧を載せる。
実環境には接続しないので、ページの内容は実環境の状態ではない。
テスト関数があれば、テストを持つパッケージのページにテスト設計の節（テスト関数の種類ごとの数、呼ぶ本体の関数、テーブル駆動テストのケースの数、`t.Parallel`、`testdata`、代替実装）を置き、`wiki/design/testing.md` にリポジトリ全体のテストの種類の分布、ビルドタグで分けたテスト、代替実装を載せる。
テストの方針は、README、CONTRIBUTING、`docs/` のテストに触れる見出しの節に書かれている場合だけ、その節を出典にして載せる。LLM を使う生成では、テーブル駆動テストのケースと本体の分岐を照合した判断（境界値、異常系、通らないように見える分岐）が付く。
入口（HTTP のエンドポイント、CLI のコマンド、gRPC のメソッド、ほかの入口に届かない `main`）があれば、`wiki/design/usecases.md` に入口ごとのシーケンス図を載せる。
呼び出しは `sequence_max_depth`（既定 5）段まで辿り、インターフェースや関数の値を通した候補の呼び出しは点線で描き、外部パッケージの関数は矢印一つで止める。LLM を使う生成では、図の前に処理の流れの説明が付く。
`domain.yaml` にドメインの型があれば、そのメソッドとそれを引数に取る関数のうち分岐か検証を持つものから LLM に規則を選ばせ、`wiki/design/business-logic.md` に規則ごとの説明と、その規則を通るユースケースへのリンクを載せる（`--no-llm` では作らない）。
HTTP のエンドポイントか gRPC のサービスがあれば、`wiki/design/api.md` にメソッドとパスの組ごとの一覧を載せる。OpenAPI 定義か `.proto` と結ばれたものはスキーマやメッセージの名前を事実として載せ、結ばれていないものの入出力は LLM がハンドラのコードから説明する（`--no-llm` では空）。
import するだけで登録されるエンドポイント（`/debug/pprof/` など）は、公開されると判定すれば一覧に載せ、公開されないと判定すれば import するパッケージのページの注意点に書く。
テーブルが 30 を超えるデータベースは、テーブル定義書を `wiki/design/database/<スキーマ>.<テーブル>.md` に分け、データベースが複数あれば `wiki/design/database/<出どころ>/` に分ける。
根拠の一覧は `wiki/.evidence.json` に書き出される。

| フラグ | 意味 |
| --- | --- |
| `--out` | 出力先（必須） |
| `--no-llm` | LLM を呼ばず、事実だけのページを書く |
| `--goos`、`--goarch` | 解析するビルド構成（既定は `linux` と `amd64`。実行する環境の値は使わない） |
| `--pkgsite` | pkg.go.dev へのリンクの判定。`auto`、`always`、`never`、または社内の pkgsite の URL |
| `--with-coverage` | 解析対象のテストを `go test -coverprofile` で実行し、文単位のカバレッジを載せる。解析対象のコードを実行するので、信頼できるリポジトリにだけ使う。`GOPROXY=off` と `GOFLAGS=-mod=readonly` で依存のダウンロードは止めるが、テスト自体がネットワークに出るかは対象のコード次第である。テストの実行には、実行するマシンと同じ `--goos`、`--goarch` が要る。テストが失敗したら警告し、カバレッジを載せずに続ける |

同じ指定は、対象のリポジトリの `.repowiki/config.yaml` にも書ける。
両方で指定した場合は、コマンドラインの指定が優先される。

```yaml
goos: linux
goarch: amd64
pkgsite: auto
# タグのないコミットでも疑似バージョン付きで pkg.go.dev にリンクする
pkgsite_pseudo_version: false
# 列名（customer_id など）から推定した外部キーを ER 図に点線で描く
infer_foreign_keys: false
```

## LLM を使う生成

`--no-llm` を外すと、ファイル、パッケージ、モジュールの要約を LLM に書かせ、ページに組み込む。
要約の段落の末尾には「根拠：」として、根拠にした宣言やファイルのソースへのリンクが付く。

```bash
go run ./cmd/repowiki generate <リポジトリのパス> --out wiki
```

LLM の呼び出しには Claude Code（`claude` コマンド）が要る。
repowiki は `claude -p` を子プロセスとして呼ぶだけで、認証情報を読み書きしない。
既定では `--safe-mode` を付けて呼び、利用者の CLAUDE.md、スキル、フック、MCP サーバを読み込ませない。確認した Claude Code の版は 2.1.317 で、`--safe-mode` を持たない古い版では動かない。
認証は、利用者が自分でログインした `claude` か、環境変数 `ANTHROPIC_API_KEY` のどちらかをそのまま使う。

二つの認証は、リポジトリの規模で使い分ける。
小さなリポジトリと手元での試用にはログインが手軽である。
ただし、ログインで動かした呼び出しは、対話で使う場合と同じサブスクリプションの利用上限から差し引かれる。
千ファイル規模のリポジトリの初回は数百回以上の呼び出しになり、上限を使い切るおそれがあるので、大きなリポジトリの初回と CI では API キーを使う。

ログインで動かすときは、`rate_limit_event` から読んだ使用率が `--usage-limit`（既定 50%）に達した時点で、新しい呼び出しを始めずに止まる。
止まった回はページを書き出さず、終了コード 3 で終わる。
済んだ要約は `.repowiki/cache/` に残るので、上限がリセットされたあとにもう一度 `generate` を実行すれば続きから再開できる。
止まる時点で実行中だった呼び出し（最大で `--concurrency` の数）の分だけ、使用率は閾値を超える。
`--allow-credits` を付けた場合に限り、使用率による停止をせず、上限を超えた分は usage credits（従量課金）で続ける。
API キーで動かす場合は使用率が流れないので、この判定は行わず、呼び出しごとの費用の上限（`--max-budget-usd`）で管理する。

規約と上限の扱いは、2026 年 11 月に確認したもの（[LLM の使い方](docs/design/llm.md)の「手元での認証と利用規約」）である。
扱いは変わりうるので、使う前に Anthropic の最新の案内を確かめてほしい。

| フラグ | 意味 |
| --- | --- |
| `--concurrency` | 同時に動かす `claude` の数（既定 4） |
| `--user-settings` | 利用者の `~/.claude` の設定（CLAUDE.md、スキル、フック）を読み込ませる（`--safe-mode` を付けない）。CLAUDE.md を変えても既存の要約は作り直されない |
| `--usage-limit` | 止める使用率の百分率（1〜100、既定 50） |
| `--allow-credits` | 使用率で止めず、usage credits で続ける |

失敗した呼び出しは 2 回まで再試行し、なお失敗した要約は欠けたものとしてページに書いて、終了コード 1 で終わる。
認証に失敗した場合（ログインの期限切れ、未ログイン、無効な API キー）は再試行せず、最初の失敗で新しい呼び出しを止め、ページを書き出さずに終了コード 1 で終わる。`claude auth login` でログインし直してから同じコマンドを流せば、済んだ要約はキャッシュから続きになる。

LLM を使う初回の生成で `.repowiki/config.yaml` がなければ、`language: en` の行を書いた設定ファイルを作る。
LLM に関わる設定は次のとおりである。

```yaml
language: ja             # LLM が書く本文の言語（既定 en）
instructions: 常体で書く  # すべての呼び出しのプロンプトに含める生成の指示
models:
  summary: claude-sonnet-5-5  # ファイル要約とパッケージ要約
  page: claude-opus-5-5       # モジュール要約とそれ以外
file_page_lines: 400     # これを超える行数のファイルは独立したページにする
file_page_decls: 20      # これを超える宣言を持つファイルも独立したページにする
sequence_max_depth: 5    # ユースケースのシーケンス図で入口から辿る呼び出しの深さ
```

呼び出しの大半はファイル要約とパッケージ要約なので、費用はほぼ `summary` のモデルで決まる。
`summary` を `claude-haiku-5-5` にすると、Sonnet より費用は 5 分の 1 ほどになるが、パッケージ要約が浅くなり、それを入力にするモジュール要約にも響く（標準ライブラリの `encoding/csv` で読み比べた結果）。
`page` のモデルが書くのはモジュール要約とコンポーネントの説明などで、一つのリポジトリで数回なので、変えても費用はあまり変わらない。

LLM を使う生成では、入口（CLI のコマンドとフラグ、HTTP のエンドポイント、gRPC のサービス）、設定のキー、公開 API の宣言（`main` でも `internal` の配下でもないパッケージの公開された関数と型）を LLM に機能へ束ねさせ、`.repowiki/features.yaml` に固定する。
機能ごとに `wiki/reference/<slug>.md` を作り、目的、使い方、設定項目、例、注意点のうち根拠のある節だけを書く。機能の一覧は `wiki/reference/index.md` に置く。
設定項目の表のキー、型、既定値は事実から書き、意味の列だけが LLM の判断になる。例の節のコードは、`Example` 関数のソース、`testdata` の設定ファイル、文書のコードブロックをそのまま載せる（`Example` 関数は実行しない）。
`features.yaml` の members にはパッケージの ID も書け、そのパッケージの公開された関数と型すべてを指す。`excluded` に書いたノードは `check` で報告しない。
機能とコンポーネントの title は用語集として機能別リファレンスとコンポーネントの説明のプロンプトに渡るので、title を一つ変えるとそれらの呼び出しがすべて作り直される。
モジュールが複数あり、モジュールごとに独立したバージョンのタグでリリースされていれば、リファレンスを `wiki/reference/<モジュールパス>/` に分ける。
初めて分けた回は、URL が変わったページの一覧をログに出す。`--frozen` では `features.yaml` を書き換えず、一覧にない対象を `wiki/reference/unsorted.md` に載せる。`--frozen` を付けない生成でも、一覧には新しい対象を足すだけで、既存の機能の members と title、手で書き換えた内容は変えない。

LLM を使う生成では、ドメインの型の候補（二つ以上のパッケージから参照される型、メソッドを持つ型、テーブルと対応する型。生成コード、テスト、ハンドラの入出力のための型は外す）から LLM に中心の型を選ばせ、`.repowiki/domain.yaml` に固定する。
選んだ型があれば、`wiki/design/domain-model.md` に型と参照の関係のクラス図（上限は `diagram_max_nodes`、既定 30）と型ごとの説明を載せる。選ばれなかった候補は `domain.yaml` の `excluded` に入り、次の回には渡さない。`--no-llm` ではこのページを作らない。

独立したページにしたファイル、テーブルごとのページに分けたデータベース（`split_databases`）、モジュールごとに分けた機能別リファレンス（`split_reference`）は `.repowiki/pages.yaml` に記録し、閾値を下回っても分けたまま出す。
`.repowiki/cache/` は `.repowiki/.gitignore` で無視されるが、`config.yaml`、`pages.yaml`、`components.yaml`、`features.yaml`、`domain.yaml` はコミットしておく。

## 生成した文書の検査

`check` は、生成済みの文書を現在のリポジトリに照らして検査する。
LLM は呼ばないので、Claude Code も認証情報もない CI で動く。

```bash
go run ./cmd/repowiki check <リポジトリのパス> --out wiki
```

報告の種類は、根拠のノードが消えた、根拠の内容が変わった（古くなった可能性がある）、リンクの行がずれた、本文中の識別子が根拠の近くに見つからない、手で書き換えたか消した、一覧にない記述を足した、入口や設定のキーや公開 API がどのページにも載っていない、の七つである。
最後のものは、出力に機能別リファレンス（`reference/`）があるときだけ検査し、`features.yaml` の `excluded` に書いたノードは報告しない。
リンクの行のずれだけなら終了コードは 0、それ以外の報告があれば 1 になる。
`--format json` で機械可読の形でも出せる。

手元で `generate` した出力をコミットし、CI では `check` だけを走らせる場合は、次のように書ける。

```yaml
name: wiki
on:
  pull_request:
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0 # タグを根拠にする記述を検査するため
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - run: go mod download
      - run: go run github.com/yito0000/repowiki/cmd/repowiki@latest check . --out wiki
```

生成時と CI で Go の版が違うと、標準ライブラリを根拠にした記述が古くなった可能性があるものとして報告される。
その場合は、検査の結果の冒頭に版の違いが示される。

## 閲覧用の HTML

`html` は、生成済みの wiki から、図を操作できる閲覧用の静的な HTML を書き出す。
Markdown のページ、`.evidence.json`、`.diagrams.json` だけを読み、リポジトリの解析も LLM の呼び出しもしないので、Go のツールチェーンも Claude Code もない環境で動く。
wiki の出力先のファイルは書き換えない。

```bash
go run ./cmd/repowiki html <リポジトリのパス> --out wiki --dest site
```

`site/` には、ページごとに `.md` を `.html` に替えたパスの HTML と、すべてのページへの目次を持つ `index.html`、同梱の Mermaid と閲覧用の JavaScript と CSS（`assets/`）ができる。
外部の資源は読まないので、`file://` で開いても図が描ける。
図は、ホイールでの拡大縮小、ドラッグでの移動、元の表示に戻す操作ができ、ノードをクリックするとソースと説明のページへのリンクが出る。
フローチャート、クラス図、ER 図では、選んだノードから 1 辺か 2 辺で辿れる範囲だけを描き直せる。
本文のブロックには、LLM の判断、文書の記載、`.evidence.json` に記録のない記述（一覧にない記述）の印が付く。
一覧にない記述と、`.diagrams.json` の記録と食い違う図は、ページのパスと件数を標準エラーに出す（終了コードは 0）。

| フラグ | 意味 |
| --- | --- |
| `--out` | 生成済みの wiki の出力先（必須）。`.evidence.json` がなければ終了コード 1 |
| `--dest` | HTML の出力先（必須）。空のディレクトリか、前に `html` が書き出したディレクトリ（目印 `.repowiki-html` がある）だけを受け付け、前回書き出して今回作らなかったファイルを消す |
| `--source-url` | ソースへのリンクを、リポジトリのルートからのパスをこの URL の後ろにつないだリンクにする（`http://` か `https://` で始める）。省略すると、HTML の出力先からの相対リンクにする |

GitHub Pages に置く場合は、コミットした wiki から HTML を書き出して配備するワークフローを、次のように書ける。

```yaml
name: wiki-pages
on:
  push:
    branches: [main]
permissions:
  contents: read
  pages: write
  id-token: write
jobs:
  pages:
    runs-on: ubuntu-latest
    environment:
      name: github-pages
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - run: go run github.com/yito0000/repowiki/cmd/repowiki@latest html . --out wiki --dest site --source-url "https://github.com/${{ github.repository }}/blob/${{ github.sha }}/"
      - uses: actions/upload-pages-artifact@v3
        with:
          path: site
      - uses: actions/deploy-pages@v4
```

## 既知の制限

- アプリケーションのコードの解析は Go だけに対応する
- シーケンス図は、既定の深さ 5 では参加者が多くなりすぎて読めないことがある。その場合は `.repowiki/config.yaml` の `sequence_max_depth` を 3 にすると小さくなる
- `language` は LLM が書く本文にだけ反映される。見出しと表の列名は日本語に固定している
- CI で API キーや長期トークンを使って `generate` を動かす構成は確かめていない。CI では `check` と `html` を使う
- 質問応答（埋め込み検索とグラフ探索の併用）は作らない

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

## ライセンス

[MIT License](LICENSE) で公開する。
同梱の Mermaid も MIT License である（[LICENSE.mermaid](internal/htmlview/assets/LICENSE.mermaid)）。
