# scripts-mutation-triage（2 回目）

ソース：[scripts/mutation/triage.go](../../../../../scripts/mutation/triage.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
This file holds the pure triage logic of the mutation-testing helper. It reads a Gremlins mutation report and a ledger of accepted surviving mutants, then sorts the report into open, accepted, not-covered and stale items.
```

判定の理由：報告と台帳を io.Reader から読み、Triage が Open・Accepted・NotCovered・Stale に分けるという説明はコードと一致する。

## ブロック 2：正しい

```text
Mutant is one mutation from a Gremlins report, with an ID, type, status, line and column. The ID has the form file path:function:kind#sequence and has no line number, so edits outside a function do not change it. File takes the module-relative path from the ID before the first colon, and Package is the directory of that file.
```

判定の理由：構造体のフィールド、ID の形式、最初のコロンで切る File、path.Dir を返す Package の説明はいずれもコードとコメントに一致する。

## ブロック 3：正しい

```text
ParseReport decodes the JSON that gremlins unleash -o writes. It flattens the mutations of all files into one list and wraps decoding errors.
```

判定の理由：ParseReport は全ファイルの mutations を一つのスライスにまとめ、デコードの誤りを %w で包んで返すので正しい。

## ブロック 4：正しい

```text
ParseAccepted reads the ledger of surviving mutants judged acceptable. Each line is an ID and a reason separated by a tab. Blank lines and lines starting with # are skipped. A line with no reason or a repeated ID is an error that names the line number.
```

判定の理由：タブ区切り、空行と # 行の読み飛ばし、理由なしと ID の重複を行番号付きの誤りにする点はすべてコードどおり。

## ブロック 5：正しい

```text
Result holds the outcome of checking a report against the ledger. Open lists surviving mutants not yet judged. Accepted counts surviving mutants the ledger allows. NotCovered counts, per package, mutants that the package's own tests never run. Stale lists ledger IDs that were killed or vanished from the report. Mutants that timed out are not treated as stale, because they may survive on a later run.
```

判定の理由：Result の各フィールドの意味と、時間切れの変異体を古いとしない点は、コメントと Triage の条件（!found || st == killed）に一致する。

## ブロック 6：正しい

```text
Triage counts not-covered mutants per package. It puts each LIVED mutant either in the accepted count or in Open, and sorts Open by file, line and column. A ledger entry is stale only if its package appears in the report and its mutant was killed or is missing. Packages are taken from the report, not from the directories passed in, because Gremlins also reports child packages that have no tests. Stale IDs are sorted.
```

判定の理由：LIVED の振り分け、Open の並べ替え順、報告にあるパッケージに限った Stale の判定、Stale の整列はすべてコードどおり。

