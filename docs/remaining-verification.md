# 実装途中の change の残作業の手順

実装途中の五つの change に残っているタスクは、合わせて 11 件ある（当初の 14 件のうち、add-llm-summaries の 1.1〜1.3 は 2026-11-09 に済んだ）。
どれも、コードを書き足せば終わるものではない。
実際の `claude` で確かめるもの、公開リポジトリで測るもの、GitHub の表示を目で見るものに分かれる。
タスクの番号は、2026-11-10 に tasks.md を `openspec/config.yaml` の規則に合わせて分けたあとのものである。
各 change の最後に足した「テストの確認」のグループ（`go vet`、`go test`、`--no-llm` での自己生成）は、この手順書では扱わない。
計測や一覧の書き出しに要るテストは、ビルドタグを付けたときだけ動く形で用意した（2026-11-09）。

| change | タスク | やること | 種類 | 費用 |
| --- | --- | --- | --- | --- |
| add-llm-summaries | 7.1、7.2 | このリポジトリで生成し、根拠のリンクと二回目の差分を確かめる | コマンドと目視 | サブスクリプションの枠 |
| add-llm-summaries | 7.3 | 千ファイル規模のリポジトリで回数、時間、費用を測る | コマンド（数日に分ける） | サブスクリプションの枠 |
| add-llm-summaries | 7.4 | モデルの組み合わせを変えて出力を読み比べる | コマンドと目視 | 中くらい |
| add-llm-summaries | 7.6 | 利用上限で止まった生成を、リセット後に続きから再開できるかを確かめる（止まることは 7.5 で確かめた） | コマンド | サブスクリプションの枠 |
| add-architecture-design | 1.4 | 百パッケージを超えるリポジトリで SSA と VTA を測る | コマンド | なし |
| add-architecture-design | 4.1 | アーキテクチャの図が GitHub で読める大きさかを見る | 目視 | なし |
| add-check-command | 4.2 | README の Actions の例を GitHub Actions で動かす | GitHub での操作 | なし |
| add-check-command | 5.2 | 標準ライブラリの小さなパッケージで `check` を確かめる | コマンドと目視 | なし（LLM を使う場合は少し） |
| add-ci-build-deploy-facts | 4.1 | ビルドとデプロイのページを GitHub で見る | 目視 | なし |
| add-entrypoint-config-extraction | 6.2 | chi を使うリポジトリのエンドポイントを手で数えて比べる | コマンドと目視 | なし |

LLM を使わないタスク（表の下の六件）は、費用がかからない。
手を付けるなら、そちらから進めるのが楽だと思う。

## 準備

コマンドは Git Bash で動かす前提で書いた。
出力先は、リポジトリの外に置く。
`--out` をリポジトリの中にすると解析から外れるので動作は変わらないが、作業ツリーが汚れる。

```bash
cd /d/github/repowiki
export WORK=/d/repowiki-work   # 計測用の作業場所。好きな場所でよい
mkdir -p "$WORK"
```

LLM を使うタスクには Claude Code が要る。
今の環境では `claude` が PATH にないので、先に入れてログインしておく。

LLM を使う生成は、対象のリポジトリに `.repowiki/`（設定、キャッシュ、単位の一覧）を作る。
このリポジトリ自身で生成すると、リポジトリの直下に `.repowiki/` ができる。
キャッシュは `.repowiki/.gitignore` で外れるが、`config.yaml`、`components.yaml`、`pages.yaml` は残る。
コミットするかどうかは、7.1 が終わってから決めればよい。

## add-llm-summaries

### 1.1〜1.3　起動の構成と rate_limit_event（完了）

2026-11-09 に確かめ、結果を design.md に記録した。

- 1.1：既定の構成では、作業ディレクトリの親に置いた `CLAUDE.md` が入り込んだ
- 1.2：`--bare` の代わりに、ログインを保てる `--safe-mode` を既定の起動に足した。同じテストで目印は現れなくなった
- 1.3：`--safe-mode` でも呼び出しごとに `rate_limit_event` が流れた。使用率は `unifiedWindows` の上限ごと（`five_hour`、`seven_day`）に 0〜1 で入っていたので、読み取りを直した

確認のテストは `internal/llm/claudecode/probe_test.go` に残してある。
Claude Code を更新したときは、同じテストを流し直すと構成が今も有効かを確かめられる。

```bash
export CLAUDE_CODE_OAUTH_TOKEN=<claude setup-token で作ったトークン>
go test -tags claudeprobe -run 'TestProbe(Default|UserSettings)' -v ./internal/llm/claudecode/
```

### 7.1、7.2　このリポジトリでの生成と、二回目の差分

ログインした状態で、このリポジトリ全体を生成する。
対象を一つのパッケージに絞る指定はないので、17 パッケージすべてが要約される。

```bash
go run ./cmd/repowiki generate . --out "$WORK/self-wiki" 2>&1 | tee "$WORK/self-1.log"
```

7.1 では、どれか一つのパッケージのページ（`$WORK/self-wiki/modules/github.com/yito0000/repowiki/pkg/<相対パス>/index.md`）を開き、段落の末尾の「根拠：」のリンクを辿る。
リンク先の行が、本文の述べている宣言を指していれば通過である。
`internal/verify` のように、本文と宣言の対応を自分が把握しているパッケージを選ぶと判断しやすい。

7.2 では、出力を退避してから何も変えずにもう一度動かす。

```bash
cp -r "$WORK/self-wiki" "$WORK/self-wiki-1"
go run ./cmd/repowiki generate . --out "$WORK/self-wiki" 2>&1 | tee "$WORK/self-2.log"
diff -r "$WORK/self-wiki-1" "$WORK/self-wiki" && echo "差分なし"
grep -E "LLM calls" "$WORK/self-2.log"
```

二回目のログが `0 of N LLM calls are not in the cache` と `made 0 LLM calls` を示し、`diff` が差分を出さなければ通過である。

### 7.3　千ファイル規模のリポジトリでの計測

対象は GitHub CLI（`$WORK/large`）にする。
Go のファイルが 1,100（テストと testdata を除くと 653、約 14 万行）、パッケージが 321 で、依存のダウンロードも済んでいる。

追加の費用をかけないため、API キーではなくサブスクリプションのログインで、利用上限ごとに分けて流す（2026-11-12 に決めた）。
このリポジトリ自身の実績（58 回の呼び出しで API 換算 約 4.5 ドル）から、GitHub CLI は呼び出しが数百回になる見込みで、一回では終わらない。
使用率が `--usage-limit`（既定 50%）に達すると、新しい呼び出しを始めずに終了コード 3 で止まり、終わった要約はキャッシュに残る。
上限がリセットされてから同じコマンドを流すと、続きから再開する（7.5、7.6 で確かめた）。
使用率は 5 時間ごとと週ごとの大きいほうで判定するので、週ごとの上限も 50% を超えては使わない。

一回目の前に、出力の言語を決めておく。
初回に `$WORK/large/.repowiki/config.yaml` が `language: en` で作られ、あとで変えると要約がすべて作り直しになる。
計測が目的なので `en` のままでよい。

毎回、同じコマンドを流し、ログは回ごとに別のファイルに残す。

```bash
unset ANTHROPIC_API_KEY
time go run ./cmd/repowiki generate "$WORK/large" --out "$WORK/big-wiki" 2>&1 | tee "$WORK/big-$(date +%m%d-%H%M).log"
```

止まったときは、ログの最後の行にリセットの時刻（UTC）と残りの呼び出しの数が出る。
その時刻を過ぎてから、同じコマンドをもう一度流す。
ふだんの Claude の利用に枠を残したいときは、`--usage-limit 40` のように閾値を下げる。

5 時間ごとの上限は一日に何度もリセットされるので、止まったらリセットの時刻まで待って流し直すループにすると、一日に数回進められる（2026-11-14 からこの方法で流している）。
`go run` はプログラムの終了コードを 1 に変えてしまうので、先にバイナリを作って終了コード 3（利用上限で止まった）を見分ける。
各回のログの最後に、所要時間（`elapsed`）と終了コードを書き足す。

```bash
go build -o "$WORK/repowiki.exe" ./cmd/repowiki
while :; do
  log="$WORK/big-$(date +%m%d-%H%M).log"
  start=$SECONDS
  "$WORK/repowiki.exe" generate "$WORK/large" --out "$WORK/big-wiki" --usage-limit 50 2>&1 | tee "$log"
  code=${PIPESTATUS[0]}
  echo "elapsed $((SECONDS - start))s exit=$code" | tee -a "$log"
  [ "$code" -eq 3 ] || break
  reset=$(grep -oE 'resets at [0-9T:Z-]+' "$log" | tail -1 | cut -d' ' -f3)
  [ -n "$reset" ] || break
  wait=$(( $(date -d "$reset" +%s) - $(date +%s) + 300 ))
  echo "waiting until $reset (+5 min)"
  sleep $(( wait > 0 ? wait : 300 ))
done
```

PC のシャットダウンやターミナルを閉じるとループも止まるが、終わった要約はキャッシュに残るので、次に起動したときに同じループを流せば続きから進む。
止まった瞬間に動いていた呼び出し（最大 4 本）だけは、枠を使ったまま次の回に呼び直される。

最後の回が `wrote N pages` で終われば完了である。
各回のログから、次の値を集めて design.md に書く。

- 一回目の冒頭の「キャッシュにない呼び出しの数」と「入力のトークン数」（初回の全体の量）
- 各回の `made N LLM calls; total cost $X` の合計（呼び出しの回数と、API 換算の費用）
- 各回の `time` の `real` の合計（所要時間。待っていた時間は含めない）
- 止まった回の数と、それぞれの使用率

費用の内訳（呼び出しごとの固定分と、入力の量に比例する分）は、ログの値と呼び出しの数から見積もる。
`--concurrency` は既定の 4 で一度流すだけにし、所要時間とログから既定値を判断する（8 で流し直すと、全体をもう一度呼ぶことになる）。

### 7.4　モデルの組み合わせ

対象のリポジトリの `.repowiki/config.yaml` の `models` を書き換え、出力先を分けて生成する。
モデル名はキャッシュキーに入るので、組み合わせごとに呼び出しが発生する。
費用を抑えるため、7.1 と同じこのリポジトリか、もっと小さいリポジトリで試す。

```yaml
models:
  summary: claude-haiku-5-5
  page: claude-sonnet-5-5
```

```bash
go run ./cmd/repowiki generate . --out "$WORK/models-haiku-sonnet"
```

既定の組み合わせ（`summary` に `claude-sonnet-5-5`、`page` に `claude-opus-5-5`）の出力と、同じパッケージのページを並べて読み比べる。
要約の正確さ、根拠の付き方、文章の質に差があるかを見て、既定値を決める。

### 7.5、7.6　利用上限で止まり、リセット後に再開できるか（7.5 は完了）

ログインで、中規模のリポジトリを生成する。
`--usage-limit` は、今の使用率より少しだけ高い値にする（今の使用率は 1.3 の記録か、Claude の設定画面で分かる）。

```bash
go run ./cmd/repowiki generate "$WORK/mid" --out "$WORK/mid-wiki" --usage-limit <今の使用率 + 5> 2>&1 | tee "$WORK/mid-1.log"
echo "exit=$?"
```

止まった回は終了コード 3 で終わり、ページは書き出されない（前回の出力が変わらない）。
ログに、止まった理由、使用率、リセットの時刻、残りの呼び出しの数が出ていることを確かめる。
上限がリセットされてから同じコマンドを動かし、キャッシュ済みの呼び出しが使われて、残りの分だけが呼ばれることを確かめる。

## add-architecture-design

### 1.4、1.5　SSA と VTA の時間とメモリ

`internal/analyze/golang/callgraph_probe_test.go` のテストが、モジュールごとに次の値を測る。

- パッケージ数と SSA の関数の数
- 読み込み、SSA の構築、CHA、VTA の時間と、CHA と VTA の辺の数
- ヒープの最大使用量

パッケージが百を超える公開リポジトリを選び、絶対パスで渡す。
`go test` はパッケージのディレクトリで動くので、相対パスは使えない。

```bash
git clone --depth 1 <リポジトリの URL> "$WORK/large"
(cd "$WORK/large" && go mod download && go list ./... | wc -l)
REPOWIKI_PROBE_REPO="$(cd "$WORK/large" && pwd -W)" REPOWIKI_PROBE_OUT="$WORK/callgraph.jsonl" \
  go test -tags callgraphprobe -run TestProbeCallGraph -v -timeout 2h ./internal/analyze/golang/
```

このリポジトリ自身では、パッケージ 17、SSA の関数 3,110、ヒープの最大 41 MB だった。
大きなリポジトリで、VTA の時間が許容できる範囲（たとえば数分）に収まる SSA の関数の数を読み取り、`VTAFunctionLimit`（今は仮に 200,000）を決める。
値が決まれば定数の書き換えはこちらでやる。

### 4.1、4.3　アーキテクチャの図の大きさ

このリポジトリと、1.4 で使ったリポジトリで `design/architecture.md` を作り、GitHub で表示する。
`--no-llm` ではディレクトリの階層で畳んだ図になる。
LLM を使うとコンポーネントの単位の図になるので、できれば両方を見る。

```bash
go run ./cmd/repowiki generate . --out "$WORK/arch-self" --no-llm
go run ./cmd/repowiki generate "$WORK/large" --out "$WORK/arch-large" --no-llm
```

Mermaid の図は GitHub でしか同じ見た目にならないので、私用の非公開リポジトリに push して見るのが確実である。

```bash
cd "$WORK/arch-large" && git init -q && git add . && git commit -qm preview
gh repo create repowiki-preview-arch --private --source . --push
```

図の文字が読めるか、線が追えるかを見る。
読めなくなる境目を、ノードの数と辺の数のどちらで決めるのがよいかを判断し、design.md に書く。
今の上限は `.repowiki/config.yaml` の `diagram_max_nodes`（既定 30）である。

## add-check-command

### 4.2　README の Actions の例を GitHub Actions で動かす

README の例は `repowiki@latest` を使っている。
`check` はまだ main に入っていないので、今動かすなら作業ブランチのコミットを指定する。
対象には、ワークフローと `go.mod` を持つ `internal/render/testdata/repo` を使う。

```bash
rm -rf "$WORK/actions-check" && cp -r internal/render/testdata/repo "$WORK/actions-check"
go run ./cmd/repowiki generate "$WORK/actions-check" --out "$WORK/actions-check/wiki" --no-llm
```

`$WORK/actions-check/.github/workflows/check.yml` に README の例を置く。
最後の行だけ、`@latest` を作業ブランチのコミットのハッシュ（`git rev-parse HEAD` の値）に替える。

```yaml
      - run: go run github.com/yito0000/repowiki/cmd/repowiki@<コミットのハッシュ> check . --out wiki
```

```bash
cd "$WORK/actions-check" && git init -q && git add . && git commit -qm "check example"
gh repo create repowiki-preview-check --private --source . --push
gh run watch
```

ジョブが成功し、ログに `repowiki: no problems found` が出れば通過である。
README の例が `@latest` のままでよいかは、main に入れたあとで決める。

### 5.2、5.3　標準ライブラリの小さなパッケージ

標準ライブラリのパッケージは `std` モジュールに属し、単独では `go.mod` を持たない。
そこで、パッケージのファイルを一時的なモジュールにコピーして解析する。
`container/list` で試し、`--no-llm` の生成の直後の `check` で `no problems found` が出ることを確かめた（2026-11-09）。

```bash
rm -rf "$WORK/stdlib-list" && mkdir -p "$WORK/stdlib-list"
cp "$(go env GOROOT)/src/container/list/"*.go "$WORK/stdlib-list/"
(cd "$WORK/stdlib-list" && go mod init example.com/list && go mod edit -go="$(go env GOVERSION | sed 's/^go//')")
go run ./cmd/repowiki generate "$WORK/stdlib-list" --out "$WORK/stdlib-list-wiki" --no-llm
go run ./cmd/repowiki check "$WORK/stdlib-list" --out "$WORK/stdlib-list-wiki"
```

残っているのは、出力を読み比べた結果の記録である。
本文中の識別子の検査は LLM が書いたブロックにだけ働くので、それを確かめるなら `--no-llm` を外して同じことをする。
このリポジトリで生成したページと並べて、根拠の付き方や報告の有無に違いがあるかを見る。

## add-ci-build-deploy-facts

### 4.1　ビルドとデプロイのページを GitHub で見る

`internal/render/testdata/repo` は二つのワークフロー（`ci.yml`、`release.yml`）を持つ。
これを生成して push し、`design/build-deploy.md` の表と Mermaid の図を GitHub で見る。

```bash
go run ./cmd/repowiki generate internal/render/testdata/repo --out "$WORK/ci-wiki" --no-llm
cd "$WORK/ci-wiki" && git init -q && git add . && git commit -qm preview
gh repo create repowiki-preview-ci --private --source . --push
```

トリガーの表が崩れていないか、ジョブの依存の図が描かれるか、図のノードの名前が読めるかを見る。
4.2 の確認用のリポジトリに `wiki/` が入っているので、それを見ても同じことが確かめられる。

## add-entrypoint-config-extraction

### 6.2〜6.4　chi を使うリポジトリのエンドポイント

エンドポイントは、まだどのページにも載らない。
`internal/analyze/golang/endpoints_probe_test.go` のテストで、検出した一覧をタブ区切りで書き出す。

```bash
git clone --depth 1 <chi を使うリポジトリの URL> "$WORK/chi-app"
(cd "$WORK/chi-app" && go mod download)
REPOWIKI_PROBE_REPO="$(cd "$WORK/chi-app" && pwd -W)" REPOWIKI_PROBE_OUT="$WORK/endpoints.tsv" \
  go test -tags entryprobe -run TestProbeEndpoints -v ./internal/analyze/golang/
```

列は、メソッド、パス、ルータ、前置きを特定できない印（`prefix?`）、ハンドラ、登録の位置である。
手で数える側は、ルータの登録を grep で拾い、一つずつ読んで最終的なパスを書き出す。

```bash
grep -rnE '\.(Get|Post|Put|Patch|Delete|Head|Options|Method|MethodFunc|Handle|HandleFunc|Route|Mount|Group)\(' --include='*.go' "$WORK/chi-app" | grep -v _test.go
```

二つの一覧を比べ、取りこぼしと誤検出のそれぞれについて原因（`Route` の入れ子の深さ、別の関数で作ったルータの `Mount`、変数に入れたパスなど）を design.md に書く。
`prefix?` の付いた行は、前置きを辿れなかったことを示すので、原因の分類の手がかりになる。

## 結果を記録したあと

各タスクの結果は、その change の design.md の「実装時の記録」に日付つきで書き、tasks.md のチェックを付ける。
結果のログや TSV を渡してもらえれば、design.md への記録と、それに伴う修正（`VTAFunctionLimit`、`models` の既定値、`--bare` への切り替えなど）はこちらで行う。
