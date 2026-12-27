# scripts-mutation-triage（2 回目）

ソース：[scripts/mutation/triage.go](../../../../../scripts/mutation/triage.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 0・確かめられない 1・全 6 ブロック

## ブロック 1：重い矛盾

```text
This file holds the data model and triage logic for the mutation-testing report produced by Gremlins. It reads the JSON report, reads a ledger of mutants accepted as surviving, and classifies each surviving mutant as open, accepted, not covered, or stale.
```

判定の理由：「生き残った変異体を open / accepted / not covered / stale に分類する」という主張が誤り。生き残り(LIVED)は Open か Accepted にしか分かれず、NotCovered は状態が NOT COVERED の変異体の数、Stale は殺されたか報告から消えた台帳の ID なので、NOT COVERED の変異体や古い台帳行がある通常の実行で成り立たない。

```go
	for id := range accepted {
		st, found := status[id]
		if ran[(Mutant{ID: id}).Package()] && (!found || st == killed) {
			res.Stale = append(res.Stale, id)
		}
	}
```

## ブロック 2：確かめられない

```text
A mutant is identified by a path, function, and mutation type plus a sequence number, without line numbers, so its ID survives edits outside the function. The file is named by the report's Gremlins output format and is written in Japanese comments.
```

判定の理由：ID の形式と、行番号を含まず関数の外の編集で変わらない点は正しい。しかし「ファイルは Gremlins の出力形式によって名付けられている」という主張は、ファイル名の由来を示す記述が資料になく確かめられない。

## ブロック 3：正しい

```text
Mutant exposes its source file and package directory by splitting the ID at the first colon, so package membership is derived from the ID rather than stored separately.
```

判定の理由：File() は strings.Cut で ID を最初のコロンで切り、Package() はその path.Dir を返すので、パッケージは ID から導かれるという記述は正しい。

## ブロック 4：正しい

```text
ParseAccepted reads a tab-separated ledger of mutant ID and reason, skipping blank lines and comment lines. It rejects lines without a reason and duplicate IDs, so every accepted survivor must carry a documented justification.
```

判定の理由：ParseAccepted は空行と # で始まる行を読み飛ばし、理由のない行と重複した ID をエラーにしており、記述どおりである。

## ブロック 5：正しい

```text
Triage sorts surviving mutants that are not in the ledger into Open, counts ledger-accepted survivors, and tallies NOT COVERED mutants per package. It only reports a ledger entry as Stale when its package ran in this report and the entry was killed or is missing, because timed-out mutants may return to Lived later.
```

判定の理由：台帳にない LIVED を Open に入れ、台帳にあるものを数え、NOT COVERED をパッケージごとに集計する。Stale の条件(パッケージが報告にあり、殺されたか消えた)と時間切れを除く理由も、コードとコメントに一致する。

## ブロック 6：正しい

```text
Packages are decided from the mutants present in the report, not from the directories passed on the command line, since Gremlins also reports mutants in untested child packages. The NotCovered count is kept separately because packages whose tests live elsewhere can have no Open items while still having real gaps.
```

判定の理由：対象パッケージは報告の変異体から ran に記録して決めており、テストのない子パッケージの事情と NotCovered を別に数える理由もコメントの説明と一致する。

