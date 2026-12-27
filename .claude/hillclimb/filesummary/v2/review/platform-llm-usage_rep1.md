# platform-llm-usage（2 回目）

ソース：[internal/platform/llm/usage.go](../../../../../internal/platform/llm/usage.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 6：重い矛盾

```text
Stopped and Status are safe on a nil receiver and report whether new calls may start, the reason for stopping, and the highest-utilization limit. Status reports ok only after a utilization value has been received.
```

判定の理由：Status が nil レシーバーでも安全だという主張が誤り。nil の検査があるのは Stopped と AuthFailed だけで、nil の *UsageMonitor で Status を呼ぶと m.mu.Lock() で panic する。

```go
func (m *UsageMonitor) Status() (reason string, rl RateLimit, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.reason, m.max(), m.seen
}
```

## ブロック 1：正しい

```text
usage.go tracks the subscription usage limit reported by Claude Code's rate-limit events and decides whether new LLM calls may start. It also keeps usage samples so it can estimate how many more calls fit before the limit.
```

判定の理由：Observe/Stopped による開始可否の判定と、Record/Estimate による残り呼び出し数の見積もりは、いずれもコードと一致する。

## ブロック 2：正しい

```text
The RateLimit type holds the status, utilization (a 0 to 1 fraction), the reset time, and the limit type such as the five-hour or weekly window. It is read from Claude Code's rate_limit_event.
```

判定の理由：RateLimit のフィールドと、rate_limit_event から読むという説明は、構造体の定義とコメントに一致する。

## ブロック 3：正しい

```text
Observe records the latest rate limit per limit type and ignores events without utilization, such as those from API-key runs. The first utilization seen becomes the baseline. Unless credits are allowed, reaching the configured limit stops the monitor.
```

判定の理由：使用率のない出来事の無視、種類ごとの最新の保存、最初の使用率を baseline とすること、AllowCredits でないときに Limit 以上で停止することは、すべて Observe のコードどおりである。

## ブロック 4：正しい

```text
When there are two limits, such as a five-hour and a weekly window, the monitor cannot tell them apart in every case. It therefore judges by the highest utilization it has received.
```

判定の理由：受け取った使用率のどれかが Limit 以上なら停止し、停止は解除されないため、最大の使用率で判定するという説明は成り立つ。区別できない場合があることもコメントに書かれている。

## ブロック 5：正しい

```text
StopForCredits and StopForAuth stop the monitor for a credits-exhausted rejection or an authentication failure. Authentication failures are flagged separately because waiting will not let them resume.
```

判定の理由：StopForCredits と StopForAuth はどちらも stop を呼び、認証の失敗だけが auth フラグを立てる。待っても再開できないという理由もコメントと一致する。

## ブロック 7：正しい

```text
Record stores the current peak utilization together with each call's input token count. Estimate uses the growth from the baseline per input token to project how many more calls of an average size fit before the threshold. It returns ok false when there is not enough data.
```

判定の理由：Record は m.max().Utilization と入力トークン数を保存し、Estimate は baseline からの伸びをトークン数で割って残りの呼び出し数を求める。サンプルや伸びがなければ ok は false になり、説明と一致する。

