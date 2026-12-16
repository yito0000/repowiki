---
name: verify-summarize-scheduler
description: 要約の実行器（internal/summarize の Runner.Run と runTask）が、利用上限での停止、失敗、並列の順序によらず「止まった後の再開で済んだ要約を呼び直さない」「止まった後に新しい要約を始めない」「入力の要約が終わってから始める」を守るかを、生成した場面で本物のコードを動かして確かめる。summarize.go の実行の順序、キャッシュキー、停止の判定、llm.Retrying、llm.UsageMonitor を変えたときに使う。
---

# 要約の実行器の検証

約束（P1 再開、P2 停止、P3 順序）と動かし方は [scheduler_fuzz_test.go](../../../internal/summarize/scheduler_fuzz_test.go) の冒頭にある。
変更したら、種の場面（`go test ./internal/summarize/`）に加えて、場面を生成する fuzz を流す。

```bash
go test -run '^$' -fuzz FuzzRunnerStopAndResume -fuzztime 60s ./internal/summarize/
```

## 確かめていないこと

- 並列の順序は Go のスケジューラと `runtime.Gosched` の乱数で揺らすだけで、すべての順序を尽くしてはいない。fuzz で通ったことは、試した場面で破れなかったことを示すだけである
- 範囲の外：`ctx` の取り消し、`ErrRateLimited` の待ち、`ErrAuth`、ファイルの組（小さなファイルをまとめた要約）、複数のモジュール、`Plan` の数え方、プロンプトの中身

## 失敗の読み方

失敗のメッセージは `P1:`、`P2:`、`P3:` で始まり、最後の行に `scene: …` が付く。
fuzz が見つけた入力は `internal/summarize/testdata/fuzz/FuzzRunnerStopAndResume/` に保存され、次の `go test` からは種として毎回動く。

- **本物の不具合**：変更した実行器が約束を破っている。保存された入力は残し、実行器を直す
- **検証の側の誤り**：場面の前提（`sceneDeps` の依存、`subject` の名前、`manualGraph` の形）が、意図して変えた実行器と合わなくなった。例：要約の種類を足した、依存の向きを変えた。`sceneDeps` と `scheduleClient` を実行器に合わせて直す。直したら `TestFuzzCatchesBrokenRunner`（壊した版で落ちることの確認）も通ることを確かめる
- 区別のしかた：失敗した scene で `go test -run 'FuzzRunnerStopAndResume/<保存されたファイル名>' -v` を動かし、メッセージの要約の名前が `manualGraph` の実在の要約か、依存が `sceneDeps` と一致しているかを見る
