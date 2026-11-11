# Proposal

## Why

既定の運用では、手元で `generate` した出力をコミットし、CI では `check` だけを走らせる（[LLM の使い方](../../../docs/design/llm.md)の「CI での運用」）。
`check` がなければ、コードが変わって文書が古くなったことに気付く手段がない。
縦切りの工程 5 として、根拠の実在、版の一致、本文中の識別子を検査し、手を加えていないページで書き換えの誤検出が出ないことを確かめる。

## What Changes

- `repowiki check <repo> --out <dir>` を実装する。LLM は呼ばない
- `.evidence.json` の根拠ごとに、ノードが現在のグラフに実在するか、内容ハッシュが生成時と一致するか、位置がずれていないかを検査する
- 本文中の識別子（バッククォートで囲んだ名前、設定のキー、パス）が、根拠のノードかそこから一辺で辿れるノードの名前に一致するかを検査する
- ページを `render` と同じ規則でブロックに分け、`.evidence.json` と突き合わせて、手で書き換えたり足したりしたブロックを報告する
- 生成時と手元で Go の版が違えば、検査の冒頭で示す
- 問題の有無を終了コードで返し、CI で使えるようにする

## Capabilities

### New Capabilities

- `evidence-check`: 生成済みの文書を、現在のリポジトリと根拠の一覧に照らして検査する

### Modified Capabilities

- `cli`: `check` サブコマンドを足す（`add-code-structure-pages` で導入）

## Impact

- 新規パッケージ：`internal/verify`
- `internal/render`：ブロックの分割を `internal/verify` と共有する
- 前提：`add-go-structure-graph`、`add-code-structure-pages`。`add-llm-summaries` の LLM のブロックがあれば、本文中の識別子の検査の対象が増える
