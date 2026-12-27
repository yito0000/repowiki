# scripts-mutation-triage（2 回目）

ソース：[scripts/mutation/triage.go](../../../../../scripts/mutation/triage.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
This file holds the triage logic for mutation testing. It reads a Gremlins report and a ledger of mutants accepted as survivors, then works out which results still need attention.
```

判定の理由：ParseReport が報告を、ParseAccepted が台帳を読み、Triage が未判断の変異体や古い行を求めるので、記述どおり。

## ブロック 2：正しい

```text
A Mutant is one entry in the Gremlins report. Its ID has the form of file path, function, then mutation type with a sequence number. The ID contains no line number, so edits outside the function do not change it.
```

判定の理由：Mutant のコメントにある ID の形（パス:関数:種類#連番）と、行番号を含まないという説明に一致する。

## ブロック 3：正しい

```text
The File method takes the part of the ID before the first colon as the file path relative to the module root. The Package method returns that file's directory.
```

判定の理由：File は strings.Cut で最初のコロンより前を返し、Package は path.Dir(m.File()) を返すので正しい。

## ブロック 4：正しい

```text
ParseReport decodes the JSON written by gremlins unleash -o and flattens the mutations of all files into one list. A decoding failure is returned as a wrapped error.
```

判定の理由：ParseReport は JSON をデコードして全ファイルの Mutations を一つのスライスに連結し、失敗時は %w で包んだエラーを返す。

## ブロック 5：正しい

```text
ParseAccepted reads the ledger, one ID and reason per line separated by a tab, and skips blank lines and lines starting with #. It returns an error for a line without a reason or for a duplicate ID.
```

判定の理由：空行と # で始まる行を飛ばし、理由のない行と重複した ID でエラーを返すコードに一致する。

## ブロック 6：正しい

```text
Result separates surviving mutants that have not been judged (Open) from a count of survivors already accepted in the ledger (Accepted). Open is sorted by file, line and column. Each open mutant is meant to be handled by adding a test or by recording it in the ledger with a reason.
```

判定の理由：Open は未判断の生き残り、Accepted は許容済みの数で、Open はファイル、行、列の順に並べられる。対処の方法もコメントどおり。

## ブロック 7：正しい

```text
NotCovered counts, per package, the mutants that the package's tests never execute. They are not judged one by one. Where tests live in a different package, most gaps fall into this count, so an empty Open list does not mean there are no gaps.
```

判定の理由：NOT COVERED の変異体をパッケージごとに数えており、Open が空でも穴がないとは言えないという説明もコメントに一致する。

## ブロック 8：正しい

```text
Stale lists ledger IDs that were killed or have disappeared from the report, and so should be removed from the ledger. Mutants with no verdict, such as TIMED OUT, are not treated as stale because they may survive again on a later run.
```

判定の理由：Stale には報告にない ID か KILLED の ID が入り、TIMED OUT などは入らない。対象が報告にあるパッケージに限られる点は省略だが、誤りではない。

## ブロック 9：正しい

```text
Triage looks for stale ledger lines only in packages that have mutants in the report, rather than in the directories passed as arguments. This is because Gremlins also reports mutants from child packages without tests under the directory it was run on.
```

判定の理由：ran は報告の変異体のパッケージから作られ、台帳の古い行はその中だけで探される。理由もコメントの説明に一致する。

