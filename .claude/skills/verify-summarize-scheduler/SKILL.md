---
name: verify-summarize-scheduler
description: 要約の実行器（internal/summarize の Runner.Run と runTask）が、利用上限での停止、失敗、並列の順序によらず「止まった後の再開で済んだ要約を呼び直さない」「止まった後に新しい要約を始めない」「入力の要約が終わってから始める」を守るかを、生成した場面で本物のコードを動かして確かめる。summarize.go の実行の順序、キャッシュキー、停止の判定、llm.Retrying、llm.UsageMonitor を変えたときに使う。
---

# 要約の実行器の検証

## 守る約束と、破れたときの害

| 性質 | 約束 | 破れたときの害 |
| --- | --- | --- |
| P1 再開 | 利用上限で止まった後に generate し直すと、前回に成功した要約（入力の要約もすべて成功したもの）は呼び直さない | 利用者が同じ要約の費用と使用率を二度払う。README の「済んだ要約はキャッシュから続きになる」が偽になる |
| P2 停止 | 止まった後に最初の起動を始める要約は、並列度 - 1 件まで（止めた時点で `runTask` の検査を通り過ぎていたものだけ） | 上限を超えて使用率を使い続ける。`--allow-credits` なしでも上限の先へ進む |
| P3 順序 | 要約は、入力の要約（ファイル → パッケージ → モジュール）の最後の起動が返ってから始まる。呼ばれなかった入力の上には要約を作らない | 上位の要約が、欠けたり古かったりする入力から作られ、キャッシュに残り続ける |

## 動かし方

```bash
go test -run FuzzRunnerStopAndResume ./internal/summarize/                                  # 種の 7 場面。1 秒未満。go test ./... にも入る
go test -run '^$' -fuzz FuzzRunnerStopAndResume -fuzztime 60s ./internal/summarize/        # 場面を生成して探す。1 分で約 7,000 場面
```

Go 1.27 の標準の fuzzing だけを使う。ほかに入れるものはない。
検証の本体は [internal/summarize/scheduler_fuzz_test.go](../../../internal/summarize/scheduler_fuzz_test.go) にある。

## 何をどこまで確かめているか

- 本物の `Runner`（`New`、`Run`、`runTask`、`taskKey`、`cached`、`store`）、本物の `cache.Store`（一時ディレクトリ）、本物の `llm.Retrying`（再試行 2 回）と `llm.UsageMonitor` を動かす。偽物は LLM の応答だけ
- 場面の範囲：パッケージ 1〜6 個（各 1 ファイル、モジュール 1 個、要約は最大 13 件）、並列度 1〜4、使用率が上限に達する起動の番目 0〜23、`credits_required` の起動の番目 0〜23、毎回失敗する要約の組み合わせ、呼び出しの中で譲る回数の乱数
- 並列の順序は Go のスケジューラと `runtime.Gosched` の乱数で揺らすだけで、すべての順序を尽くしてはいない。fuzz で通ったことは、試した場面で破れなかったことを示すだけである
- 範囲の外：`ctx` の取り消し、`ErrRateLimited` の待ち、`ErrAuth`、ファイルの組（小さなファイルをまとめた要約）、複数のモジュール、`Plan` の数え方、プロンプトの中身

## 失敗の読み方

失敗のメッセージは `P1:`、`P2:`、`P3:` で始まり、最後の行に `scene: packages=… concurrency=… stopAt=… creditsAt=… failMask=… jitter=…` が付く。
fuzz が見つけた入力は `internal/summarize/testdata/fuzz/FuzzRunnerStopAndResume/` に保存され、次の `go test` からは種として毎回動く。

- **本物の不具合**：変更した実行器が約束を破っている。保存された入力は残し、実行器を直す
- **検証の側の誤り**：場面の前提（`sceneDeps` の依存、`subject` の名前、`manualGraph` の形）が、意図して変えた実行器と合わなくなった。例：要約の種類を足した、依存の向きを変えた。`sceneDeps` と `scheduleClient` を実行器に合わせて直し、壊した版で失敗することを確かめ直す
- 区別のしかた：失敗した scene で `go test -run 'FuzzRunnerStopAndResume/<保存されたファイル名>' -v` を動かし、メッセージの要約の名前が `manualGraph` の実在の要約か、依存が `sceneDeps` と一致しているかを見る

## 検証が失敗しうることの確認

壊した版で、各性質が落ちることを確かめてある（同期のコミット時点）。性質や場面を変えたら、同じことをやり直す。

| 壊し方（`internal/summarize/summarize.go`） | 落ちる性質 |
| --- | --- |
| `runTask` の `if r.opts.Monitor.Stopped() \|\| ctx.Err() != nil` を `if ctx.Err() != nil` にする | P2（種で落ちる） |
| `Run` の `for _, d := range t.deps { <-d.done }` を消す | P3（種で落ちる） |
| `runTask` の `r.store(t, resp)` を呼ばない | P1（種で落ちる） |
| `runTask` の `if d.skipped { t.skipped = true; return }` を `continue` にする | 落ちない。入力が飛ばされるときは監視役も止まっていて、直後の停止の検査が同じ働きをする（等価な変更） |

確かめ終わったら、`git diff internal/summarize/summarize.go` が空で、`internal/summarize/testdata/fuzz/` に壊した版の入力が残っていないことを確かめる。

## 見つかったこと（製品のコードは変えていない）

- **止まった後も再試行で claude を起動する。** `llm.Retrying` は `UsageMonitor` を見ない。止めた呼び出し自体が失敗すると、止まった後に 2 回まで起動し直す（並列度 1、パッケージ 1、1 回目の起動で上限、ファイル要約が失敗する場面で、起動は 3 回、`Result.Calls` は 1）。`ErrRateLimited` では最大 15 分待って起動し直す。P2 は要約の単位で数えるので、この再試行は含めていない
- 同じ場面で、`made N LLM calls` の N（`Result.Calls`）は要約の数で、claude の起動の数ではない。失敗した起動の費用は合計に入らない

## 範囲の記録と同期のコミット

| 確かめているコード | 関数 |
| --- | --- |
| `internal/summarize/summarize.go` | `New`、`Run`、`runTask`、`taskKey`、`cached`、`store`、`load`、`fail` |
| `internal/llm/llm.go` | `Retrying.Complete` |
| `internal/llm/usage.go` | `UsageMonitor.Observe`、`StopForCredits`、`Stopped`、`stop` |
| `internal/cache/cache.go` | `Key`、`Store` |

同期のコミット：`89e52d2`（この時点のコードを検証が表していることを確かめた）。

```bash
git diff 89e52d2 -- internal/summarize/summarize.go internal/llm/llm.go internal/llm/usage.go internal/cache/cache.go
```

差分があれば、変更が上の性質と場面の前提に触れていないかを読み、種と 60 秒の fuzz を動かす。検証が今のコードを表していると確かめてから、同期のコミットを進める。確かめずに進めない。
