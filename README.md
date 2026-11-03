# repowiki

リポジトリから wiki を生成するツール（DeepWiki や CodeWiki と同系統）。
最初の対象言語は Go で、型解決済みの静的解析を使えることを活かす。

## 構成

- `cmd/repowiki`：CLI の入口
- `internal/graph`：言語に依存しないコード構造グラフ。言語ごとの解析器はこの型に変換する

設計の判断と未決事項は [docs/design.md](docs/design.md) にまとめている。

## 予定している工程

1. 静的解析で構造グラフを作る（Go は `go/packages`、`go/types`、`go/callgraph`）
2. 依存の下流から順に要約する（パッケージ依存の DAG をトポロジカル順に辿る）
3. パッケージ、モジュール、全体アーキテクチャの順にページを生成する
4. 各記述に `file:line` の根拠を付け、実在を検査する
5. 質問応答（埋め込み検索とグラフ探索の併用）
6. `git diff` による差分更新

## 開発

```bash
go build ./...
go test ./...
```
