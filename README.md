# repowiki

Go のリポジトリから wiki を生成するツール（DeepWiki や CodeWiki と同系統）。
型解決済みの静的解析で集めた事実に、LLM の説明を根拠のリンク付きで重ねる。

- [インストール](#インストール)
- [使い方](#使い方)
- [生成されるページ](#生成されるページ)
- [LLM を使う生成](#llm-を使う生成)
- [設定](#設定)
- [生成した文書の検査](#生成した文書の検査)
- [閲覧用の HTML](#閲覧用の-html)
- [既知の制限](#既知の制限)
- [開発](#開発)
- [ライセンス](#ライセンス)

## インストール

Go 1.27 以降で、次のコマンドを実行する。

```bash
go install github.com/yito0000/repowiki/cmd/repowiki@latest
repowiki --version
```

macOS では Homebrew でも入れられる（v1.1.1 より後の版）。

```bash
brew install yito0000/tap/repowiki
```

Homebrew で入れても、`generate` と `check` には Go のツールチェーンが別に要る（下の表を参照）。
バイナリは署名も公証もしていないので、インストール時に Gatekeeper の quarantine 属性を外している。

[Releases](https://github.com/yito0000/repowiki/releases) には、linux、darwin、windows のバイナリもある。
v1.1.1 より後のアーカイブには build provenance の attestation を付けている。次のコマンドで、このリポジトリのリリースのワークフローで作られたことを確かめられる。

```bash
gh attestation verify <アーカイブ> --repo yito0000/repowiki
```

実行時に要るものは、コマンドによって異なる。

| コマンド | Go のツールチェーン | Claude Code |
| --- | --- | --- |
| `generate` | 要る | 要る |
| `generate --no-llm` | 要る | 要らない |
| `check` | 要る | 要らない |
| `html` | 要らない | 要らない |

## 使い方

### 基本の流れ

環境変数 `GOROOT` が指すツールチェーンと、PATH で見つかる `go` の版が違うと、解析を始めずにエラーで終わる。
`GOROOT` を外すか、`$GOROOT/bin` を PATH の先頭に置く。

repowiki は依存モジュールをダウンロードしないので、先に対象のリポジトリで `go mod download` を実行する。

```bash
go mod download
repowiki generate . --out wiki --no-llm   # 事実だけのページを書く
repowiki generate . --out wiki            # LLM の説明も付ける
repowiki check . --out wiki               # 現在のリポジトリに照らして検査する
repowiki html . --out wiki --dest site    # 閲覧用の HTML を書き出す
```

### generate のフラグ

| フラグ | 意味 |
| --- | --- |
| `--out` | 出力先（必須） |
| `--no-llm` | LLM を呼ばず、事実だけのページを書く |
| `--dry-run` | 解析して、LLM の呼び出しの見積もり（キャッシュにない数と入力のトークン数）だけを出す。LLM は呼ばず、何も書かない。`--no-llm` とは併用できない |
| `--goos`、`--goarch` | 解析するビルド構成（既定は `linux` と `amd64`。実行する環境の値は使わない） |
| `--pkgsite` | pkg.go.dev へのリンクの判定。`auto`、`always`、`never`、または社内の pkgsite の URL |
| `--callgraph` | 呼び出しグラフの作り方。`vta` または `cha` |
| `--frozen` | `.repowiki/` の単位の一覧とページの記録を書き換えない |
| `--with-coverage` | 解析対象のテストを実行し、文単位のカバレッジを載せる |

LLM に関わるフラグは「[LLM のフラグ](#llm-のフラグ)」に示す。

### テストのカバレッジ

`--with-coverage` は、`go test -coverprofile` で解析対象のコードを実行する。

- 信頼できるリポジトリにだけ使う
- `GOPROXY=off` と `GOFLAGS=-mod=readonly` で依存のダウンロードは止めるが、テスト自体がネットワークに出るかは対象のコード次第である
- 実行するマシンと同じ `--goos`、`--goarch` が要る
- テストが失敗したら警告し、カバレッジを載せずに続ける

## 生成されるページ

根拠が見つかったページだけを作る。
表の「LLM」の列は、LLM を使う生成で加わる内容である。

### 入口とコードの構造

| ページ（`wiki/` の下） | 内容 | LLM |
| --- | --- | --- |
| `index.md` | 実際に作ったページへの目次と、モジュールの一覧。モジュールが複数あれば、`go.mod` の `require` とリポジトリ内を指す `replace` から描いた依存の図 | リポジトリの目的と入口の説明、処理の流れの概要 |
| `modules/<モジュールパス>/index.md` | モジュールのページ | モジュールの要約 |
| `modules/<モジュールパス>/pkg/<相対パス>/index.md` | パッケージのページ | パッケージとファイルの要約 |
| `reference/<slug>.md` | [機能別リファレンス](#機能別リファレンス) | ページ全体 |

### 設計書

| ページ（`wiki/design/` の下） | もとになるもの | 内容 | LLM |
| --- | --- | --- | --- |
| `usage-flows.md` | 入口、テスト、README などの文書 | 利用者が入口を使う順 | ページ全体（`--no-llm` では作らない） |
| `architecture.md` | 入口、外部パッケージの呼び出し、パッケージの import | システムの外側（入ってくる相手と呼び出す相手）の図、構成と依存の向き | コンポーネントの束ねと説明 |
| `usecases.md` | 入口 | 入口ごとのシーケンス図と、登場する型と通る規則へのリンク | 処理の流れの説明 |
| `api.md` | HTTP のエンドポイント、gRPC のサービス | メソッドとパスの組ごとの一覧 | 定義と結ばれていない入出力の説明 |
| `domain-model.md` | ドメインの型 | クラス図、型ごとの説明、型が登場するユースケースへのリンク | 型の選択と説明（`--no-llm` では作らない） |
| `business-logic.md` | ドメインの型に関わる関数 | 規則ごとの説明と、通るユースケースへのリンク | 規則の選択と説明（`--no-llm` では作らない） |
| `database.md` | マイグレーション、スキーマ定義の `.sql`、ORM のモデル | ER 図とテーブル定義書 | |
| `infrastructure.md` | Terraform、Kubernetes、Compose、Helm | ネットワーク構成図、環境ごとの違い、図に含まれないもの、リソースの一覧 | |
| `build-deploy.md` | `.github/workflows/`、ビルドの設定 | トリガー、ジョブと依存の図、ビルドの手順 | 説明の文章 |
| `release.md` | CI のトリガー、git のタグ、リリースの設定、CHANGELOG | ブランチの運用、リリースの手順、バージョニング | 説明の文章 |
| `testing.md` | テスト関数 | テストの種類の分布、ビルドタグで分けたテスト、代替実装 | ケースと分岐の照合 |

### プロダクト概要の補足

- 「処理の流れの概要」には、一つのリクエストかコマンドに何が起きるかの大筋を、認証と認可、本体の処理、データの記録の三つに分けて書く。根拠が見つからないものは載せない
- 設計書の目次は、全体が分かる文書から細部の文書へ、読む順に並べる
- モジュールの一覧は、ページの最後の「詳細」に置く。モジュールとパッケージのページは、全体を知るために読む必要はない

v1.2.0 までは、モジュールの一覧は目次の「モジュール」にあった。
それより後の版で生成し直すと、この見出しへのリンクは切れる。
この回は、プロダクト概要の説明も LLM に書き直させる。

### 利用の流れの補足

- 代表的な流れを五つまで載せる。流れの一段ごとに、入口を説明したページと、入口を登録しているソースへのリンクを付ける
- 順は LLM の推測である。二つ以上の入口が現れるテストと文書があれば、それを根拠にする。なければ入口の説明から推測し、そのことをページに書く
- 入口が二つ未満のとき、または流れが見つからないときは、ページを作らない

### ユースケースの補足

- 入口は、HTTP のエンドポイント、CLI のコマンド、gRPC のメソッド、ほかの入口に届かない `main` を指す
- ハンドラがインターフェースのメソッドで、実装を一つに決められないエンドポイントは、そのインターフェースから実装の候補のすべてを辿る
- 呼び出しは `sequence_max_depth`（既定 5）段まで辿る
- インターフェースや関数の値を通した候補の呼び出しは点線で描く
- 図の参加者は入口とリポジトリ内のパッケージで、外部パッケージの関数への呼び出しと、同じパッケージの中の呼び出しは描かない
- 流れの説明では、段落の末尾に、その段落が根拠に挙げたドメインの型と規則へのリンクを付ける。候補の呼び出しの先にだけあるものには「候補」と添える。段落は処理の順に並び、順と型の選び方は LLM の判断である
- 図の下に、ユースケースに登場するドメインの型と、通る規則へのリンクを並べる（`--no-llm` では、型も規則も選ばれないので並べない）

### API 仕様の補足

- OpenAPI 定義か `.proto` と結ばれたものは、スキーマやメッセージの名前を事実として載せる
- 結ばれていないものの入出力は、LLM がハンドラのコードから説明する（`--no-llm` では空）
- import するだけで登録されるエンドポイント（`/debug/pprof/` など）は、公開されると判定すれば一覧に載せ、公開されないと判定すれば import するパッケージのページの注意点に書く

### ドメインモデルとビジネスロジックの補足

- 型の候補は、二つ以上のパッケージから参照される型、メソッドを持つ型、テーブルと対応する型である。生成コード、テスト、ハンドラの入出力のための型は外す
- LLM が選んだ型を `.repowiki/domain.yaml` に固定する。選ばれなかった候補は `excluded` に入り、次の回には渡さない
- クラス図の型の上限は `diagram_max_nodes`（既定 30）である
- 型の節には、その型が登場するユースケースを並べる。断定できない候補の呼び出しの先にだけ登場するものは項目を分け、それぞれ 10 件を超えた分は数だけを書く。登場するとは、図の深さまでに辿った関数の受け手、引数、戻り値にその型が現れることをいう。関数の中だけで使う型と、import に別名を付けたパッケージの型は見つけられない。同じ名前のパッケージを二つ import するファイルでも、取り違えを避けるため、その名前の型を数えない
- 規則は、選んだ型のメソッドと、それを引数に取る関数のうち、分岐か検証を持つものから LLM が選ぶ

### DB 設計の補足

- テーブルが 30 を超えるデータベースは、テーブル定義書を `wiki/design/database/<スキーマ>.<テーブル>.md` に分ける
- データベースが複数あれば `wiki/design/database/<出どころ>/` に分ける

### インフラ構成の補足

- IaC が意図する構成を載せる。実環境には接続しないので、ページの内容は実環境の状態ではない

### ビルドとリリースの補足

- Makefile、Dockerfile、`.goreleaser.yaml` があれば、ビルドの手順の節に、ターゲット、ステージ、リリースの対象と配布先を載せ、どのジョブが呼ぶかを結ぶ
- タグは解析時のクローンにあるものだけを読む。CI では `actions/checkout` に `fetch-depth: 0` を指定する

### テスト設計の補足

- テストを持つパッケージのページにも節を置き、テスト関数の種類ごとの数、呼ぶ本体の関数、テーブル駆動テストのケースの数、`t.Parallel`、`testdata`、代替実装を載せる
- テストの方針は、README、CONTRIBUTING、`docs/` のテストに触れる見出しの節に書かれている場合だけ、その節を出典にして載せる
- LLM は、テーブル駆動テストのケースと本体の分岐を照合し、境界値、異常系、通らないように見える分岐を判断する

### 補助のファイル

- `wiki/.evidence.json`：根拠の一覧
- `wiki/.diagrams.json`：図の補助データ

## LLM を使う生成

`--no-llm` を外すと、ファイル、パッケージ、モジュールの要約を LLM に書かせ、ページに組み込む。
要約の段落の末尾には「根拠：」（英語では `Evidence:`）として、根拠にした宣言やファイルのソースへのリンクが付く。

### Claude Code の呼び出し

- repowiki は `claude -p` を子プロセスとして呼ぶだけで、認証情報を読み書きしない
- 既定では `--safe-mode` を付け、利用者の CLAUDE.md、スキル、フック、MCP サーバを読み込ませない
- 確認した Claude Code の版は 2.1.317 で、`--safe-mode` を持たない古い版では動かない

### 認証の選び方

認証は、利用者がログインした `claude` か、環境変数 `ANTHROPIC_API_KEY` のどちらかをそのまま使う。

| 認証 | 向いている場合 | 上限の管理 |
| --- | --- | --- |
| ログイン | 小さなリポジトリ、手元での試用 | 使用率が `--usage-limit` に達したら止まる |
| API キー | 大きなリポジトリの初回、CI | repowiki が呼び出しごとに `claude` へ渡す費用の上限（`--max-budget-usd`） |

ログインで動かした呼び出しは、対話で使う場合と同じサブスクリプションの利用上限から差し引かれる。
千ファイル規模のリポジトリの初回は数百回以上の呼び出しになり、上限を使い切るおそれがある。

規約と上限の扱いは、2026 年 11 月に確認したもの（[LLM の使い方](docs/design/llm.md)の「手元での認証と利用規約」）である。
扱いは変わりうるので、使う前に Anthropic の最新の案内を確かめてほしい。

### LLM のフラグ

| フラグ | 意味 |
| --- | --- |
| `--concurrency` | 同時に動かす `claude` の数（既定 4） |
| `--user-settings` | 利用者の `~/.claude` の設定（CLAUDE.md、スキル、フック）を読み込ませる（`--safe-mode` を付けない）。CLAUDE.md を変えても既存の要約は作り直されない |
| `--usage-limit` | 止める使用率の百分率（1〜100、既定 50） |
| `--allow-credits` | 使用率で止めず、上限を超えた分は usage credits（従量課金）で続ける |

### 利用上限で止まったとき

ログインで動かすと、`rate_limit_event` から読んだ使用率が `--usage-limit` に達した時点で、新しい呼び出しを始めずに止まる。

- ページを書き出さず、終了コード 3 で終わる
- 済んだ要約は `.repowiki/cache/` に残る。上限がリセットされたあとにもう一度 `generate` を実行すれば、続きから再開できる
- あいだに repowiki や Go のパッチ版を上げても、キャッシュはそのまま使える。作り直しになるのは、プロンプトを変えた種類の要約と、Go のマイナー版を上げた場合である
- 止まる時点で実行中だった呼び出し（最大で `--concurrency` の数）の分だけ、使用率は閾値を超える。その呼び出しが失敗しても、再試行はしない
- ログに出る呼び出しの数と費用には、失敗した呼び出しの分も含まれる
- API キーで動かす場合は使用率が流れないので、この判定は行わない

### 失敗したとき

| 失敗 | 振る舞い | 終了コード |
| --- | --- | --- |
| 呼び出しの失敗 | 2 回まで再試行し、なお失敗した要約は欠けたものとしてページに書く | 4 |
| 認証の失敗（ログインの期限切れ、未ログイン、無効な API キー） | 再試行せず、最初の失敗で新しい呼び出しを止め、ページを書き出さない | 1 |

終了コードは、0 が成功、1 がページを書かなかった失敗、2 がフラグや設定ファイルの誤り、3 が利用上限で止まったこと（ページは書かない）、4 が一部の呼び出しに失敗したがページは書いたことを示す。
v1.1.1 までは、一部の呼び出しの失敗も 1 だった。

ログインの失敗であれば、`claude auth login` でログインし直して同じコマンドを流すと、済んだ要約はキャッシュから続きになる。

### モデルと費用

呼び出しの大半はファイル要約とパッケージ要約なので、費用はほぼ `summary` のモデルで決まる。

- `summary` を `claude-haiku-5-5` にすると、ファイル要約 1 件の費用は既定の Sonnet 5.6 の 20 分の 1 ほどになる（定価換算）。ただし、ソースと食い違う重い誤りは 1 件あたり 0.16 個から 0.35 個に増える（repowiki 自身のファイル要約 40 件で測った結果）
- Haiku ではパッケージ要約も浅くなり、それを入力にするモジュール要約にも影響する（標準ライブラリの `encoding/csv` で読み比べた結果）
- `page` のモデルが書くのはモジュール要約とコンポーネントの説明などで、一つのリポジトリで数回なので、変えても費用はあまり変わらない

### 機能別リファレンス

次の三つを LLM に機能へ束ねさせ、`.repowiki/features.yaml` に固定する。

- 入口（CLI のコマンドとフラグ、HTTP のエンドポイント、gRPC のサービス）
- 設定のキー
- 公開 API の宣言（`main` でも `internal` の配下でもないパッケージの公開された関数と型）

機能ごとに `wiki/reference/<slug>.md` を作り、一覧を `wiki/reference/index.md` に置く。

- 目的、使い方、設定項目、例、注意点のうち、根拠のある節だけを書く
- 設定項目の表のキー、型、既定値は事実から書き、意味の列だけが LLM の判断になる
- 例のコードは、`Example` 関数のソース、`testdata` の設定ファイル、文書のコードブロックをそのまま載せる（`Example` 関数は実行しない）

#### features.yaml の編集

- 生成では一覧に新しい対象を足すだけで、既存の機能の members と title、手で書き換えた内容は変えない
- members にはパッケージの ID も書け、そのパッケージの公開された関数と型すべてを指す
- `excluded` に書いたノードは `check` で報告しない
- 機能とコンポーネントの title は、用語集として機能別リファレンスとコンポーネントの説明のプロンプトに渡る。title を一つ変えると、それらの呼び出しがすべて作り直される
- `--frozen` では書き換えず、一覧にない対象を `wiki/reference/unsorted.md` に載せる

#### モジュールごとの分割

モジュールが複数あり、モジュールごとに独立したバージョンのタグでリリースされていれば、`wiki/reference/<モジュールパス>/` に分ける。
判定に使うのは、Go のモジュールのバージョンのタグ（ルートのモジュールは `vX.Y.Z`、サブディレクトリのモジュールは `<ディレクトリ>/vX.Y.Z`）だけである。
`app/1.0.0` のような、モジュールと対応しない接頭辞のタグは、分割には使わず `design/release.md` に載せる。
初めて分けた回は、URL が変わったページの一覧をログに出す。

## 設定

設定は、対象のリポジトリの `.repowiki/config.yaml` に書く。
コマンドラインと両方で指定した場合は、コマンドラインの指定が優先される。
LLM を使う初回の生成でこのファイルがなければ、`language: en` の行を書いて作る。

```yaml
# 解析とページ
goos: linux
goarch: amd64
pkgsite: auto
pkgsite_pseudo_version: false  # タグのないコミットでも疑似バージョン付きで pkg.go.dev にリンクする
infer_foreign_keys: false      # 列名（customer_id など）から推定した外部キーを ER 図に点線で描く
sequence_max_depth: 5          # シーケンス図で入口から辿る呼び出しの深さ
diagram_max_nodes: 30          # 図のノードの数の上限
callgraph: vta                 # 呼び出しグラフの作り方（vta か cha）。キャッシュキーに入るので、リポジトリで固定するとよい

# LLM
language: ja                   # 生成する文書の言語（既定 en）
instructions: 常体で書く       # すべての呼び出しのプロンプトに含める生成の指示
models:
  summary: claude-sonnet-5-6   # ファイル要約とパッケージ要約
  page: claude-opus-5-5        # モジュール要約とそれ以外
file_page_lines: 400           # これを超える行数のファイルは独立したページにする
file_page_decls: 20            # これを超える宣言を持つファイルも独立したページにする
concurrency: 4                 # 同時に動かす claude の数
usage_limit: 50                # 止める使用率の百分率（1〜100）
```

`--allow-credits` と `--user-settings` は設定ファイルに書けない。従量課金に進むかと、`~/.claude` を読ませるかは、実行する人がそのたびに決めるからである。`allow_credits` が書かれていれば、警告して無視する。

### 生成する文書の言語

`language` は、LLM が書く本文と、repowiki が書く固定の文言（見出し、表の列名、決まった文、HTML のラベル、`.repowiki/` の一覧のコメント）の言語を決める。
固定の文言は日本語と英語だけを用意しており、`ja` と、`ja-JP` や `ja_JP` のように `ja-` か `ja_` で始まる値では日本語、それ以外の値では英語になる。
一覧のコメントは、`generate` が次にその一覧を書き換えるときに変わる。

v1.2.0 までは、固定の文言は `language` によらず日本語だった。
`language` が `ja` でない wiki をそれより後の版で生成し直すと、見出しと列名が英語になり、見出しから作られるアンカーも変わる。
見出しへ外からリンクしている場合は、リンクを直す必要がある。
この回は、プロダクト概要と、文書のコード例を載せた機能の説明も LLM に書き直させる。ページの題やコード例のラベルがプロンプトに入っているためである。
`language: ja` の wiki では、固定の文言はこの変更の影響を受けない。

### コミットするファイル

`.repowiki/cache/` は `.repowiki/.gitignore` で無視される。次のファイルはコミットしておく。

| ファイル | 内容 |
| --- | --- |
| `config.yaml` | 設定 |
| `components.yaml` | LLM がパッケージを束ねたコンポーネント |
| `features.yaml` | LLM が束ねた機能 |
| `domain.yaml` | LLM が選んだドメインの型 |
| `pages.yaml` | 独立したページにしたファイル、テーブルごとのページに分けたデータベース（`split_databases`）、モジュールごとに分けた機能別リファレンス（`split_reference`）の記録。閾値を下回っても分けたまま出す |

## 生成した文書の検査

`check` は、生成済みの文書を現在のリポジトリに照らして検査する。
LLM は呼ばないので、Claude Code も認証情報もない CI で動く。

### 報告の種類

| 報告 | 終了コード |
| --- | --- |
| リンクの行がずれた | 0（ほかの報告がない場合） |
| 根拠のノードが消えた | 1 |
| 根拠の内容が変わった（古くなった可能性がある） | 1 |
| 本文中の識別子が根拠の近くに見つからない | 1 |
| 手で書き換えたか消した | 1 |
| 一覧にない記述を足した | 1 |
| 入口、設定のキー、公開 API がどのページにも載っていない | 1 |

最後の報告は、出力に機能別リファレンス（`reference/`）があるときだけ検査し、`features.yaml` の `excluded` に書いたノードは対象にしない。
`--format json` を付けると、機械可読の形で出る。

### CI で検査する

手元で `generate` した出力をコミットし、CI では `check` だけを走らせる。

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

### 入力と出力

- 読むのは Markdown のページ、`.evidence.json`、`.diagrams.json` だけで、リポジトリの解析も LLM の呼び出しもしない
- wiki の出力先のファイルは書き換えない
- `site/` には、ページごとに `.md` を `.html` に替えたパスの HTML、すべてのページへの目次（プロダクト概要と同じ順に並べる）を持つ `index.html`、同梱の Mermaid と閲覧用の JavaScript と CSS（`assets/`）ができる
- 外部の資源は読まないので、`file://` で開いても図が描ける

### 図と本文の表示

- 図は、ホイールでの拡大縮小、ドラッグでの移動、元の表示に戻す操作ができる
- ノードをクリックすると、ソースと説明のページへのリンクが出る
- フローチャート、クラス図、ER 図では、選んだノードから 1 辺か 2 辺で辿れる範囲だけを描き直せる
- 本文のブロックには、LLM の判断、文書の記載、一覧にない記述（`.evidence.json` に記録のない記述）の印が付く
- LLM の判断と文書の記載の印、色の線、文末の根拠のリンクの列は、上の帯の「印と根拠を表示」で見せるか隠すかを切り替える。既定では隠し、選んだ状態はブラウザの localStorage に保存して、ほかのページにも効かせる。一覧にない記述の印は、切り替えによらず常に見せる
- 一覧にない記述と、`.diagrams.json` の記録と食い違う図は、ページのパスと件数を標準エラーに出す（終了コードは 0）

### html のフラグ

| フラグ | 意味 |
| --- | --- |
| `--out` | 生成済みの wiki の出力先（必須）。`.evidence.json` がなければ終了コード 1 |
| `--dest` | HTML の出力先（必須）。空のディレクトリか、前に `html` が書き出したディレクトリ（目印 `.repowiki-html` がある）だけを受け付け、前回書き出して今回作らなかったファイルを消す |
| `--source-url` | ソースへのリンクを、リポジトリのルートからのパスをこの URL の後ろにつないだリンクにする（`http://` か `https://` で始める）。省略すると、HTML の出力先からの相対リンクにする |

### GitHub Pages に置く

コミットした wiki から HTML を書き出して配備するワークフローは、次のように書ける。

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
- シーケンス図は、既定の深さ 5 では矢印が多くなりすぎて読めないことがある。その場合は `.repowiki/config.yaml` の `sequence_max_depth` を 3 にすると小さくなる
- 見出しや表の列名などの固定の文言は、日本語と英語だけがある。`language` がほかの言語なら、LLM の本文はその言語になり、固定の文言は英語になる
- CI で API キーや長期トークンを使って `generate` を動かす構成は確かめていない。CI では `check` と `html` を使う
- 質問応答（埋め込み検索とグラフ探索の併用）は作らない
- 実体がリポジトリの外にあるファイル（外を指すシンボリックリンク）は、文書、SQL、IaC、CI の定義、要約に渡すソースのどれとしても読まない。見つけたリンクはパスを示して警告する。リポジトリの中を指すリンクは読む
- 閲覧用の HTML では、`http`、`https`、`mailto` 以外のスキームのリンク（`javascript:` など）はリンクにせず、文字として出す

## 開発

### ビルドとテスト

```bash
go build ./...
go test ./...
```

テストの層、生成結果のスナップショット、受け入れテストの承認、テストの強さの計測は [docs/testing.md](docs/testing.md) に書いた。
ブランチ、コミット、マージ、タグの扱いは [docs/branching.md](docs/branching.md) に書いた。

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
- CI（`.github/workflows/ci.yml` の `secrets`）も、push と PR のたびに増えたコミットを `.gitleaks.toml` で検査する。フックを入れていない環境からのコミットもここで止まる。`.gitleaks.local.toml` は CI にないので、個人固有のルールは手元のフックで守る

### 脆弱性の検査

[govulncheck](https://go.dev/doc/security/vuln/) も `go tool` でピン留めしている。依存と標準ライブラリの既知の脆弱性のうち、実際に呼んでいるものを報告する。

```bash
go tool govulncheck ./...
```

CI は、push と PR のたびと、週に一度（月曜 0:00 UTC）、これを実行する。脆弱性はコードを変えなくても後から公表されるからである。
あわせて、CodeQL（`.github/workflows/codeql.yml`）が Go のコードとワークフローを解析し、Dependabot（`.github/dependabot.yml`）が依存と action の更新を週に一度提案する。
ワークフローの action はコミットの SHA で固定し、行末のコメントに版を書いている。

### コードの構成

| パッケージ | 役割 |
| --- | --- |
| `cmd/repowiki` | CLI の入口。フラグを読んで pipeline を呼び、結果と警告を表示する |
| `internal/pipeline` | generate と check の手順。処理の流れの工程を順に呼ぶ |
| `internal/graph` | 言語に依存しないコード構造グラフ。言語ごとの解析器はこの型に変換する |
| `internal/analyze/golang` | Go のリポジトリを型情報付きで読み、構造グラフに変換する |
| `internal/output/render` | 構造グラフからページを組み立て、Markdown と根拠の一覧 `.evidence.json`、図の補助データ `.diagrams.json` を書き出す |
| `internal/output/htmlview` | 生成済みの wiki から、図を操作できる閲覧用の静的な HTML を書き出す（`html`）。Mermaid を同梱する |
| `internal/analyze/golang/tests` | テスト関数（`Test`、`Benchmark`、`Fuzz`、`Example`）、テスト関数が呼ぶ本体の関数、`t.Parallel`、`testdata` の参照、テーブル駆動テストのケース、テスト用の代替実装を構造グラフに入れる。`--with-coverage` のときだけ `go test -coverprofile` を実行する |
| `internal/analyze/golang/entry` | HTTP、CLI、gRPC の入口と設定のキー、参照している外部パッケージの宣言を検出する |
| `internal/graph/registry` | LLM が束ねた単位（`.repowiki/components.yaml` など）の読み書き |
| `internal/output/verify` | 生成済みの文書を現在のリポジトリに照らして検査する（`check`） |
| `internal/analyze/ci` | GitHub Actions のワークフロー、ジョブ、ステップ、ジョブの依存、トリガーと、Makefile、Dockerfile、GoReleaser の設定を構造グラフに入れ、ステップから呼ぶビルドの設定へ辺を張る |
| `internal/analyze/vcs` | 解析時のクローンにある git のタグを構造グラフに入れる |
| `internal/analyze/docs` | リポジトリ内の Markdown を見出しごとの節として構造グラフに入れる |
| `internal/analyze/infra` | Terraform、Kubernetes のマニフェスト（Kustomize の overlay を含む）、Compose、Helm のチャートのリソースと参照を構造グラフに入れる。外部のモジュールは展開せず、Helm のテンプレートは描画しない |
| `internal/analyze/apidef` | リポジトリ内の OpenAPI 定義（OpenAPI 3 と Swagger 2）と `.proto` のオペレーションとメソッドを構造グラフに入れ、コードから検出したエンドポイントと gRPC のサービスに結ぶ。外部の `$ref` は辿らない |
| `internal/analyze/sql` | PostgreSQL と MySQL（MariaDB を含む）のマイグレーション（golang-migrate、goose）、スキーマ定義、ORM のモデルからテーブル、列、インデックス、外部キーを組み立てる |
| `internal/generate/designdoc` | 設計書（`design/` の下）のページを組み立てる |
| `internal/generate/testdesign` | パッケージのページのテスト設計の節と、設計書「テスト設計」（`design/testing.md`）を組み立てる |
| `internal/generate/reference` | 入口、設定のキー、公開 API を束ねた機能ごとの機能別リファレンス（`reference/` の下）のページを組み立てる |
| `internal/platform/llm`、`internal/platform/llm/claudecode` | LLM の呼び出しと、Claude Code を子プロセスとして呼ぶ実装 |
| `internal/generate/summarize` | ファイル、パッケージ、モジュールの要約を依存の下流から順に作る |
| `internal/platform/cache` | 要約のキャッシュ（`.repowiki/cache/`） |
| `internal/platform/config` | 解析対象のリポジトリに置く `.repowiki/config.yaml` の読み取り |
| `internal/platform/workspace` | 解析対象のリポジトリの `.repowiki/` の読み書き。repowiki が書き戻すファイルの一覧を持つ |
| `internal/platform/i18n` | repowiki が書く固定の文言の英語の対訳。日本語の文言をキーにして引く |

設計の判断と未決事項は [docs/design/](docs/design/README.md) にまとめている。

## ライセンス

[MIT License](LICENSE) で公開する。
同梱の Mermaid も MIT License である（[LICENSE.mermaid](internal/output/htmlview/assets/LICENSE.mermaid)）。
