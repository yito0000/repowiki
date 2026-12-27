# scripts-eval-ddl-main（1 回目）

ソース：[scripts/eval/ddl/main.go](../../../../../scripts/eval/ddl/main.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
This file is the entry point of a command that evaluates repowiki's PostgreSQL DDL parser. It applies a repository's migrations (golang-migrate, goose) or schema definitions to PostgreSQL in a throwaway container, treats the table shapes read from the catalog as the truth, and compares them with the tables the parser builds.
```

判定の理由：パッケージのコメントと、main・evalRepo が Postgres.Truth の結果と ParsedTables を Compare で比べる処理に一致する。

## ブロック 2：正しい

```text
A table counts as wrongly shaped if the parser did not build it, or if it differs from the truth in columns, types, nullability, defaults, primary key, unique constraints, foreign keys, number of CHECK constraints, or indexes.
```

判定の理由：冒頭のコメントにある「形を誤ったテーブル」の定義と一致し、これに反するコードは資料にない。

## ブロック 3：正しい

```text
`main` reads flags for the container engine, PostgreSQL image, JSON output file and verbose mode, and requires at least one repository path. It starts one PostgreSQL container named after the process ID, evaluates each repository, prints a report and optionally writes the results as JSON. A repository that fails to evaluate is reported to standard error and skipped.
```

判定の理由：フラグ、引数の必須確認、PID を含むコンテナ名、失敗したリポジトリを標準エラーに出して continue する処理、レポートと任意の JSON 出力のいずれも main のコードと一致する。

## ブロック 4：正しい

```text
`SourceResult` holds the outcome for one schema source: repository, source, origin, file count, and the number of statements the parser could not interpret and skipped. It also records why PostgreSQL could not apply the source, the comparison if one was made, and, in `Prefix`, how many leading files were compared when only part of the source could be applied.
```

判定の理由：SourceResult の各フィールドとそのコメントに一致し、Prefix は手前までのファイルだけで比べたときのファイル数である。

## ブロック 5：正しい

```text
`evalRepo` runs the SQL analyzer on a repository and processes each detected source, excluding ORM models because they have no SQL to apply. For goose sources it keeps only the Up section and records files that declare no transaction. It then applies the files to a database created for that source and compares the result with the parser's tables.
```

判定の理由：ORM の出どころの除外、goose の Up 部分の抽出と no transaction の記録、出どころごとの名前のデータベースでの適用と比較が evalRepo のコードと一致する。

## ブロック 6：正しい

```text
When applying fails with an `ApplyError` at a file other than the first, `evalRepo` compares only the files before the failing one. It does not do this for sources whose path shows they target another DBMS, such as MySQL, SQLite or Oracle. The original apply error stays in the result either way.
```

判定の理由：ApplyError かつ k > 0 かつ otherDBMS に一致しない場合だけ comparePrefix を呼ぶ。r.ApplyError は先に設定され、手前までの比較が失敗しても追記されるだけで元の理由は残る。

## ブロック 7：正しい

```text
`comparePrefix` copies the first k files of a source into a temporary directory, has repowiki analyze them, and compares the result with PostgreSQL's state after applying the same files, so both sides see the same input. Because a schema definition source with a single copied file is identified by the file rather than the directory, it looks up the source ID by the first file.
```

判定の理由：最初の k 個のファイルを一時ディレクトリに写して解析し、同じファイルを適用した正解と比べ、最初のファイルで出どころの ID を探す処理が comparePrefix のコードと一致する。

## ブロック 8：正しい

```text
`gooseUp` returns the lines of a goose migration between the `+goose Up` and `+goose Down` annotations, normalizing CRLF line endings.
```

判定の理由：gooseUp は CRLF を LF に置き換え、Up の注釈から Down の注釈の手前までの行を返す。

## ブロック 9：正しい

```text
`report` prints a tab-separated row per source, then the overall share of wrongly shaped tables and a count of tables per mismatch reason, including missing tables. Sources without a comparison are shown as not applied and are left out of the totals. In verbose mode it also lists missing tables, extra tables and the details of each mismatch.
```

判定の理由：タブ区切りの行、全体の割合、missing-table を含む理由ごとの件数、比較のない出どころを not applied として合計から除く処理、verbose の詳細出力が report のコードと一致する。

