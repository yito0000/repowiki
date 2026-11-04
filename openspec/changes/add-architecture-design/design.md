# Design

## Context

判断は [処理の流れと構成要素](../../../docs/design/pipeline.md)、[LLM の使い方](../../../docs/design/llm.md) の「LLM が決めた単位の固定」、[生成する文書](../../../docs/design/documents.md) の「図と読みやすさ」にある。

## Goals / Non-Goals

**Goals:**

- 単位の一覧の読み書き、消えた ID の警告、`--frozen` を、機能とドメインの型でも使い回せる一つの実装にする
- 呼び出しグラフの構築の費用を測り、CHA に切り替える閾値を決める

**Non-Goals:**

- ユースケースのシーケンス図は描かない（`add-usecase-and-business-logic-docs`）
- サービス間の依存（転送先の URL）は描かない（`add-entrypoint-config-extraction` で根拠を入れた後に扱う）

## Decisions

### 単位の一覧は members のノードの種類だけを変えた同じ形にする

```yaml
components:
  - slug: storage
    title: 保存
    members:
      - example.com/mod/internal/store
excluded: []
```

読み書きは `Registry[T]` のような一つの型で行い、ファイルごとの違いは members に入れてよいノードの種類の検査だけにする。

### CHA は VTA の途中の成果物として使う

VTA は初期の呼び出しグラフを入力に取るので、まず CHA を作る。
閾値を超えた場合や `--callgraph=cha` の場合は、そこで止めて CHA を使う。
RTA は `main` を持たないライブラリに使えないので選択肢に入れない。

### ディレクトリの畳み方

パッケージのパスをモジュールのルートからの相対パスにし、末尾の要素を一つずつ落としてまとめる。
ノードの数が上限以下になった最初の段で描く。
畳んだノードの表示名は、そのディレクトリのパスに `/…` を付けたものとする。

## Risks / Trade-offs

- [VTA の時間とメモリが大きなリポジトリで想定を超える] → 閾値で CHA に切り替える。閾値は、VTA の時間が解析全体の時間を超えない関数の数として測って決める
- [LLM のコンポーネントの束ね方が初回だけで決まり、質の悪い束ね方が残る] → 利用者が `components.yaml` を書き換えれば次回の入力になる

## Open Questions

- CHA に切り替える SSA の関数の数の閾値（大きなリポジトリで測って決める）
