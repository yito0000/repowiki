# platform-llm-usage（2 回目）

ソース：[internal/platform/llm/usage.go](../../../../../internal/platform/llm/usage.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 11 ブロック

## ブロック 1：正しい

```text
This file tracks subscription usage limits across all LLM calls and decides whether a new call may start. UsageMonitor collects rate limit events, records stop conditions, and estimates how many more calls fit under the threshold.
```

判定の理由：UsageMonitor が利用上限の出来事を集め、停止状態を保持し、Estimate で残りの呼び出し数を見積もることはコードとコメントのとおり。

## ブロック 2：正しい

```text
RateLimit is the state of a subscription usage limit, read from Claude Code's rate_limit_event. It carries the status (allowed, allowed_warning or rejected), a utilization from 0 to 1 with a flag saying whether the event included it, the reset time, and the limit type, such as five-hourly or weekly.
```

判定の理由：RateLimit の各フィールドとコメントの内容に一致する。

## ブロック 3：正しい

```text
There can be two limits, five-hourly and weekly, that cannot be told apart. In that case the monitor judges by the larger of the utilizations it has received.
```

判定の理由：型のコメントのとおりで、Observe は受け取ったどの使用率でも Limit 以上なら止めるため、停止の判定は大きいほうの使用率による判定と同じになる。

## ブロック 4：正しい

```text
Observe ignores events without a utilization, such as those from runs that use an API key. Otherwise it keeps the latest state for each limit type, takes the first utilization as the baseline, and stops the monitor once utilization reaches Limit, unless AllowCredits is set. It does not act on the status field.
```

判定の理由：使用率のない出来事の無視、種類ごとの最新の保持、最初の使用率を baseline とすること、AllowCredits でない場合の Limit 以上での停止、Status を見ないことは、いずれも Observe のとおり。

## ブロック 5：正しい

```text
StopForCredits stops the monitor after a credits_required rejection, even when --allow-credits is in effect.
```

判定の理由：StopForCredits は AllowCredits を確認せずに stop を呼ぶため、記述のとおり。

## ブロック 6：正しい

```text
StopForAuth stops the monitor after an authentication failure, which, unlike a usage limit, cannot be resolved by waiting. AuthFailed reports whether this happened.
```

判定の理由：StopForAuth は停止して auth を true にし、AuthFailed はその値を返す。待っても再開できないこともコメントにある。

## ブロック 7：正しい

```text
Stopping is one-way in this file: stop keeps the first reason and nothing resets the flag. StopForAuth still marks the authentication failure if the monitor had already stopped for another reason, so AuthFailed can be true while the reason names that earlier cause.
```

判定の理由：stop は最初の理由だけを保持し、フラグを戻す処理はない。StopForAuth は停止済みでも auth を true にするため、記述のとおり。

## ブロック 8：正しい

```text
A mutex guards the monitor's internal state. Stopped and AuthFailed also accept a nil monitor and return false, while the other methods have no nil check.
```

判定の理由：内部状態は mu で保護され、nil の確認があるのは Stopped と AuthFailed だけで、どちらも false を返す。

## ブロック 9：正しい

```text
Status returns the stop reason and the limit state with the highest utilization, chosen by max among the latest state of each type. Its ok result is false if no utilization has ever been received.
```

判定の理由：Status は reason、max()、seen を返し、max は種類ごとの最新の状態から使用率が最大のものを選ぶ。seen は使用率を受け取るまで false である。

## ブロック 10：正しい

```text
Record stores a sample when a call finishes, pairing the current highest utilization with the call's input token count. It does nothing until a utilization has been observed.
```

判定の理由：Record は seen が false なら何もせず、そうでなければ max() の使用率と入力のトークン数を組にして追加する。

## ブロック 11：正しい

```text
Estimate divides the utilization growth since the baseline by the total recorded input tokens, then uses that rate and avgTokens to compute how many calls remain before Limit. It returns ok as false when there are no samples, no growth, or no positive token figures, and returns zero calls with ok true when the limit is already reached. It does not consider AllowCredits.
```

判定の理由：計算式、ok が false になる条件、残りが 0 以下のときに 0 と true を返すこと、AllowCredits を参照しないことは、いずれも Estimate のコードのとおり。

