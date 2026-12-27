# scripts-eval-ddl-main（1 回目）

ソース：[scripts/eval/ddl/main.go](../../../../../scripts/eval/ddl/main.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
This command evaluates repowiki's PostgreSQL DDL parser. It applies a repository's migrations or schema files to a disposable PostgreSQL container, treats the resulting catalog as the ground truth, and counts tables whose shape the parser gets wrong.
```

判定の理由：パッケージのコメントと main、evalRepo の処理(コンテナの PostgreSQL への適用、カタログ由来の正解との比較、誤ったテーブルの集計)に一致する。

## ブロック 2：正しい

```text
The entry point starts one PostgreSQL container, evaluates each repository given on the command line, and then prints a report. It can also write the detailed results as JSON. Engine, image, and verbosity are set by flags.
```

判定の理由：main は pg.Start を一度呼び、引数の各リポジトリを evalRepo で評価してから report を出力し、-json 指定時は JSON も書き出す。engine、image、v のフラグも記述どおり。

## ブロック 3：正しい

```text
evalRepo analyzes a repository with the SQL analyzer and skips ORM model sources, since they have no SQL to apply. For each remaining source it reads the files, applies them to a database, and compares the resulting tables with the parser's tables for that source.
```

判定の理由：evalRepo は sqlanalyze.Analyze を呼び、SchemaORM の出どころを飛ばし、残りはファイルを読んで pg.Truth で適用し、ParsedTables の結果と Compare で比べる。

## ブロック 4：正しい

```text
For goose migrations, the file contents are reduced to the Up section before they are applied. A goose no-transaction marker is recorded per file so the apply step can run that file outside a transaction.
```

判定の理由：SchemaGoose の場合に noTx[f] へ gooseNoTx の一致結果をファイルごとに記録し、内容を gooseUp で Up 部分に絞ってから pg.Truth に渡している。

## ブロック 5：正しい

```text
gooseUp returns the part of a goose migration from the Up marker up to the Down marker.
```

判定の理由：gooseUp は Up の印の後から Down の印の手前までの行を集めて返すので、記述どおり。

## ブロック 6：正しい

```text
When a PostgreSQL source stops at a file that cannot be applied, evalRepo still compares the files before it, provided the stop is not at the first file. Other DBMS sources are not compared this way. The result records the prefix length and the stopping reason.
```

判定の理由：ApplyError で otherDBMS に一致せず、止まったファイルの位置 k が 0 より大きいときだけ comparePrefix を呼び、Prefix と ApplyError を結果に残す。

## ブロック 7：正しい

```text
comparePrefix copies the first k files of a source into a temporary directory, runs the parser on that copy, applies the same k files to PostgreSQL, and compares the two sides. It finds the parser's source by matching the first file.
```

判定の理由：comparePrefix は最初の k 個のファイルを一時ディレクトリに写して解析し、同じファイルを PostgreSQL に適用して比べる。出どころは s.Files[0] == files[0] で探している。

## ブロック 8：正しい

```text
SourceResult holds one source's outcome. Skipped counts statements the parser could not interpret, ApplyError explains why PostgreSQL rejected the source, and Comparison is set only when the source could be compared.
```

判定の理由：SourceResult の各フィールドのコメントと、evalRepo で比較できたときだけ Comparison を設定する処理に一致する。

## ブロック 9：正しい

```text
report prints one tab-separated line per source, with table counts, wrong-shape counts, and a rate, followed by an overall total and counts per mismatch reason. In verbose mode it also lists missing and extra tables and each mismatch detail. Error text is cut to its first line and shortened by firstLine.
```

判定の理由：report は出どころごとにタブ区切りの行を出し、最後に合計と理由ごとの件数を出す。verbose 時の missing、extra、詳細の出力と、firstLine による先頭行への切り詰めも記述どおり。

