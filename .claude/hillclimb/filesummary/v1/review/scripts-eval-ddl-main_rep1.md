# scripts-eval-ddl-main（2 回目）

ソース：[scripts/eval/ddl/main.go](../../../../../scripts/eval/ddl/main.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 4：重い矛盾

```text
SourceResult holds the outcome for one schema source. It records the number of statements the parser could not interpret and skipped, the reason PostgreSQL could not apply the source, and the prefix length when only the files before a failing one were compared (0 means the whole source was compared).
```

判定の理由：「Prefix が 0 なら全体を比べた」は誤り。最初のファイルで適用に失敗した場合、パスが他の DBMS を示す場合、手前までの比較も失敗した場合は、Prefix は 0 のままで Comparison も nil であり、何も比較されていない。

```go
			if ae, ok := err.(*ApplyError); ok && !otherDBMS.MatchString(src.ID) {
				if k := indexOf(src.Files, ae.File); k > 0 {
					if cmp, err := comparePrefix(ctx, pg, abs, db, src, k, contents, noTx); err == nil {
						r.Prefix, r.Comparison = k, cmp
					} else {
						r.ApplyError += "; the prefix could not be compared either: " + err.Error()
					}
				}
			}
```

## ブロック 1：正しい

```text
The ddl command evaluates repowiki's PostgreSQL DDL parser. It applies a target repository's migrations (golang-migrate or goose) or schema definitions, in order, to PostgreSQL in a throwaway container. The table shapes read from the catalog serve as ground truth for the tables the parser builds.
```

判定の理由：パッケージのコメントと evalRepo の処理（Truth で適用し、Compare で比較）に一致する。

## ブロック 2：正しい

```text
A table counts as having a wrong shape when columns, types, nullability, defaults, primary key, unique constraints, foreign keys, the number of CHECK constraints or indexes disagree. Tables the parser did not build are counted as wrong too.
```

判定の理由：冒頭のコメントが挙げる食い違いの項目と、組み立てられなかったテーブルも数えるという説明に一致する。

## ブロック 3：正しい

```text
main takes one or more repository paths, with flags for the container engine, PostgreSQL image, JSON output file and verbose mismatch listing. It starts one container for the whole run and prints a report. A repository whose evaluation fails is logged to standard error and skipped.
```

判定の理由：引数とフラグ、コンテナを一度だけ起動すること、evalRepo の失敗を標準エラーに出して continue することが、いずれも main のコードと一致する。

## ブロック 5：正しい

```text
evalRepo analyzes a repository with the SQL analyzer and, for each source, applies its files to a separate database and compares the result with the parsed tables. ORM sources are skipped because they have no SQL that can be applied. For goose sources only the Up section is applied, and files marked as no-transaction are flagged.
```

判定の理由：ORM の出どころを飛ばすこと、出どころごとに番号付きの DB 名を使うこと、goose では Up の部分だけを使い noTx を記録することが、evalRepo のコードと一致する。

## ブロック 6：正しい

```text
When applying stops at a file other than the first, evalRepo falls back to comparing only the files before it. The fallback is not attempted for sources whose path indicates another DBMS, such as MySQL, SQLite or Oracle.
```

判定の理由：k > 0 の条件と otherDBMS の正規表現による除外が、コードと一致する。

## ブロック 7：正しい

```text
comparePrefix copies the first k files into a temporary directory so the parser sees the same input as PostgreSQL. Because a schema definition source with a single copied file gets a file ID instead of a directory ID, it locates the parsed source by its first file.
```

判定の理由：最初の k 個のファイルを一時ディレクトリに写し、先頭のファイルが一致する出どころの ID を使う処理と一致する。

## ブロック 8：正しい

```text
gooseUp returns the part of a goose migration from the "+goose Up" marker up to the "+goose Down" marker.
```

判定の理由：Up の印の後から Down の印の手前までの行を集めて返すコードと一致する。

## ブロック 9：正しい

```text
report writes a tab-separated row per source, followed by the overall share of wrong tables and a count of tables by mismatch reason. Sources that could not be compared show the first line of the apply error, truncated if long, and are left out of the totals. Verbose mode also lists missing tables, extra tables and per-table mismatch details.
```

判定の理由：タブ区切りの行、全体の割合、理由ごとの件数、比較できない出どころの扱い（firstLine で切り詰め、合計から除外）、verbose の出力が、いずれも report のコードと一致する。

