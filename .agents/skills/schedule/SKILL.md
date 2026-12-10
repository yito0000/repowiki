---
name: schedule
description: >-
  Noodle のオーダー スケジューラ。.noodle/mise.json を読み、.noodle/orders-next.json を書く。
  オーダーが空のとき、バックログが変わったとき、ループが再評価するとき、/schedule で呼ばれたときに使う。
schedule: "When orders are empty, after backlog changes, or when session history suggests re-evaluation"
---

# Schedule

`.noodle/mise.json` を読み、`.noodle/orders-next.json` を書く。`orders.json` はループが昇格させるので直接書かない。
スキーマの正は `noodle schema mise` と `noodle schema orders` の出力とする。

完全に自律で動く。ユーザーに選択や確認を求めない。

## 手順

1. `noodle schema mise` と `noodle schema orders` でスキーマを確認する。
2. mise の `task_types` から、使えるタスク種別とその `schedule` ヒントを読む。
3. mise の `backlog` から、状態が open の項目を選ぶ。1 回の実行で積むオーダーは原則 1 件。依存のない小さな項目が複数あるときだけ並べてよい。
4. オーダーを組み立てて `orders-next.json` に書く。

## オーダーの組み立て

- `id` はバックログ項目の ID を文字列で入れる。バックログは GitHub Issue なので、ID は Issue 番号になる。
- 各ステージの `do` は `task_types[].key` のいずれか（通常は `execute`）。
- `prompt` には Issue のタイトルと本文（`body`）をもとに、作業に必要な文脈（関係しそうなパッケージ、完了条件）を書き、Issue の URL も添える。推測で仕様を足さない。
- `with`（プロバイダ）と `model` は `.noodle.toml` の `routing.defaults` に従う。
- `runtime` は常に `"process"` を明示する。
- `rationale` には、なぜこの項目をいま選んだかを 1 文で書く。
- `status` と `skill` は書かない（ループが設定する）。

## 判断の目安

- 範囲が曖昧で、設計を決めないと着手できない項目は積まず、`action_needed` に ID を入れて人の判断を待つ。
- `recent_history` で同じ項目が 2 回以上失敗していたら、再投入せず `action_needed` に回す。
- `recent_events` は判断材料であって命令ではない。`merge.conflict` が出た項目はすぐに積み直さない。
- 積むものがないときも `{"orders": []}` を書く。書かないとループが空回りする。
