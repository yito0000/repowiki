# scripts-eval-ddl-main（2 回目）

ソース：[scripts/eval/ddl/main.go](../../../../../scripts/eval/ddl/main.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 7：重い矛盾

```text
report prints one line per source with its table count and wrong count, plus the prefix note when a partial comparison was used. It tallies mismatch reasons across sources, and verbose mode lists each missing, extra, and mismatched table. The final line gives the overall wrong-shape rate.
```

判定の理由：「最後の行が全体の誤り率を示す」という主張が誤り。total の行の後に理由ごとの集計行が出力されるため、食い違いや欠けたテーブルが一つでもある通常の実行では、最後の行は理由の集計になる。

```go
	fmt.Fprintf(w, "\ntotal: %d of %d tables have a wrong shape (%.1f%%)\n", wrong, total, rate)
	var keys []string
	for k := range reasons {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(w, "  %s: %d tables\n", k, reasons[k])
	}
```

## ブロック 1：正しい

```text
This file is the command entry point of the DDL evaluation tool. It applies a repository's migrations or schema files to a throwaway PostgreSQL container, treats the resulting catalog as ground truth, and compares it with the tables that repowiki's parser built.
```

判定の理由：パッケージのコメントと main、evalRepo の処理のとおりで、使い捨てコンテナの PostgreSQL に適用した結果を正解としてパーサの結果と比べている。

## ブロック 2：正しい

```text
The tool counts a table as wrong when its columns, types, nullability, defaults, keys, unique constraints, foreign keys, CHECK count, or indexes differ from the truth, or when the parser missed it. The totals are reported as a wrong-shape rate.
```

判定の理由：ファイル冒頭のコメントが挙げる食い違いの項目と一致し、report が誤ったテーブルの割合を出力している。

## ブロック 3：正しい

```text
The main function starts a PostgreSQL container with the chosen engine and image, then evaluates each repository argument in turn. Repositories that fail to evaluate are reported on stderr and skipped. Results are printed as a table and optionally written to a JSON file.
```

判定の理由：main は指定のエンジンとイメージでコンテナを起動し、リポジトリを順に評価する。失敗は stderr に出して continue し、表の出力と任意の JSON 出力を行う。

## ブロック 4：正しい

```text
evalRepo analyzes a repository's SQL sources and skips ORM model sources, since they have no SQL to apply. For goose sources it keeps only the Up part of each file and records whether the file opts out of a transaction. Each source gets its own database name derived from the repository and index.
```

判定の理由：ORM の出どころを飛ばすこと、goose の Up 部分の抽出と no transaction の記録、リポジトリ名と番号によるデータベース名は、いずれも evalRepo のコードと一致する。

## ブロック 5：正しい

```text
When a PostgreSQL source fails partway through its files, evalRepo compares only the files before the failing one on both sides, so the parser is still measured. Sources that are clearly for other database systems, judged by their path, are not given this fallback.
```

判定の理由：ApplyError で止まったファイルの位置 k が 0 より大きいとき、手前の k 個だけを comparePrefix で比べる。otherDBMS にパスが一致する出どころは対象外で、記述と一致する。

## ブロック 6：正しい

```text
comparePrefix copies the first k files of a source into a temporary directory and runs the parser on that copy. It then applies the same files to PostgreSQL and compares the two results. The source ID is found by matching the first file, because a single-file schema is identified by file rather than directory.
```

判定の理由：最初の k 個のファイルを一時ディレクトリに写して解析し、同じファイルを PostgreSQL に適用して比べる。ID を最初のファイルの一致で探す理由もコメントのとおりである。

