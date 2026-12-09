# LLM を使う生成と見積もり

`--no-llm` を付けない `repowiki generate` は、`claude -p` を子プロセスとして呼び、ファイル、パッケージ、モジュールの要約をページに組み込む。
要約の段落の末尾には、根拠にした宣言やファイルへのリンクが「根拠：」として付く。
`--dry-run` は呼び出しの数と入力のトークン数を見積もるだけで、`claude` を呼ばず何も書かない。

## Sub-features

- `llm-dry-run` キャッシュにない呼び出しの数と入力のトークン数を見積もる
- `llm-config` 初回に `.repowiki/config.yaml` を `language: en` で書く
- `llm-summaries` 要約の段落と「根拠：」のリンクをページに書く
- `llm-cache` 済んだ要約を `.repowiki/cache/` に残し、次の回は呼ばない
- `llm-registry` コンポーネントと機能の束ねを `.repowiki/components.yaml` などに固定する

## How to get to it (user POV)

- 対象のリポジトリで `repowiki generate . --out wiki --dry-run` を実行して見積もる
- `claude` にログインした状態で `repowiki generate . --out wiki` を実行する

## Driving it with verify.sh

Preconditions:

- `ID=$($S setup)` で `simple` を対象にした直後である（`.repowiki/` がない）
- `$S doctor $ID` が `claude` の版を出す。ログインしているかは `doctor` では分からず、未ログインなら生成が終了コード `1` で終わる
- 利用上限を使うことを承知している。`simple` では、要約 5 回と概要 1 回の計 6 回の呼び出しで、`--concurrency 1` で 1 分半ほどかかった

- **見積もる。** `$S run $ID dry -- generate . --out wiki --dry-run` を実行する。終了コード `0`、標準出力に `5 of 5 LLM calls are not in the cache` と `dry run: no LLM calls were made and nothing was written`。
- **何も書かないことを確かめる。** `ls -a .verify/runs/$ID/target` に `wiki` も `.repowiki` もない。
- **生成する。** `$S run $ID gen-llm -- generate . --out wiki --concurrency 1` を実行する。終了コード `0`、標準出力に `wrote .repowiki/config.yaml with language: en`、`made 5 LLM calls; total cost $...`、`made 1 LLM call for the product overview`、`wrote 7 pages to wiki`。
- **要約を確かめる。** `$S snap $ID gen-llm-files wiki .repowiki/config.yaml` を実行する。`wiki/index.md` の `## 目的` に英語の段落があり、末尾に `根拠：` とソースへのリンクが続く。`.repowiki/config.yaml` に `language: en` がある。
- **キャッシュを確かめる。** `$S run $ID dry-after -- generate . --out wiki --dry-run` を実行する。標準出力に `0 of 5 LLM calls are not in the cache`。
- **検査と組み合わせる。** `$S run $ID check-after-llm -- check . --out wiki` が終了コード `0` と `repowiki: no problems found` を出す。

## Gotchas

- 進行のメッセージは標準出力に出る。標準エラーが空でも失敗ではない
- 本物の `claude` を呼ぶので、要約の文面は回ごとに変わる。文面ではなく、段落と `根拠：` のリンクがあること、リンク先が対象のソースであることで判定する
- 見積もりの数は要約だけで、コンポーネントや機能の束ね、ユースケースの説明は「up to N more」として別に出る。`simple` ではそれらの呼び出しは起きなかった
- 利用上限に達すると、ページを書かずに終了コード `3` で終わる。済んだ要約はキャッシュに残るので、上限が戻ってから同じ `ID` で再開できる
- 要約の言語は `language` の値で決まり、見出しと表の列名は日本語に固定されている。英語の本文と日本語の見出しが混ざるのは仕様である
- `--allow-credits` は従量課金に進む。確認で付けるときは、事前に利用者の了承を取る
