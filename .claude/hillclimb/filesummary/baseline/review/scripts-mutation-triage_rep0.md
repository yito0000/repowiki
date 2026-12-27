# scripts-mutation-triage（1 回目）

ソース：[scripts/mutation/triage.go](../../../../../scripts/mutation/triage.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
This file holds the pure triage logic of the mutation-testing helper. It reads a Gremlins JSON report and a ledger of accepted surviving mutants, then sorts the mutants into those still needing a decision, those already accepted, and ledger entries that have gone stale.
```

判定の理由：報告のJSONと台帳を読み、Open・Accepted・Staleに分ける処理はコードのとおり。

## ブロック 2：正しい

```text
Mutant models one mutation from the report, with ID, type, status, line and column. The ID has the form file path, function and kind plus a sequence number, with no line number, so edits outside the function do not change it. File takes the module-relative file path from the ID, and Package is the directory of that file.
```

判定の理由：フィールド、IDの形式、FileとPackageの動作はいずれも構造体の定義、コメント、実装と一致する。

## ブロック 3：正しい

```text
ParseReport decodes the JSON written by gremlins unleash -o and flattens the mutations of every file into one list. A decode failure is returned as a wrapped error.
```

判定の理由：全ファイルのmutationsを一つのスライスにまとめ、デコードの失敗は%wで包んで返しており、記述どおり。

## ブロック 4：正しい

```text
ParseAccepted reads the ledger of surviving mutants judged acceptable. Each line is an ID and a reason separated by a tab. Blank lines and lines starting with # are skipped. A line without a reason, or a repeated ID, is an error that reports the line number.
```

判定の理由：タブ区切り、空行と#行の読み飛ばし、理由なしとID重複を行番号付きの誤りにする点はすべてコードと一致する。

## ブロック 5：正しい

```text
Result summarizes the report against the ledger. Open lists surviving mutants not yet judged. Accepted counts surviving mutants already in the ledger. NotCovered counts, per package, mutants that the package's own tests never run, so an empty Open does not prove there are no gaps. Stale lists ledger IDs that were killed or have disappeared from the report.
```

判定の理由：Open、Accepted、NotCovered、Staleの説明はResultのコメントとTriageの実装に一致する。

## ブロック 6：正しい

```text
Triage classifies each LIVED mutant as accepted or open and counts NOT COVERED mutants per package. A ledger entry is stale only if its package appears in the report and its mutant is missing or KILLED. Mutants with other statuses, such as timed out, are not treated as stale. Staleness is judged by the packages in the report, not by the directories passed in, because Gremlins also reports child packages that have no tests. Open is sorted by file, line and column, and Stale is sorted alphabetically.
```

判定の理由：分類、NOT COVEREDの集計、古い行の条件、並べ替えの順序はいずれもTriageの実装とコメントに一致する。

