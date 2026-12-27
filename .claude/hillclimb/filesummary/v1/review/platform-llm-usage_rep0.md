# platform-llm-usage（1 回目）

ソース：[internal/platform/llm/usage.go](../../../../../internal/platform/llm/usage.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
This file tracks subscription usage limits across all LLM calls and decides whether new calls may start. UsageMonitor gathers the rate limit events, and also stops the run on exhausted credits or failed authentication.
```

判定の理由：UsageMonitor は Observe で利用上限の出来事を集め、Stopped で新しい呼び出しの可否を返す。StopForCredits と StopForAuth による停止もコードどおりである。

## ブロック 2：正しい

```text
RateLimit describes the state of a subscription limit as read from Claude Code's rate_limit_event. It holds a status (allowed, allowed_warning or rejected), the utilization from 0 to 1 with a flag saying whether the event included it, the reset time, and the limit type, such as five-hour or weekly.
```

判定の理由：RateLimit の各フィールド(Status、Utilization、HasUtilization、ResetsAt、Type)とそのコメントに一致する。

## ブロック 3：正しい

```text
Even when the two limits (five-hour and weekly) cannot be told apart, the monitor judges by the larger of the utilizations it has received.
```

判定の理由：Observe は受け取った使用率のどれかが Limit 以上なら止め、その停止は解除されないため、大きいほうの使用率で判定するという説明と一致する。

## ブロック 4：正しい

```text
Observe ignores events that carry no utilization, as happens when running with an API key. Otherwise it keeps the latest event per limit type and takes the first utilization seen as the baseline. It stops the monitor once utilization reaches Limit, unless AllowCredits is set.
```

判定の理由：HasUtilization が偽なら何も記録せずに戻り、それ以外は種類ごとの最新と最初の baseline を記録し、AllowCredits でなければ Limit 以上で止める。コードどおりである。

## ブロック 5：正しい

```text
StopForCredits stops the monitor after a credits_required rejection, even when --allow-credits is in effect.
```

判定の理由：StopForCredits は AllowCredits を確認せずに stop を呼ぶため、--allow-credits の場合でも止まる。

## ブロック 6：正しい

```text
StopForAuth stops the monitor after an authentication failure and marks it so that AuthFailed reports true. Unlike a usage limit, this cannot be resolved by waiting.
```

判定の理由：StopForAuth は stop を呼んで auth を true にし、AuthFailed はその値を返す。待っても再開できない点もコメントに書かれている。

## ブロック 7：正しい

```text
Only the first stop reason is retained. Stopped and AuthFailed are safe to call on a nil monitor and return false, and the monitor's state is guarded by a mutex.
```

判定の理由：stop は未停止のときだけ reason を設定する。Stopped と AuthFailed は nil なら false を返し、状態は mu で保護されている。

## ブロック 8：正しい

```text
Status returns the stop reason and the limit state with the highest utilization. Its ok result is false if no utilization has ever been received.
```

判定の理由：Status は m.reason、m.max()、m.seen を返し、seen は使用率を一度でも受け取ったときだけ true になる。

## ブロック 9：正しい

```text
Record stores the current highest utilization together with a call's input token count. Estimate divides the growth in utilization since the baseline by the total recorded tokens, then uses that rate and the average tokens per call to predict how many calls remain before Limit. It reports ok as false when there is not enough data or no growth, and returns zero calls once the limit is reached.
```

判定の理由：Record は max の使用率と入力トークン数を保存し、Estimate は伸びを総トークン数で割った率と平均トークン数から残りの呼び出し数を求める。データ不足や伸びなしでは ok が false、上限到達後は 0 を返す点も一致する。

