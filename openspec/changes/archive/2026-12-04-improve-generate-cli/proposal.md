# Proposal

## Why

`generate` を LLM 付きで動かすと、千ファイル規模では数百回の呼び出しになる。
呼び出しの数の見積もりは実行の冒頭にログで出るが、そのまま呼び出しが始まるので、見積もりを見てから止めるかどうかを決められない。
終了コード 1 は「一部の要約が欠けたがページは書いた」場合と「認証に失敗してページを書かなかった」場合の両方に使われ、スクリプトから区別できない。
`--callgraph` は要約のキャッシュキーに入るのに `.repowiki/config.yaml` に書けず、フラグを付け忘れるとすべての要約が作り直される。

## What Changes

- `generate` に `--dry-run` を足す。解析と見積もりだけを行い、LLM を呼ばず、`--out` にも `.repowiki/` にも何も書かずに終了コード 0 で終わる
- **BREAKING**：失敗した LLM の呼び出しがあってもページを書き出した場合の終了コードを、1 から 4 に変える。
  1 は、ページを書き出さずに終わったエラー（認証の失敗、解析の失敗など）に限る
- `.repowiki/config.yaml` に `callgraph`、`concurrency`、`usage_limit` を書けるようにする。コマンドラインの指定が優先する
- `allow_credits` は設定ファイルには書けないものとし、書かれていれば `--allow-credits` を使うよう警告して無視する。従量課金に進むかどうかは、実行のたびに明示させる

## Capabilities

### New Capabilities

なし。

### Modified Capabilities

- `cli`: 「呼び出しの失敗と終了コード」で、ページを書き出した部分的な失敗の終了コードを 4 にする。`--dry-run` の要件を足す
- `project-config`: `callgraph`、`concurrency`、`usage_limit` の項目と、`allow_credits` を受け付けない要件を足す

## Non-goals

- `--out` を設定ファイルに書けるようにすること。出力先は利用者の手元の運用で決まり、リポジトリに固定するものではない
- `--dry-run` で費用（USD）を見積もること。モデルごとの単価を repowiki が持つと、価格の改定に追従できない。呼び出しの数と入力のトークン数だけを出す
- `check` と `html` の終了コードを変えること
- 見積もりの後に対話で確認を求めること。`generate` は CI やスクリプトからも動かすので、確認は `--dry-run` で分けて行う

## Impact

- 新設ファイル: なし
- 更新ファイル:
  - `cmd/repowiki/main.go`（`--dry-run` のフラグ、`exitPartial` の定数、使い方の文言、`runGenerate` の流れ、設定ファイルの `callgraph`、`concurrency`、`usage_limit` の反映）
  - `cmd/repowiki/llm.go`（見積もりだけを出して戻る関数）
  - `cmd/repowiki/main_test.go`、`cmd/repowiki/llm_test.go`（テスト）
  - `internal/config/config.go`、`internal/config/config_test.go`（項目の追加と `allow_credits` の警告）
  - `README.md`（generate のフラグの表、失敗したときの表、設定の例）
  - `docs/design/llm.md`（見積もりと `--dry-run` の説明）
- golden の再生成: なし（ページの内容は変わらない）
- 出力と設定の形の変更: `.repowiki/config.yaml` に 3 つの項目が増える。wiki のページのパスは変わらない
- 後の proposal への引き継ぎ:
  - 見出しの言語の切り替え（別の change）は、`--dry-run` の出力には影響しない
  - 自分自身の wiki をコミットして CI で `check` する change では、終了コードが 4 なら生成をやり直す運用を README に書く
