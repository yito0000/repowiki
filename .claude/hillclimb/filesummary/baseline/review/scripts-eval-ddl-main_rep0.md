# scripts-eval-ddl-main（1 回目）

ソース：[scripts/eval/ddl/main.go](../../../../../scripts/eval/ddl/main.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 9 ブロック

## ブロック 3：細かい矛盾

```text
main parses the flags engine, image, json and v, and requires at least one repository argument. It starts one Postgres container named after the process ID and stops it on exit. It evaluates each repository in turn, skipping any that fail with an error on stderr. It then prints the report and optionally writes the results as indented JSON.
```

判定の理由：「終了時にコンテナを止める」が常には成り立たない。-json の出力ファイルの書き込みに失敗した場合は os.Exit(1) で終了するため、defer した pg.Stop() が実行されない。通常の終了では記述どおりに止まる。

```go
		if err := os.WriteFile(*jsonOut, data, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
```

## ブロック 1：正しい

```text
This file is the entry point of the ddl evaluation command. It evaluates repowiki's PostgreSQL DDL parser by applying a repository's migrations or schema files to a throwaway containerized PostgreSQL. It then compares the catalog-derived tables with the tables repowiki built.
```

判定の理由：パッケージコメントと main、evalRepo の処理のとおりで、使い捨てコンテナの PostgreSQL に適用した結果のカタログと repowiki のテーブルを比べている。

## ブロック 2：正しい

```text
A table counts as wrongly shaped if its columns, types, nullability, defaults, keys, constraints or indexes differ from the truth, or if the parser did not build it at all. Supported inputs are golang-migrate and goose migrations and schema definitions.
```

判定の理由：ファイル先頭のコメントにある「形を誤ったテーブル」の定義と対象の入力に一致し、report も Missing と Mismatches を理由として集計している。

## ブロック 4：正しい

```text
SourceResult holds the result for one schema source: the repo, source ID, origin, file count and the number of statements the parser skipped. It also holds the apply error, the optional comparison, and a prefix count. The prefix is nonzero when only the first files could be compared because a later file failed to apply.
```

判定の理由：SourceResult の各フィールドとコメントに一致し、Prefix は手前までの比較が成功したときだけ k(0 より大きい)になる。

## ブロック 5：正しい

```text
evalRepo analyzes a repository with the SQL analyzer and skips ORM-origin sources, which have no applicable SQL. For each remaining source it reads the files, extracts the Up section of goose files and records the no-transaction marker. It applies the files to a per-source database to get the truth, then compares that with the parsed tables.
```

判定の理由：evalRepo は ORM の出どころを飛ばし、goose の Up 部分とトランザクションなしの印を取り出し、出どころごとの DB 名で Truth を呼んで比べており、記述どおりである。

## ブロック 6：正しい

```text
When applying fails partway with an ApplyError and the source is not recognizably for another DBMS, evalRepo compares only the files before the failing one. The otherDBMS pattern matches path names such as mysql, sqlite or oracle to exclude those sources. If the prefix comparison also fails, that reason is appended to the apply error.
```

判定の理由：ApplyError かつ otherDBMS に一致しない場合に、止まったファイルの手前までを comparePrefix で比べ、それも失敗すれば理由を ApplyError に追記しており、記述どおりである。

## ブロック 7：正しい

```text
comparePrefix copies the first k files of a source into a temporary directory and has repowiki analyze that copy. It looks up the source ID again, because a single copied file changes the ID of a schema-definition source. It then applies the same files to PostgreSQL and compares the two results.
```

判定の理由：comparePrefix は最初の k 個のファイルを一時ディレクトリに写して解析し、最初のファイルで ID を探し直してから、同じファイルを適用した正解と比べており、記述どおりである。

## ブロック 8：正しい

```text
gooseUp returns only the lines between the goose Up marker and the Down marker, with CRLF normalized. Regular expressions also detect the no-transaction marker.
```

判定の理由：gooseUp は CRLF を LF に直し、Up の印から Down の印の手前までの行だけを返す。gooseNoTx の正規表現がトランザクションなしの印を検出する。

## ブロック 9：正しい

```text
report prints a tab-separated row per source. Sources that were not applied show the first line of the error, and prefix comparisons carry a note. In verbose mode it lists missing tables, extra tables and per-table details. It ends with the total wrong-table rate and counts of tables per mismatch reason. firstLine truncates messages to the first line and at most 160 bytes.
```

判定の理由：report の行の形式、注記、verbose の出力、合計と理由ごとの件数は記述どおりで、firstLine も最初の行を 160 バイトで切り詰めている(切ったときは省略記号を付ける)。

