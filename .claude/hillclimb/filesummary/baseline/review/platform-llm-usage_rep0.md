# platform-llm-usage（1 回目）

ソース：[internal/platform/llm/usage.go](../../../../../internal/platform/llm/usage.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 7 ブロック

## ブロック 6：細かい矛盾

```text
Stopped and AuthFailed report whether new calls must not start and whether the stop came from an authentication failure. Both are nil-safe and return false on a nil monitor. Status returns the stop reason, the limit with the highest utilization, and whether any utilization has been seen.
```

判定の理由：AuthFailed が「停止の原因が認証の失敗か」を返すという主張は、利用上限などで先に止まった後に、実行中の呼び出しが認証に失敗して StopForAuth が呼ばれた場合に成り立たない。stop は最初の理由を残すが auth は無条件に true になるため、停止の原因が別でも true を返す。

```go
	m.stop("authentication failed")
	m.auth = true
```

## ブロック 1：正しい

```text
usage.go tracks the subscription usage limits reported by Claude Code's rate_limit_event across all LLM calls. It decides whether a new call may start and can estimate how many calls remain before the stop threshold is reached.
```

判定の理由：rate_limit_event の利用上限を集め、Stopped で開始可否を判定し、Estimate で閾値までの残り呼び出し数を見積もるという説明はコードと一致する。

## ブロック 2：正しい

```text
RateLimit holds one limit event: a status (allowed, allowed_warning or rejected), a utilization ratio from 0 to 1, a flag showing whether utilization was present, the reset time, and the limit type such as 5-hourly or weekly.
```

判定の理由：RateLimit の各フィールド(Status、Utilization、HasUtilization、ResetsAt、Type)の説明は定義とコメントに一致する。

## ブロック 3：正しい

```text
UsageMonitor has a Limit threshold, an AllowCredits flag that disables utilization-based stopping, and mutex-protected state. That state holds the latest event per limit type, a baseline utilization, stop and auth flags, a reason, and recorded samples. The type is safe for concurrent use.
```

判定の理由：Limit、AllowCredits と、mutex で保護される内部状態の説明は構造体の定義に一致し、公開メソッドはいずれもロックを取って状態を扱う。

## ブロック 4：正しい

```text
Observe stores the latest event per limit type and sets the baseline from the first one seen. It ignores events without utilization, such as API-key runs. Unless AllowCredits is set, it stops the monitor once utilization reaches Limit.
```

判定の理由：使用率のない出来事は無視し、種類ごとの最新と最初の使用率を基準として保存し、AllowCredits でなければ Limit 以上で止めるという動作は Observe と一致する。

## ブロック 5：正しい

```text
StopForCredits halts the monitor when credits are required, even if AllowCredits is set. StopForAuth halts it on an authentication failure and marks it as an auth failure, because waiting will not fix that. Only the first stop reason is kept.
```

判定の理由：StopForCredits は AllowCredits を見ずに止め、StopForAuth は auth を立て、stop は最初の理由だけを残すので、説明どおりである。

## ブロック 7：正しい

```text
When the 5-hourly and weekly limits cannot be told apart, the monitor judges by the larger utilization it has received. Record and Estimate build on this. Record stores the current maximum utilization with the call's input token count. Estimate divides the utilization growth since the baseline by the tokens used. From that it projects how many more calls of a given average size fit before Limit. It returns ok false if there is not enough data.
```

判定の理由：どの使用率でも Limit 以上なら止まるので大きいほうでの判定になり、Record の記録内容、Estimate の計算、データ不足時に ok が false になる点もコードと一致する。

