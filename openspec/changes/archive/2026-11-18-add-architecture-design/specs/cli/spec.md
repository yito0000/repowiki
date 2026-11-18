# Spec Delta

## ADDED Requirements

### Requirement: 呼び出しグラフと固定のフラグ

`generate` は `--callgraph=vta|cha` と `--frozen` を受け付けなければならない（SHALL）。
`--callgraph` にほかの値が渡された場合は、受け付ける値を示して 0 以外の終了コードで終わらなければならない（SHALL）。

#### Scenario: RTA を指定する

- **WHEN** `--callgraph=rta` を指定する
- **THEN** 受け付ける値 `vta` と `cha` が標準エラーに出て、終了コードは 2 になる
