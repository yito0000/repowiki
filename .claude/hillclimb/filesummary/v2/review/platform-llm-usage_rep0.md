# platform-llm-usage（1 回目）

ソース：[internal/platform/llm/usage.go](../../../../../internal/platform/llm/usage.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
This file tracks the subscription usage limit state reported by Claude Code's rate limit events. A UsageMonitor collects these events across all calls and decides whether new calls may start.
```

判定の理由：RateLimit は rate_limit_event から読む利用上限の状態で、UsageMonitor が出来事を集めて Stopped で新しい呼び出しの可否を示すため、記述はコードとコメントに合致する。

## ブロック 2：正しい

```text
RateLimit holds the status (allowed, allowed_warning, or rejected), the utilization from 0 to 1 with a flag for whether it was present, the reset time, and the limit type such as five-hour or weekly. The monitor keeps the latest value per limit type. When two limits cannot be told apart, it judges by the larger utilization.
```

判定の理由：RateLimit の各フィールドと、latest に種類ごとの最新値を保持する点は正しい。Observe は届いた使用率を毎回 Limit と比べ、停止は取り消されないため、種類を区別できない場合も実質的に大きいほうで停止が決まる。

## ブロック 3：正しい

```text
Observe ignores events without utilization, such as those from API key runs. Otherwise it stores the event and stops the monitor once utilization reaches the Limit, unless AllowCredits is set.
```

判定の理由：Observe は HasUtilization が false なら何も保存せずに戻り、それ以外は latest に保存し、AllowCredits でなければ使用率が Limit 以上のときに停止するため、記述どおりである。

## ブロック 4：正しい

```text
StopForCredits and StopForAuth stop the monitor on a credits_required rejection or an authentication failure. Only the auth stop is flagged so AuthFailed reports it, since waiting does not let an auth failure recover.
```

判定の理由：両関数とも stop を呼び、auth を true にするのは StopForAuth だけで、AuthFailed はその値を返す。待っても再開できないという理由もコメントに合致する。

## ブロック 5：正しい

```text
Stopped and Status are read-only queries under the mutex. Stopped reports whether new calls must not start, and Status returns the first stop reason and the highest-utilization limit. Both are nil-safe for Stopped and AuthFailed.
```

判定の理由：Stopped と Status はミューテックス下で値を読むだけで、stop は最初の理由だけを残し、Status は max() の上限を返す。nil の検査があるのは Stopped と AuthFailed であり、末尾の文が挙げる二つの関数と一致する。

## ブロック 6：正しい

```text
Record saves a utilization sample weighted by the call's input token count after each call finishes. Estimate uses these samples to project how many more calls of an average size fit before the Limit is reached, based on utilization growth per input token since the first observed baseline. It returns ok false when there is not enough data.
```

判定の理由：Record は使用率と入力トークン数を標本として保存し、Estimate は標本のトークン合計と baseline からの使用率の伸びで残りの呼び出し数を見積もる。標本がない、伸びがないなどの場合に ok が false になる点も正しい。

