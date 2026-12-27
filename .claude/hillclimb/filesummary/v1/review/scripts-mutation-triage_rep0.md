# scripts-mutation-triage（1 回目）

ソース：[scripts/mutation/triage.go](../../../../../scripts/mutation/triage.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 11 ブロック

## ブロック 1：正しい

```text
This file holds the triage logic for mutation testing results. It reads a Gremlins report and a ledger of mutants that were judged acceptable to survive, then works out which survivors still need attention and which ledger entries are out of date.
```

判定の理由：ParseReport、ParseAccepted、Triage の役割と一致する。

## ブロック 2：正しい

```text
A Mutant is one mutation listed in the Gremlins report. Its ID has the form of file path, function, and type with a sequence number. Because the ID contains no line number, edits outside the function do not change it.
```

判定の理由：Mutant のコメントにある ID の形式と、行番号を含まないという説明に一致する。

## ブロック 3：正しい

```text
The File method takes the part of the ID before the first colon, which is the file path relative to the module root. The Package method returns the directory of that file.
```

判定の理由：File は最初のコロンより前を返し、Package はそのパスに path.Dir を適用して返す。

## ブロック 4：正しい

```text
ParseReport decodes the JSON written by the Gremlins unleash command with its output option. It flattens the mutations of all files into a single list and returns a wrapped error if decoding fails.
```

判定の理由：JSON をデコードして全ファイルの Mutations を一つのスライスにまとめ、失敗時は %w で包んだエラーを返す。

## ブロック 5：正しい

```text
ParseAccepted reads the ledger, where each line holds an ID, a tab, and a reason. Blank lines and lines starting with # are skipped, and a line without a reason is an error.
```

判定の理由：空行と # で始まる行を読み飛ばし、理由が空ならエラーを返すコードと一致する。

## ブロック 6：正しい

```text
ParseAccepted also rejects an ID that appears twice, so each accepted mutant has exactly one recorded reason.
```

判定の理由：同じ ID が既に map にあればエラーを返すので、記述どおりである。

## ブロック 7：正しい

```text
Result separates the outcome into open survivors that have not been judged, the count of accepted survivors, the per-package count of uncovered mutants, and stale ledger IDs. Open mutants should either get a new test or be added to the ledger with a reason.
```

判定の理由：Result の四つのフィールドとそのコメントに一致する。

## ブロック 8：正しい

```text
Uncovered mutants are counted per package and are not judged one by one. In packages whose tests live in another package, most gaps fall into this count, so an empty open list does not mean there are no gaps.
```

判定の理由：NotCovered のコメントと、パッケージごとに数える Triage の処理に一致する。

## ブロック 9：正しい

```text
A ledger entry is stale when its mutant was killed or has disappeared from the report. Mutants with an undetermined outcome, such as a timeout, are not treated as stale because they may survive again on the next run.
```

判定の理由：Triage は !found または KILLED の ID を Stale とし、時間切れなどは対象にしない。報告にあるパッケージに限る条件は省かれているが、誤りではない。

## ブロック 10：正しい

```text
Triage looks for stale entries only in packages that have mutants in the report. It derives that set from the report rather than from the directory arguments, because Gremlins also reports mutants of untested child packages under the directory it runs on.
```

判定の理由：ran を報告の変異体から作って古い行の判定に使っており、理由も Triage のコメントと一致する。

## ブロック 11：正しい

```text
Triage sorts open mutants by file, line, and column, and sorts stale IDs, so the output order is stable.
```

判定の理由：Open をファイル、行、列の順に並べ、Stale を sort.Strings で並べるので、同じ入力に対する出力順は一定になる。

