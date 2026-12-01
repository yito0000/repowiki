# Design

## Context

go1.27.3 の `go` に対して `GOROOT` だけを go1.27.4 に向けると、issue と同じエラーが 57 行出ることを確かめた（2026-12-02、windows/amd64）。
このとき `go env GOVERSION` は `go` コマンドの版（go1.27.3）を返し、`$GOROOT/VERSION` の一行めは `go1.27.4` だった。
`Analyze` は `GOVERSION` を既に取得しているので、比べるために必要なのは `$GOROOT/VERSION` だけである。

## Goals / Non-Goals

**Goals:**

- コマンドの呼び出しを増やさずに検出する

**Non-Goals:**

- proposal の Non-goals のとおり

## Decisions

### 食い違いを見つけたら止める

**選択肢:**

- (a) `GOROOT` を `go` に渡す環境から取り除く — Pros: そのまま解析できる / Cons: 利用者の指定を黙って無視し、意図と違うツールチェーンで wiki ができる
- (b) 直し方を示して止める ← 採用 — Pros: どちらの版を使うかを利用者が決める / Cons: 利用者の操作が要る

**採用: (b)**。理由: ツールチェーンの版は出力とキャッシュキーを変える入力なので、repowiki が選ばない。

### 版を `$GOROOT/VERSION` から読む

**選択肢:**

- (a) `go tool compile -V` を実行する — Pros: 実際のコンパイラの版が分かる / Cons: コマンドの呼び出しが増える
- (b) `$GOROOT/bin/go version` を実行する — Pros: 開発版でも読める / Cons: `GOROOT` の下の実行ファイルを余分に動かす
- (c) `$GOROOT/VERSION` の一行めを読む ← 採用 — Pros: ファイルを一つ読むだけで済む / Cons: 開発版のツリーにはファイルがない

**採用: (c)**。理由: 配布されたツールチェーンには `VERSION` があり、issue の状況を検出できる。ファイルがなければ検査を飛ばすので、開発版の利用者を妨げない。

`GOVERSION` には実験の指定（`go1.27.3 X:...`）が続くことがあるので、両方とも最初の空白までを比べる。
環境変数 `GOROOT` がないときは検査しない。`go` コマンドが自分の位置から `GOROOT` を決めるためである。

### 検査の位置

`goEnvVersion` の直後、`checkToolchain` の前に置く。
後に置くと、`GOROOT` の食い違いがある環境で、別の版のインストールを求めるエラーが先に出ることがある。

### 呼び出し回数・費用・キャッシュキー

LLM の呼び出しより前の検査であり、費用とキャッシュキーは変わらない。

## Risks / Trade-offs

- [配布物が `VERSION` に独自の接尾辞を付け、`GOVERSION` と食い違う] → 誤って止まる報告があれば、そのときに比較を緩める
