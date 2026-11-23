# Spec Delta

## ADDED Requirements

### Requirement: 図の補助データ

出力先の直下に `.diagrams.json` を書き出し、図のブロックごとに、ページのパスと正規化後の本文のハッシュ、図の種類、
図の中の名前と構造グラフのノード ID の対応、ノード、辺、枠ごとの記述の行を記録しなければならない（SHALL）。
ノードに説明のページがある場合は、そのページのパスを記録しなければならない（SHALL）。
図のブロックがない場合も、空の一覧として書き出さなければならない（SHALL）。

#### Scenario: ジョブの依存の図

- **WHEN** ジョブ `build` と `test` と、`test` から `build` への依存を持つ図を書き出す
- **THEN** `.diagrams.json` のその図の記録には、二つのジョブのノード ID と図の中の名前の対応と、一本の辺の記述の行が載る

#### Scenario: 図のないリポジトリ

- **WHEN** CI のワークフローも入口もテーブルもない、図を一つも持たないリポジトリを生成する
- **THEN** `.diagrams.json` は図の記録が空の一覧として書き出される

### Requirement: 補助データから図の記述を組み立て直せる

`.diagrams.json` の一つの図の記録にあるすべてのノード、辺、枠の行を決めた規則で組み立てた結果は、
ページの図のコードブロックの記述とバイト単位で一致しなければならない（SHALL）。

#### Scenario: 入れ子の枠を持つ依存の図

- **WHEN** コンポーネントの枠の中にパッケージを置いたアーキテクチャの依存の図を書き出し、`.diagrams.json` の記録から記述を組み立て直す
- **THEN** 組み立てた記述は `design/architecture.md` の図のコードブロックの中身と一致する

### Requirement: 補助データはページと根拠の一覧を変えない

`.diagrams.json` を足しても、ページの Markdown と `.evidence.json` の内容を変えてはならない（MUST NOT）。
`.diagrams.json` は、同じ入力からは同じバイト列で書き出さなければならない（SHALL）。

#### Scenario: 補助データの追加前後

- **WHEN** 補助データを書き出す版と書き出さない版で、同じリポジトリを `generate --no-llm` で生成する
- **THEN** 二つの出力の `.md` と `.evidence.json` はバイト単位で一致し、差は `.diagrams.json` の有無だけである
