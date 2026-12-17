# テスト

テストを書いた本人がコードに合わせてテストを直せば、テストはいつでも通る。repowiki のコードとテストの多くはエージェントが書くので、この直し方は起こりうる。そこでテストを層に分け、層ごとに「何が変わったら落ちるか」と「誰が期待を変えてよいか」を決めている。

## テストの層

| 層 | 落ちるとき | 置き場所 | 走らせる場所 |
| --- | --- | --- | --- |
| パッケージのテスト | 関数や型の振る舞いが変わった | 各パッケージの `_test.go` | `go test ./...`、CI |
| 生成結果のスナップショット | `generate --no-llm` の出力か `generate --dry-run` の見積もりが、一か所でも変わった | `cmd/repowiki/snapshot_test.go`、`cmd/repowiki/testdata/snapshots` | `go test ./...`、CI |
| シナリオ | 代表的なシナリオのエンドポイント、参加者、呼び出しが、集合として変わった | `cmd/repowiki/scenario_test.go` | `go test ./...`、CI |
| 受け入れテスト | 直したバグが戻った。承認済みのテストを承認なしに変えた | trailer（`Acceptance-Approved` か `Acceptance-Pinned`）を付けたコミットのテスト | `go test ./...`、CI の `acceptance` |
| 変異テスト | 変えたパッケージに、まだ判断していない Lived の変異体がある | `scripts/mutation`、台帳 `scripts/mutation/accepted.tsv` | 手元 |
| 要約の実行器の検証 | 利用上限での停止と再開の約束が破れた | `internal/generate/summarize/scheduler_fuzz_test.go`、`scheduler_mutation_test.go` | 種の場面と壊した版の確認は `go test ./...`。場面を生成する fuzz は CI の `fuzz-summarize`（実行器とその依存か、fuzz テスト自身を変えた PR で 60 秒） |

上の四つは `go test ./...` で走り、期待を変えられる人が層ごとに違う。パッケージのテストとスナップショットは、PR の中で書き直してよい。シナリオと受け入れテストの期待は、人間が承認し直さない限り変えられない。

## 本物の claude を呼ばないこと

LLM を実際に呼ぶテストは、費用がかかり、Claude Code の認証も要る。そのため `go test ./...` では、本物の claude を起動しない。
この約束は、文章ではなく実行時の検査で守っている。テストバイナリ（名前が `.test` で終わるプロセス）の中で本物の claude を起動しようとすると、`claudecode.Client` はエラーを返す（[internal/platform/llm/claudecode/claudecode.go](../internal/platform/llm/claudecode/claudecode.go)）。

LLM の呼び出しを含む処理をテストするときは、偽の claude を `Command` に指定する。偽の claude に流させる出力には、本物の claude から記録したもの（`internal/platform/llm/claudecode/testdata/streams/`）を使う。出力の形を手で推測して書いたテストは、本物の出力と食い違ったことがある。

本物の claude を起動するテストは、ビルドタグ `claudeprobe` を付けたときだけビルドに入る。

```bash
go test -tags claudeprobe -run TestProbe -v ./internal/platform/llm/claudecode/                           # 本物の claude で確かめる
REPOWIKI_RECORD=1 go test -tags claudeprobe -run TestRecordStreams -v ./internal/platform/llm/claudecode/  # 出力を記録し直す
```

記録はコミットして公開するので、書き出す前に作業ディレクトリ、セッションの ID、利用者の情報を消している。それでも、コミットする前に `git diff` で中身を読む。

## CI で走るもの

`.github/workflows/ci.yml` の `test` の job は、main への push と PR のたびに、Ubuntu と Windows の両方で `go vet ./...` と `go test ./...` を流す。
`acceptance` の job は PR のときだけ走り、`scripts/acceptance` を流す。main のルールセットはこの job の成功を必須にしているので、落ちた PR はマージできない（[ブランチとマージの運用](branching.md#main-を守る設定)）。
タグを push したときのリリース（`.github/workflows/release.yml`）も、ビルドする前に `go vet ./...` と `go test ./...` を流す。

変異テストと要約の実行器の検証は、CI に入れていない。モジュール全体に変異テストを流すと数時間かかるので、テストを書き足すときに対象のパッケージで流す。

## 生成結果のスナップショット

[cmd/repowiki/testdata/apps](../cmd/repowiki/testdata/apps) の小さな Go のアプリごとに、`generate --no-llm` の出力と `generate --dry-run` の見積もりを [cmd/repowiki/testdata/snapshots](../cmd/repowiki/testdata/snapshots) にコミットしている。
`go test ./cmd/repowiki` は、生成結果がスナップショットと違えば落ちる。
生成を変えた PR では、次のコマンドでスナップショットを書き直してコミットする。

```bash
go test ./cmd/repowiki -run TestSnapshot -update
```

スナップショットの差分には、図の別名の詰め直しや根拠のハッシュの変化が混ざる。差分を読み飛ばして書き直しても、テストは通る。
そこで、代表的なシナリオは [cmd/repowiki/scenario_test.go](../cmd/repowiki/scenario_test.go) で、意味の単位の集合として比べる。httpapi のエンドポイント（メソッドとパス）と、orders の `cmd/seed` から始まるユースケースの参加者と呼び出しである。
別名、ハッシュ、行番号は比べないので、付け直しだけの変化では落ちない。
期待は `Acceptance-Pinned` の trailer で承認してある（[受け入れテストの承認](#受け入れテストの承認)）。シナリオが変わると `go test` が落ちる。期待を直すコミットを人間が承認し直さないと、CI の `acceptance` の job が落ちる。

アプリは、過去の Issue で問題になった形（gorilla/mux の `PathPrefix`、mockgen のモック、インターフェース越しのハンドラ、MySQL のスキーマ、`*testing.T` を包んだ実装）を含む。
LLM の要約は揺れて費用もかかるので含めない。LLM の側の変化は、見積もりの呼び出しの数と入力のトークン数で見る。
`.evidence.json` と `.diagrams.json` は GitHub の差分では畳んで表示する（[.gitattributes](../.gitattributes)）。

## 受け入れテストの承認

同じエージェントがテストとコードを両方書くと、テストをコードに合わせて直せてしまう。そこで、バグの修正では受け入れテストを実装より先に書き、人間が承認してから実装する。

1. Issue から受け入れテストを書き、テストのファイル（`_test.go` と `testdata/` の下）だけのコミットにする。この時点ではテストが落ちる
2. 人間はそのコミットだけをレビューし、承認したら trailer を付ける（`git commit --amend --trailer "Acceptance-Approved: <名前>" --no-edit`）
3. 実装は、テストを書いたのとは別のエージェントが行う

`scripts/acceptance` は、承認したコミットが触れたファイルを、後のコミットが変えていないかを検査する。
あわせて、承認したコミットが足したテスト関数を、そのコミットの時点と HEAD で走らせる。承認の時点では落ち、HEAD では通らなければならない。CI は PR ごとにこれを流す。

```bash
go run ./scripts/acceptance              # main から HEAD までのコミットを見る
go run ./scripts/acceptance -base <sha>  # 基準を指定する
```

承認済みのテストを変えたコミット、テスト以外のファイルに承認の trailer を付けたコミット、承認の時点で通るか HEAD で通らないテストがあると、終了コードは 1 になる。実装の途中でテストが誤っていたとわかったら、テストを直すコミットを分け、人間がそのコミットをもう一度承認する。

承認の時点で落ちることを確かめるので、実装を先にコミットし、テストを後から承認しても検査は落ちる。
走らせるのは、承認したコミットで `func TestXxx(t *testing.T)` の行を足したテスト関数だけである。既にあるテストの中身だけを直して承認し直したコミットは、走らせない。
承認し直したコミットで前に承認したテストを消すか名前を変えたら、そのパッケージで足したテストは置き換えとみなし、承認の時点で落ちることは求めない。承認し直す時点では実装が先にあるからである。HEAD では、消されずに残った承認済みのテストがすべて通らなければならない。

今の振る舞いを固めるテスト（生成結果のシナリオなど）は、承認の時点で通るのが正しい。このテストは `Acceptance-Approved` ではなく `Acceptance-Pinned: <名前>` で承認する。
`Acceptance-Pinned` で承認したコミットが足したテストには、承認の時点で落ちることを求めない。HEAD で通ることは求める。
そのコミットが触れたファイルは、マージした後も凍結する。`-base` より前に承認したものでも、後のどの PR のコミットも、承認し直さずには変えられない。`Acceptance-Approved` のテストを凍結するのは、同じ PR の中だけである。
期待を直すときは、直したコミットを人間が `Acceptance-Approved` か `Acceptance-Pinned` で承認し直す。新しいシナリオのテスト関数を足すコミットは、承認の時点で通るので `Acceptance-Pinned` で承認する。
trailer はコミットに残っていなければ働かないので、PR は squash せず、マージコミットでマージする。

この検査は、承認したコミットそのものを書き換える（amend や rebase で中身を変える）ことを区別できない。trailer を誰が書いたかも確かめない。エージェントは人間と同じ git と GitHub の名前で動くので、名前で見分ける仕組みは働かない。承認したテストの差分は、PR のレビューで人間が見る。

## テストの強さの計測

[Gremlins](https://github.com/go-gremlins/gremlins) を `go tool` でピン留めしている。コードを小さく書き換えた変異体（`>=` を `>` にするなど）ごとにテストを流し、テストが落ちた変異体（Killed）と通ってしまった変異体（Lived）を数える。

```bash
go tool gremlins unleash ./internal/output/verify               # ディレクトリを指定する（その下のパッケージも流す）
go tool gremlins unleash --dry-run ./...                  # 変異体を数えるだけ
```

- 既定では、変異体のあるパッケージ自身のテストだけを流す。別のパッケージのテストで確かめている振る舞いも Lived に数えるので、Lived は「そのパッケージのテストの穴」として読む
- モジュール全体では実行の対象が 3,787 個あり、全部を流すと数時間かかる。CI には入れず、テストを書き足すときに対象のパッケージで使う
- 設定は [.gremlins.yaml](../.gremlins.yaml) にあり、Gremlins はこれを既定で読む。変異体を並列に流すと CPU を取り合い、通るはずのテストが時間切れ（Timed out）に数えられる。Timed out は Efficacy の分母に入らないので、Lived が見えなくなる。既定の設定で流した `internal/generate/summarize` は Timed out 91・Lived 2 だったが、待ち時間の係数を 5 から 20 に上げると Timed out 0・Lived 85 になった
- 変異でループが終わらなくなると、テストがマシンのメモリを使い切り、同時に流している他の変異体のビルドまで落とす。Gremlins のメモリの上限（`--test-memory-limit`）は Windows では効かないので、そうした変異体が見つかったパッケージでは、テストの側でヒープの量を見張って失敗させる（[internal/output/render/block/main_test.go](../internal/output/render/block/main_test.go)）

### 生き残った変異体の一覧と台帳

Lived は、テストが見ていない振る舞いの一覧として読む。`scripts/mutation` は、変更したパッケージに Gremlins を流し、Lived のうちまだ判断していないものを、該当するソースの行と一緒に出す。

```bash
go run ./scripts/mutation                     # main から変わったパッケージ（未コミットを含む）に流す
go run ./scripts/mutation ./internal/output/verify   # ディレクトリを指定する（その下のパッケージも流す）
go run ./scripts/mutation -report out.json    # 流さずに、gremlins unleash -o の報告を読む
```

出た変異体は一つずつ、テストを足して殺すか、生き残ってよい理由を台帳 `scripts/mutation/accepted.tsv` に書く。台帳に載せた変異体は次から出ない。台帳にあっても、もう生き残っていない行は「台帳から外す」として出る。未判断の Lived か台帳の古い行があると、終了コードは 1 になる。時間切れなどで判定のつかなかった変異体は、台帳の古い行には数えない。

台帳の ID は「ファイル:宣言:種類#連番」で、連番は同じ宣言の中の同じ種類の変異体を前から数える。同じ関数の前の方で同じ種類の変異体を足したり消したりすると、台帳の行は黙って別の変異体を指す。台帳に載せた変異体のある関数を変えたら、その関数の行を外して流し直す。

理由に「別のパッケージのテストで確かめている」と書く前に、その変異体だけを依存するパッケージのテストも含めて流して確かめる。`--cross-package` をパッケージ全体に付けると、所要時間が数倍になり、待ち時間も足りなくなるので、一つずつ流す。

```bash
go tool gremlins unleash --cross-package --mutant 'internal/platform/llm/usage.go:UsageMonitor.Observe:CONDITIONALS_BOUNDARY#1' ./internal/platform/llm
```

一覧の末尾には、パッケージごとに、そのパッケージのテストが一度も実行しない変異体（NOT COVERED）の件数も出る。これは一つずつは判断しない。ただし、テストを別のパッケージに置いたパッケージでは、穴のほとんどがここに入るので、未判断の Lived が 0 件でも穴がないとは言えない。`internal/analyze/golang/entry` のテストは親の `internal/analyze/golang` にあり、変異体 412 個がすべて NOT COVERED になる。

### 主要パッケージの基準値

2026-12-13 に、上の設定で計測した値（Efficacy は Killed ÷（Killed + Lived））。Gremlins の報告を、変異体のあるパッケージのディレクトリごとに数えた。

| パッケージ | Killed | Lived | Not covered | Timed out | Efficacy |
| --- | --- | --- | --- | --- | --- |
| `internal/analyze/golang` | 170 | 57 | 7 | 0 | 74.89% |
| `internal/analyze/golang/entry` | 0 | 0 | 412 | 0 | - |
| `internal/analyze/golang/tests` | 56 | 4 | 12 | 0 | 93.33% |
| `internal/platform/cache` | 15 | 0 | 6 | 0 | 100.00% |
| `internal/generate/designdoc` | 271 | 142 | 155 | 2 | 65.62% |
| `internal/platform/llm` | 35 | 17 | 0 | 1 | 67.31% |
| `internal/platform/llm/claudecode` | 29 | 6 | 1 | 0 | 82.86% |
| `internal/output/render` | 145 | 46 | 33 | 0 | 75.92% |
| `internal/output/render/block` | 32 | 6 | 0 | 0 | 84.21% |
| `internal/output/render/mermaid` | 14 | 30 | 21 | 0 | 31.82% |
| `internal/generate/summarize` | 198 | 85 | 50 | 0 | 69.96% |
| `internal/output/verify` | 53 | 15 | 3 | 6 | 77.94% |

- 所要時間は、`./internal/analyze/golang` が 13 分、`./internal/generate/summarize` が 12 分、`./internal/output/verify` が 8 分、`./internal/output/render` が 5 分、`./internal/generate/designdoc` が 4 分、`./internal/platform/llm` が 1 分、`./internal/platform/cache` が 5 秒だった（16 スレッドの Windows のマシン）
- `internal/output/verify` の Timed out 6 個のうち 3 個を一つずつ流すと、2 個が Lived、1 個が Killed だった。このパッケージでは、係数 20 でもまだ Lived が隠れている
- Lived の多くは境界の比較（`<` と `<=`）である。`internal/platform/llm` の `UsageMonitor.Observe` の境界の変異体は Lived だが、上のコマンドで流すと、`internal/generate/summarize` の `TestRun_UsageLimit` が殺す。`./internal/platform/llm` 全体に `--cross-package` を付けて流すと、Lived 23 個（`claudecode` を含む）のうち Killed になったのはこの 1 個で、残る 22 個は時間切れになった。時間切れのうち 3 個を一つずつ流すと、3 個とも Lived だった

### 過去のバグ修正での確かめ

Issue #1〜#5 の修正（eb767b1、7b65587、da8ae57）で、二つのことを確かめた。

一つめは、いまのテストが同じ退行を捕まえるかである。修正の本体だけをバグごとに最小に戻して全テストを流すと、5 件とも、修正のときに足したテスト（`TestEntry_GorillaRoutes`、`TestEntry_UnlistedRouter`、`TestEntry_InterfaceHandler`、`TestRelease_TagForms`、`TestAnalyze_GOROOTMismatch`）が落ちた。

二つめは、修正の直前のコミットで Lived の一覧を読んでいれば、欠陥に気付けたかである。5 件とも、一覧は欠陥の行を指さなかった。理由は三つある。

- #1、#3、#5 は、必要な処理がなかったことによる欠陥である。変異体は既にあるコードを書き換えて作るので、ない処理は一覧に出ない
- #2 の欠陥は `entry` にあり、変異体が NOT COVERED なので一覧に載らない
- #4 の欠陥は、接頭辞付きのタグも数えてしまう `if semver.IsValid(...)` の条件にある。Gremlins は関数の呼び出しをそのまま条件にした `if` を否定する変異を作らないので、この行には変異体がない。同じ範囲の Lived 2 個は、並べ替えと「ほか N 件」の境界を変える変異で、欠陥とは関係がなかった

Lived の一覧は、既にあるコードのうち、テストが値を確かめていない比較や算術を挙げる。足りない処理や、広すぎる条件そのものを挙げることは期待できない。
