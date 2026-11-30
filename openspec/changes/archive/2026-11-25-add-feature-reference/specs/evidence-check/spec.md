# Spec Delta

## ADDED Requirements

### Requirement: 載っていないノード

入口、設定のキー、公開 API の宣言のノードのうち、どのページのブロックの根拠にもなっていないものを、「どのページにも載っていない」として報告し、終了コードを 1 にしなければならない（SHALL）。
`features.yaml` の `excluded` に書かれたノードは報告してはならない（MUST NOT）。

#### Scenario: フラグを足す

- **WHEN** 生成後に `generate` のサブコマンドへフラグ `--verbose` を足して `check` を実行する
- **THEN** `cli:repowiki generate --verbose` がどのページにも載っていないものとして報告され、終了コードは 1 になる

#### Scenario: 除外したノード

- **WHEN** 公開された関数 `DebugDump` が `features.yaml` の `excluded` にある
- **THEN** `DebugDump` は報告されない
