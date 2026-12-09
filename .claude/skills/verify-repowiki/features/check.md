# 生成した文書の検査

`repowiki check <リポジトリ> --out <出力先>` は、生成済みの wiki を現在のリポジトリに照らして検査し、根拠と食い違う記述を報告する。
LLM は呼ばない。報告がなければ `repowiki: no problems found` を出し、終了コードで報告の重さを示す。

## Sub-features

- `check-clean` 生成直後は報告なしで終了コード `0`
- `check-unlisted` ページに手で足した行を「一覧にない記述」として報告し、終了コード `1`
- `check-outdated` 根拠のソースの内容が変わると「古くなった可能性がある」と報告し、終了コード `1`
- `check-moved` 根拠の行がずれただけなら「リンクの行がずれた」と報告し、終了コード `0`
- `check-json` `--format json` で機械可読の報告を出す

## How to get to it (user POV)

- 対象のリポジトリで `repowiki check . --out wiki` を実行する
- CI などで解析するときは `--format json` を付ける

## Driving it with verify.sh

Preconditions:

- `ID=$($S setup)` のあと、`$S run $ID gen -- generate . --out wiki --no-llm` が終了コード `0` で終わっている
- 対象の作業ツリーに変更がない（`git -C .verify/runs/$ID/target status --short` に `wiki/` 以外が出ない）

- **生成直後。** `$S run $ID check-clean -- check . --out wiki` を実行する。終了コード `0`、標準出力に `repowiki: no problems found`。
- **手で足した行。** `echo "手で足した行" >> .verify/runs/$ID/target/wiki/modules/example.com/simple/pkg/internal/core/index.md` のあと、`$S run $ID check-unlisted -- check . --out wiki` を実行する。終了コード `1`、出力に `modules/example.com/simple/pkg/internal/core/index.md: not in .evidence.json: 手で足した行`。
- **JSON の報告。** 続けて `$S run $ID check-json -- check . --out wiki --format json` を実行する。標準出力の `reports` に `"kind": "unlisted"` と `"excerpt": "手で足した行"` の要素が一つある。確かめたら `$S run $ID gen -- generate . --out wiki --no-llm` で作り直す。
- **ソースの内容の変更。** 対象の `internal/core/a.go` の `// Run runs the runner.` を `// Run runs the runner twice.` に変え、`$S run $ID check-outdated -- check . --out wiki` を実行する。終了コード `1`、`may be outdated:` の行が `[example.com/simple/internal/core#Runner.Run]` を根拠として、`design/usecases.md` とパッケージのページについて出る。対象の中で `git checkout -- internal/core/a.go` で戻す。
- **行のずれ。** `internal/core/a.go` の先頭に `// header` と空行を足し、`$S run $ID check-moved -- check . --out wiki` を実行する。終了コード `0`、`link line moved:` の行だけが出る。戻したあと `$S run $ID check-restored -- check . --out wiki` が `no problems found` を出す。

## Gotchas

- `check` が読むのはコミットではなく作業ツリーである。ソースを戻し忘れると、後の手順の報告が混ざる
- 報告はページと根拠ごとに一行で、一つの変更から複数の行が出る。件数ではなく、`may be outdated` などの種類と根拠のノードで判定する
- 標準ライブラリを根拠にした記述は、生成時と検査時の Go の版が違うと古くなった可能性として報告される。同じ実行の中では版は変わらない
- 機能別リファレンス（`reference/`）がない出力では、「どのページにも載っていない」の報告は検査しない。`--no-llm` の出力では出ない
