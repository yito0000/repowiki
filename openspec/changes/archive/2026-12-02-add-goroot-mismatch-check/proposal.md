# Proposal

## Why

環境変数 `GOROOT` が指すツールチェーンと PATH の `go` の版が違うと、`generate` は標準ライブラリのパッケージごとのコンパイルのエラーを大量に出して失敗する
（[issue 5](https://github.com/yito0000/repowiki/issues/5)）。
出力からは原因が読み取れず、repowiki はツールチェーンを取得しないので、利用者が直すための手がかりが要る。

## What Changes

- パッケージの読み込みを始める前に、`GOROOT` のツールチェーンの版と `go` コマンドの版を比べ、違えば直し方を示す一行のエラーで終わる

## Non-goals

- `GOROOT` を repowiki が書き換えて解析を続けること
- `GOROOT` を設定していない場合の、Go のインストールの検査
- `GOROOT` のディレクトリがない場合の文言を変えること。`go` コマンド自身が一行のエラーを出す

## Capabilities

### New Capabilities

なし。

### Modified Capabilities

- `go-analysis`: `GOROOT` と `go` コマンドの版の比較を足す

## Impact

- 新設ファイル: `internal/analyze/golang/env_test.go`
- 更新ファイル:
  - `internal/analyze/golang/env.go`（版の比較）
  - `internal/analyze/golang/analyze.go`（`Analyze` から呼ぶ）
  - `README.md`（Go のツールチェーンの説明に、エラーと直し方を足す）
- golden の再生成: なし
- 出力・設定の形の変更: 食い違いがあるときの標準エラー出力が一行になる。終了コードは 1 のままで、wiki と設定項目は変わらない
- 後続 proposal への引き継ぎ: なし
