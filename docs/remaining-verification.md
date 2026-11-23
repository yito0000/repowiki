# 実装途中の change の残作業の手順

実装を終えた八つの change に、確認のタスクが 21 件残っている。
どれもコードを書き足せば終わるものではなく、実際の `claude` で生成するもの、公開リポジトリで測るもの、GitHub の表示を目で見るものに分かれる。
前の版のこの手順書で扱った五つの change（add-llm-summaries ほか）は、2026-11-18 までに確認を終えてアーカイブした。
LLM を使うタスクは、そのとき 7.1〜7.6 で行ったのと同じく、ログインした `claude` で流し、サブスクリプションの枠を使う。

対象のリポジトリは、一つで複数の change を確かめられるものを選んだ。

| 対象 | 確かめる change とタスク | LLM | 目視 |
| --- | --- | --- | --- |
| このリポジトリ自身 | feature-reference 5.1、build-and-release 5.1〜5.3、test-design 5.1 の一部 | 使う | 手元 |
| `ThreeDotsLabs/wild-workouts-go-ddd-example` | api-spec 3.1、domain-model 4.1（業務アプリケーション）・4.2、usecase 3.1・3.2 | 使う | GitHub（usecase 3.1） |
| `google/uuid` | feature-reference 5.2、domain-model 4.1（ライブラリ） | 使う | 手元 |
| 標準ライブラリの `encoding/csv` | test-design 5.1 の一部、5.2 | 使う | 手元 |
| `GoogleCloudPlatform/microservices-demo` | infrastructure 4.1・4.2 | 使わない | GitHub（4.2） |
| PostgreSQL のマイグレーションを持つ六つのリポジトリ | db-design 4.1〜4.4 | 使わない | 手元 |

wild-workouts は、chi のサーバ、OpenAPI 定義、`.proto`、Terraform を一つのリポジトリに持ち、ドメイン駆動設計の例として書かれている。
API 仕様、ドメインモデル、ユースケースを同じ出力で読み比べられるので、一つ目の公開リポジトリに選んだ。
microservices-demo は、Kubernetes のマニフェスト、Kustomize の overlay、Helm のチャート、Terraform をそろえて持つ。

## 準備

コマンドは Git Bash で動かす前提で書いた。
作業場所は前回と同じ `/d/repowiki-work` を使う。GitHub CLI の clone（`large`）や go-base（`chi-app`）はそのまま残っている。

```bash
cd /d/github/repowiki
export WORK=/d/repowiki-work
go build -o "$WORK/repowiki.exe" ./cmd/repowiki
```

`go run` はプログラムの終了コードを 1 に変えてしまうので、利用上限で止まったこと（終了コード 3）を見分けるためにバイナリを使う。

公開リポジトリは浅く clone し、解析に要る依存を先にダウンロードしておく。repowiki 自身は依存をダウンロードしない。
wild-workouts は `go.work` で六つのモジュールをまとめているので、モジュールごとに `go mod download` を流す。

```bash
git clone --depth 1 https://github.com/ThreeDotsLabs/wild-workouts-go-ddd-example "$WORK/workouts"
(cd "$WORK/workouts" && for m in . internal/common internal/trainer internal/trainings internal/users tools/c4; do (cd "$m" && go mod download); done)
git clone --depth 1 https://github.com/google/uuid "$WORK/uuid"
(cd "$WORK/uuid" && go mod download)
git clone --depth 1 https://github.com/GoogleCloudPlatform/microservices-demo "$WORK/msdemo"
```

clone したコミットは、結果を design.md に書くときに添えるので控えておく（`git -C "$WORK/workouts" rev-parse --short HEAD`）。

### LLM を使う回の進め方

流す前に、`claude` のログインが生きているかを確かめる。
前回から日が空くと OAuth のセッションが切れていることがあり、その状態で流すと、すべての呼び出しが認証の失敗になる（2026-11-20 に一度起きた）。

```bash
claude auth status   # "loggedIn": true になっていること
claude auth login    # false なら、ブラウザでログインし直す
```

どの対象でも、生成の最初のログに「キャッシュにない呼び出しの数」が出る。
呼び出しが始まる前の行なので、想定より多ければその時点で Ctrl+C で止めてよい。
このリポジトリ自身は、前回の要約がキャッシュに残っているが、コードを変えたファイルの要約と、今回足した段階（機能、ドメインの型、ユースケース、規則、テスト設計、エンドポイント）の分が新たに呼ばれる。
前回のこのリポジトリの初回は 58 回（API 換算で約 4.5 ドル）だった。今回はパッケージが増えたので、それより多くなるはずである。

上限で止まった回は、ログの最後の行のリセットの時刻を過ぎてから同じコマンドを流せば、続きから再開する。
前回の 7.3 と同じく、止まったら待って流し直すループにしておくと手がかからない。

```bash
run_until_done() {  # 使い方: run_until_done <対象> <出力先> <ログの名前>
  while :; do
    log="$WORK/$3-$(date +%m%d-%H%M).log"
    start=$SECONDS
    "$WORK/repowiki.exe" generate "$1" --out "$2" --usage-limit 50 2>&1 | tee "$log"
    code=${PIPESTATUS[0]}
    echo "elapsed $((SECONDS - start))s exit=$code" | tee -a "$log"
    [ "$code" -eq 3 ] || break
    reset=$(grep -oE 'resets at [0-9T:Z-]+' "$log" | tail -1 | cut -d' ' -f3)
    [ -n "$reset" ] || break
    wait=$(( $(date -d "$reset" +%s) - $(date +%s) + 300 ))
    echo "waiting until $reset (+5 min)"
    sleep $(( wait > 0 ? wait : 300 ))
  done
}
unset ANTHROPIC_API_KEY
```

初回に、対象のリポジトリの `.repowiki/config.yaml` が `language: en` で作られる。
あとで言語を変えると要約がすべて作り直しになるので、日本語で読みたい対象は、先に `language: ja` の一行だけを書いた `config.yaml` を置いてから流す。

```bash
mkdir -p "$WORK/workouts/.repowiki" && echo "language: ja" > "$WORK/workouts/.repowiki/config.yaml"
```

## このリポジトリ自身（feature-reference 5.1、build-and-release 5.1〜5.3、test-design 5.1）

build-and-release 5.1 は「GitHub Actions のワークフローを足した状態」で生成する。
このリポジトリにはまだワークフローがないので、確認のあいだだけ次のファイルを置く（コミットしない）。

```bash
mkdir -p .github/workflows
cat > .github/workflows/ci.yml <<'YAML'
name: ci
on:
  push:
    branches: [main]
  pull_request:
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - run: go vet ./...
      - run: go test ./...
YAML
```

5.3 の「タグを根拠にする記述」を確かめるには、タグが一つ要る。
このリポジトリにはタグがないので、手元だけの軽量タグを付けておき、終わったら消す。

```bash
git tag v0.0.0-verify
run_until_done . "$WORK/self-wiki-2" self
"$WORK/repowiki.exe" check . --out "$WORK/self-wiki-2"; echo "check exit=$?"
```

読むところは三つある。

- **feature-reference 5.1**：`check` が `not on any page` を一件も出さなければ、`generate` と `check` のフラグはすべてどれかの機能のページに載っている。あわせて `$WORK/self-wiki-2/reference/index.md` から機能のページを開き、機能の名前が使う人から探せる名前になっているかを見る
- **build-and-release 5.1〜5.3**：`design/build-deploy.md` と `design/release.md` が書き出されていること。二つのページの LLM の段落に、ワークフローや文書に書かれていないこと（推測）が混ざっていないか。`check` がタグと文書の節を根拠にする記述で報告を出さないこと
- **test-design 5.1**：`design/testing.md` と、パッケージのページの「テスト設計」の節があること

終わったら、置いたファイルとタグを消す。

```bash
rm -r .github
git tag -d v0.0.0-verify
```

## wild-workouts（api-spec 3.1、domain-model 4.1・4.2、usecase 3.1・3.2）

```bash
run_until_done "$WORK/workouts" "$WORK/workouts-wiki" workouts
```

Go のファイルは約 100 なので、呼び出しは前回の GitHub CLI（825 回）よりずっと少なく、このリポジトリ自身と同じくらいの規模の見込みである。

読むところは次のとおり。

- **api-spec 3.1**：`design/api.md` の「API 定義にだけあるもの」の節が、OpenAPI のオペレーションのうちコードと結べなかったものである。逆に、HTTP の表で入出力の列が LLM の判断になっている行が、コードにだけあるエンドポイントである。両方の数と、結べなかった理由（パスの前置き、生成コードのルータの登録のしかたなど）の見当を書き留める
- **domain-model 4.1・4.2**：`design/domain-model.md` が書き出され、選ばれた型（`.repowiki/domain.yaml`）が、トレーニングや予定のようなドメインの概念になっているか。ハンドラの入出力の型や、技術的な補助の型が混ざっていないか
- **usecase 3.2**：`design/usecases.md` の説明に、点線の矢印（候補の呼び出し）の先のどの実装が呼ばれるかを言い切った記述がないか

usecase 3.1 は GitHub の表示で見る（後述）。

## google/uuid（feature-reference 5.2、domain-model 4.1）

```bash
run_until_done "$WORK/uuid" "$WORK/uuid-wiki" uuid
```

入口も設定のキーも持たないライブラリなので、機能別リファレンスは公開 API の宣言だけで束ねられるはずである。

- **feature-reference 5.2**：`reference/index.md` の機能の名前が、使う人から探せる名前（「UUID の生成」「文字列からの読み取り」のようなもの）になっているか
- **domain-model 4.1**：ライブラリなので、`design/domain-model.md` が作られないか、作られても中心の型が一つか二つに留まるのが期待どおりである。何が選ばれたかを書き留める

## encoding/csv（test-design 5.1、5.2）

標準ライブラリのパッケージは単独の `go.mod` を持たないので、テストを含めてファイルを一時的なモジュールに写す。
前回の `models-csv` はテストを含まないので、別のディレクトリにする。

```bash
rm -rf "$WORK/csv-tests" && mkdir -p "$WORK/csv-tests"
cp "$(go env GOROOT)/src/encoding/csv/"*.go "$WORK/csv-tests/"
(cd "$WORK/csv-tests" && go mod init example.com/csv && go mod edit -go="$(go env GOVERSION | sed 's/^go//')")
run_until_done "$WORK/csv-tests" "$WORK/csv-tests-wiki" csv
```

`reader_test.go` は、大きなテーブル駆動テストを持つ。

- **test-design 5.1**：終了コード 0 で、`design/testing.md` とパッケージのページの「テスト設計」の節があること
- **test-design 5.2**：「ケースと分岐」の判断を、`reader_test.go` のケースと `reader.go` の分岐に照らして読む。境界値や異常系の指摘がケースの事実と合っているか、「通らないように見える分岐」が本当にどのケースからも通らないか

## microservices-demo（infrastructure 4.1・4.2）

インフラ構成のページは事実だけで組み立てられるので、LLM を使わずに生成する。
Go のサービスは `src/` の下のモジュールに分かれているが、依存をダウンロードしていなくても IaC の解析は進む。Go の解析が依存の不足で止まる場合は、`src/frontend` などで `go mod download` を流してから生成し直す。

```bash
"$WORK/repowiki.exe" generate "$WORK/msdemo" --out "$WORK/msdemo-wiki" --no-llm; echo "exit=$?"
```

- **infrastructure 4.1**：終了コード 0 で `design/infrastructure.md` が書き出されること

4.2 は GitHub の表示で見る（次の節）。

## GitHub の表示で見るもの（infrastructure 4.2、usecase 3.1）

Mermaid の図は GitHub でしか同じ見た目にならないので、手元のエディタのプレビューでは判断できない。
GitHub で目で見るのは、次の二つである。

- **infrastructure 4.2**：microservices-demo の `design/infrastructure.md` のネットワーク構成図。文字が読めるか、線が追えるかを見て、読めなくなる境目（リソースの数、入れ子の深さ）の見当を書き留める
- **usecase 3.1**：wild-workouts の `design/usecases.md` のシーケンス図。参加者の多い図が横に広がって読めなくなっていないか、深さの上限 5 で足りているか（浅すぎて肝心の処理が「以下省略」に隠れていないか）を見る

前回と同じく、私用の非公開リポジトリに出力だけを push して見る。

```bash
for d in msdemo-wiki workouts-wiki; do
  (cd "$WORK/$d" && git init -q && git add . && git commit -qm preview && gh repo create "repowiki-preview-$d" --private --source . --push)
done
```

見終わったリポジトリは `gh repo delete repowiki-preview-msdemo-wiki` のように消してよい（削除には `gh auth refresh -s delete_repo` が要る）。

## PostgreSQL のマイグレーション（db-design 4.1〜4.4）

評価のスクリプトは `scripts/eval/ddl/` にある（2026-11-19）。
対象のリポジトリのマイグレーションかスキーマ定義を、使い捨てのコンテナの PostgreSQL 17 に順に適用し、カタログから読んだテーブルの形を正解にする。
それを repowiki のパーサが組み立てたテーブルと比べ、列、型、NULL の可否、既定値、主キー、一意制約、外部キー、CHECK 制約の数、インデックスのどれかが食い違うテーブルと、組み立てなかったテーブルを「形を誤ったテーブル」として数える。
PostgreSQL に適用できなかった出どころ（拡張が足りないなど）は、正解が作れないので割合から外し、理由を表に出す。

Podman の仮想マシン（`podman-machine-default`）は 2026-11-19 に作った。PC を再起動したあとは `podman machine start` だけを流す。初めての環境では、最初の一回だけ仮想マシンを作って起動する。
`podman machine init` は Linux のイメージをダウンロードし、WSL のディストリビューションとして登録する。

```powershell
podman machine init
podman machine start
```

スクリプトはコンテナを自分で起動し、終わったら止める（`--rm` で消える）。初回だけ `docker.io/library/postgres:17` のイメージをダウンロードする。
まず一つのリポジトリで動くことを確かめる（4.1）。shiori では 2026-11-19 に、PostgreSQL 向けの 5 テーブルすべてが正解と一致した。

```bash
git clone --depth 1 https://github.com/go-shiori/shiori "$WORK/ddl/shiori"
go run ./scripts/eval/ddl -v "$WORK/ddl/shiori" 2>&1 | tee "$WORK/ddl-shiori.log"
```

表の `wrong` が形を誤ったテーブルの数、`rate` がその割合である。`-v` を付けると、テーブルごとに食い違った列と観点が出る。
同じリポジトリにマイグレーションのディレクトリが複数（MySQL、SQLite、PostgreSQL など）あると、repowiki はそれぞれを別の出どころとして読む。
PostgreSQL 向けでない出どころは適用に失敗して `not applied` の行になるので、PostgreSQL の行だけを見ればよい。

4.2 の対象には、PostgreSQL のマイグレーションの `.sql` をリポジトリに持つことを確かめた次の六つを使う。

| リポジトリ | マイグレーションの形 |
| --- | --- |
| `go-shiori/shiori` | golang-migrate（`internal/database/migrations/postgres/`） |
| `usememos/memos` | 版ごとのディレクトリ（`store/migration/postgres/`） |
| `openfga/openfga` | goose（`assets/migrations/postgres/`） |
| `hatchet-dev/hatchet` | goose（`cmd/hatchet-migrate/migrate/migrations/`、280 ファイル。PostgreSQL だけを使う） |
| `authelia/authelia` | 独自の命名（`V0001.*.up.sql`） |
| `knadh/listmonk` | スキーマ定義の一ファイル（`schema.sql`） |

memos と authelia は、repowiki が読む形（golang-migrate、goose、スキーマ定義）に当てはまらない命名なので、読めずに飛ばされるかどうか自体が確かめる対象になる。

```bash
for r in go-shiori/shiori usememos/memos openfga/openfga hatchet-dev/hatchet authelia/authelia knadh/listmonk; do
  [ -d "$WORK/ddl/${r#*/}" ] || git clone --depth 1 "https://github.com/$r" "$WORK/ddl/${r#*/}"
done
go run ./scripts/eval/ddl -v -json "$WORK/ddl-eval.json" "$WORK"/ddl/* 2>&1 | tee "$WORK/ddl-eval.log"
```

最後の `total` の行が全体の割合で、その下に観点ごとの食い違ったテーブルの数が出る。
既定値や型の食い違いには、書き方の違い（`now()` と `CURRENT_TIMESTAMP` など）をそろえきれていないものが混ざりうる。数の多い観点は `-v` の詳細を見て、パーサの誤りか、比較の側のそろえ方の不足かを見分ける。
4.2 と 4.3 は 2026-11-20 に済んだ。173 テーブルのうち 6（3.5%）の形を誤り、5% 以下なので差し替えないと決めた（結果と誤りの原因は add-db-design の design.md）。
hatchet は途中に Go のマイグレーションを挟むので、スクリプトは適用できなくなったファイルの手前までを両方の側で比べる（表の `first N of M files`）。
残る 4.4（ページを分けるテーブル数 15 の妥当さ）は、テーブルの多い hatchet の出力を読んで決める。

```bash
"$WORK/repowiki.exe" generate "$WORK/ddl/hatchet" --out "$WORK/hatchet-wiki" --no-llm
```

`design/database.md` と、テーブルごとに分かれた `design/database/*.md` を開き、一覧のページから目的のテーブルを探しやすいか、分けずに一つのページのほうが読みやすい規模はどこまでかを見る。

## 結果を記録したあと

各対象のログ（`$WORK/*.log`）、出力のディレクトリ、目視で気づいたことを渡してもらえれば、design.md への記録、tasks.md のチェック、それに伴う修正（シーケンス図の上限の追加など）はこちらで行う。
すべてのタスクが閉じた change から順にアーカイブする。
