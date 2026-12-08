# repowiki の確認の地図

repowiki の、使う人から見える振る舞いを確かめる手順の一覧である。
動かす前にこの索引を読み、該当する機能のファイルを手順として使う。

## 前提

- `S=.claude/skills/verify-repowiki/verify.sh` と置き、リポジトリのルートで Git Bash から実行する
- `ID=$($S setup)` で、`internal/analyze/golang/testdata/simple` をコピーした対象を用意する
- `$S doctor $ID` が `doctor: OK` を出すことを確かめる
- この実行で `setup` した対象以外では動かさない

既定の対象 `simple` は、`cmd/app` の `main`、`internal/core` のパッケージ、テスト関数 2 つを持つ。
`--no-llm` の `generate` は、`index.md`、モジュールのページ、パッケージのページ 2 つ、設計書 3 つ（`architecture.md`、`usecases.md`、`testing.md`）の 7 ページを書く。

## 操作の決まり

- どの手順も、`setup` 直後の状態から始める。前提が違う手順は、その手順の前提に書く
- コマンドと引数は書いてあるとおりに使う
- repowiki は `$S run $ID <名前> -- <引数>` で実行し、書き出したファイルは `$S snap` で残す
- 対象のソースを変えたら、次の手順の前に対象の中で `git checkout -- <パス>` で戻す

## 証拠と未確認の報告

- コマンドの証拠は、引数、標準出力、標準エラー、終了コードである
- ファイルを書く操作の証拠には、書いたファイルの一覧と、確かめたページの中身を含める
- 報告を確かめるときは、報告を起こす変更の前と後の両方の `check` を残す
- 辿れなかった入口は、試したコマンドと満たせなかった前提を書いて報告する
- 別の入口で確かめたことを、試していない入口の確認として報告しない

## 機能の項目の形式

各ファイルは、H1 の題と、使う人から見える振る舞いを述べる段落で始まり、次の四つの H2 をこの順に持つ。

1. `Sub-features`：短い ID と一行の説明
2. `How to get to it (user POV)`：使う人の入口
3. `Driving it with verify.sh`：`Preconditions:` で始め、操作、コマンド、観察できる結果を組にした項目
4. `Gotchas`：確認を無駄にしたり無効にしたりする落とし穴

## 機能

- [事実だけの wiki の生成](./generate-no-llm.md)：`generate --no-llm` が書くページと補助のファイル
- [LLM を使う生成と見積もり](./generate-llm.md)：`generate --dry-run` の見積もりと、`claude` を呼ぶ `generate`
- [生成した文書の検査](./check.md)：`check` の報告の種類と終了コード
- [閲覧用の HTML の書き出し](./html.md)：`html` の書き出しと、出力先の扱い
