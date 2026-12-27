# platform-llm-usage（2 回目）

ソース：[internal/platform/llm/usage.go](../../../../../internal/platform/llm/usage.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 7 ブロック

## ブロック 6：細かい矛盾

```text
Stopped and AuthFailed report whether new calls must not start and whether the stop was caused by authentication. Both are safe to call on a nil monitor and return false. Status returns the stop reason, the limit state with the highest utilization, and whether any utilization has been seen.
```

判定の理由：AuthFailed が「停止の原因が認証か」を返すという点が厳密には誤り。StopForAuth は停止済みでも auth を true にするため、利用上限などで先に止まった後に実行中の呼び出しが認証に失敗した場合は、停止の原因が認証でなくても true を返す。

```go
	m.stop("authentication failed")
	m.auth = true
```

## ブロック 1：正しい

```text
This file tracks subscription usage limits across all LLM calls. It collects rate-limit events and decides whether new calls may start. It can also estimate how many calls remain before the stop threshold.
```

判定の理由：利用上限の出来事の収集、新しい呼び出しの可否の判定、残り呼び出し数の見積もりは、いずれも UsageMonitor のコードとコメントで確認できる。

## ブロック 2：正しい

```text
RateLimit describes the state of a subscription usage limit, read from Claude Code's rate_limit_event. It holds a status (allowed, allowed_warning or rejected), a utilization ratio from 0 to 1, a flag showing whether utilization was present, a reset time, and a limit type such as the 5-hour or weekly window.
```

判定の理由：RateLimit の各フィールドとコメントの内容に一致する。

## ブロック 3：正しい

```text
UsageMonitor is configured with a Limit (the utilization at which to stop) and an AllowCredits flag that disables utilization-based stopping. It keeps the latest event per limit type behind a mutex. When the two limits cannot be told apart, it judges by the larger utilization received.
```

判定の理由：Limit と AllowCredits の意味、mutex で守られた種類ごとの最新の保持はコードどおり。どの出来事でも使用率が Limit 以上なら停止し、停止は解除されないため、大きいほうで判定するという記述も成り立つ。

## ブロック 4：正しい

```text
Observe ignores events that carry no utilization, such as runs with an API key. Otherwise it stores the event by type and remembers the first utilization as a baseline. Unless credits are allowed, it stops the monitor once utilization reaches the limit.
```

判定の理由：HasUtilization が false なら何も保存せずに戻り、それ以外は種類ごとに保存して最初の使用率を baseline とし、AllowCredits でなければ Limit 以上で停止する。記述はコードどおり。

## ブロック 5：正しい

```text
StopForCredits halts the monitor when a credits_required rejection arrives, even when credits are allowed. StopForAuth halts it on authentication failure and marks the failure as one that waiting cannot fix. The internal stop method keeps only the first stop reason.
```

判定の理由：StopForCredits は AllowCredits を見ずに停止し、StopForAuth は停止して auth を true にする。stop は最初の理由だけを残すため、記述はコードどおり。

## ブロック 7：正しい

```text
Record stores the current maximum utilization with the call's input token count as a sample, once utilization has been seen. Estimate divides the utilization growth since the baseline by the total recorded tokens. It uses that rate to project how many more calls of the given average input size fit before the limit. It returns not-ok when there is no data or no growth, and zero calls when the limit is already reached.
```

判定の理由：Record は使用率を受け取った後だけ最大使用率とトークン数を記録し、Estimate は baseline からの伸びを合計トークン数で割って残りの呼び出し数を求める。データや伸びがなければ ok は false、上限到達時は 0 を返し、記述はコードどおり。

