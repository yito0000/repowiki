# scripts-eval-ddl-main（2 回目）

ソース：[scripts/eval/ddl/main.go](../../../../../scripts/eval/ddl/main.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 2・確かめられない 0・全 8 ブロック

## ブロック 7：細かい矛盾

```text
gooseUp extracts the lines between the goose Up marker and the Down marker, normalizing CRLF line endings. It uses case-insensitive regular expressions for the Up, Down and no-transaction markers.
```

判定の理由：gooseUp が no transaction の正規表現も使うという記述が誤り。gooseUp が使うのは gooseUpRe と gooseDownRe だけで、gooseNoTx は goose の出どころを読むときに呼び出し元の evalRepo が使う。どの入力でも当てはまらないが、使う場所の取り違えにとどまり、抽出の動作の理解は変わらない。

```go
				noTx[f] = gooseNoTx.Match(data)
				data = gooseUp(data)
```

## ブロック 8：細かい矛盾

```text
report prints a tab-separated line per source with file, skipped, table and wrong counts and the error rate. Sources that were not applied show the first line of the error instead. It ends with a total and a count of tables per mismatch reason, including missing tables. In verbose mode it also lists missing tables, extra tables and per-table mismatch details. firstLine truncates messages to 160 characters.
```

判定の理由：firstLine が 160 文字に切り詰めるという記述が不正確。len(s) と s[:160] はバイト単位なので、ASCII 以外の文字を含む長いメッセージでは 160 文字より短く切れる。ASCII のメッセージなら記述どおりで、ほかの記述は report と一致する。

```go
	if len(s) > 160 {
		s = s[:160] + "…"
	}
```

## ブロック 1：正しい

```text
This file is the entry point of the ddl evaluation command. It applies a repository's PostgreSQL migrations or schema definitions to a throwaway containerized PostgreSQL and compares the resulting catalog with the tables built by repowiki's SQL parser. Tables whose shape differs, or that the parser did not build, are counted as wrongly shaped.
```

判定の理由：コンテナの PostgreSQL に適用してカタログとパーサの結果を比べ、形の違うテーブルと欠けたテーブルを誤りとして数えるという説明は、コードと一致する。

## ブロック 2：正しい

```text
The main function reads flags for the container engine, image, JSON output path and verbosity. It starts one Postgres container, evaluates each repository given as an argument, prints a report, and optionally writes the detailed results as JSON. A repository that fails is logged and skipped rather than stopping the run.
```

判定の理由：フラグ、コンテナの起動、リポジトリごとの評価、失敗時に stderr へ出して continue する動作、レポートと任意の JSON 出力は、いずれも main のとおり。

## ブロック 3：正しい

```text
SourceResult holds the outcome for one schema source: repo, source ID, origin, file count, number of statements the parser skipped, any apply error, the comparison, and a prefix count. A nonzero prefix means only that many leading files were compared because a later file failed to apply.
```

判定の理由：SourceResult のフィールドと、Prefix が 0 でないときの意味は、構造体の定義と evalRepo の処理に一致する。

## ブロック 4：正しい

```text
evalRepo analyzes a repository with the SQL analyzer and skips ORM-model sources because they have no SQL to apply. For each other source it reads the files, and for goose sources it keeps only the Up section and records the no-transaction marker. It then builds the truth in a per-source database and compares it with the parsed tables.
```

判定の理由：ORM の出どころを飛ばすこと、goose の Up 部分の抽出と no transaction の記録、出どころごとの DB 名での正解の作成と比較は、evalRepo のとおり。

## ブロック 5：正しい

```text
When applying a source stops at a particular file, and the source path does not look like another DBMS (MySQL, SQLite, and similar), evalRepo falls back to comparing only the files before the failing one. The failure reason is kept in the result, and any failure of the prefix comparison is appended to it.
```

判定の理由：ApplyError かつ otherDBMS に一致しないとき、失敗したファイルの手前までを比べ、その比較の失敗を ApplyError に追記する動作はコードと一致する。先頭のファイルで失敗したときは手前のファイルがないため比較しないが、記述とは矛盾しない。

## ブロック 6：正しい

```text
comparePrefix copies the first k files of a source into a temporary directory and runs the analyzer on that copy. It then compares the result with the truth from applying the same k files. It looks the source up by its first file, because a single-file schema source gets a file ID instead of a directory ID.
```

判定の理由：最初の k 個のファイルを一時ディレクトリに写して解析し、同じ k 個を適用した正解と比べ、最初のファイルで出どころを探す動作は comparePrefix のとおり。

