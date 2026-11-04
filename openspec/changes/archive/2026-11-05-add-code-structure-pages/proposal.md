# Proposal

## Why

`--no-llm` で事実だけのページを出せることは、LLM の出力が崩れても正しく残る土台になる（[目的と原則](../../../docs/design/overview.md)）。
縦切りの工程 2 として、構造グラフからモジュールとパッケージのページを書き出し、出力のディレクトリ構成、ブロックの単位、根拠の一覧（`.evidence.json`）の形をここで確定させる。
後続のページはすべてこの形の上に載る。

## What Changes

- `repowiki generate <repo> --out <dir>` を実装し、`--no-llm`、`--goos`、`--goarch`、`--pkgsite` を受け付ける
- `.repowiki/config.yaml` を読み、ビルド構成と pkg.go.dev の扱いを設定できるようにする
- 出力のディレクトリ構成（`modules/<モジュールパス>/pkg/<相対パス>/index.md` など）を決め、ページ間とソースへのリンクを相対パスで書く
- ページをブロック（段落、表の行、箇条書きの項目、見出し）の列として組み立て、各ブロックの本文のハッシュ、根拠のノード ID、版、生成時の位置を `.evidence.json` に書き出す
- モジュールのページ（リポジトリ内のほかのモジュールへの依存、外部依存の一覧）と、パッケージのページ（依存一覧、pkg.go.dev へのリンクまたは公開 API の一覧、生成コードの節、除外されたファイル、ソースへのリンク）を事実だけで出す

## Capabilities

### New Capabilities

- `cli`: コマンドラインの入口。サブコマンド、フラグ、終了コードを扱う
- `project-config`: 解析対象のリポジトリに置く `.repowiki/config.yaml` の読み取りと、コマンドラインの指定との優先順位を扱う
- `wiki-output`: 出力のディレクトリ構成、ページのブロックへの分け方、リンクの書き方、根拠の一覧 `.evidence.json` の形を扱う
- `code-structure-docs`: モジュールとパッケージの階層に沿うページの中身を扱う

### Modified Capabilities

なし

## Impact

- `cmd/repowiki`：引数一つの仮実装を、サブコマンドとフラグの解釈に置き換える
- 新規パッケージ：`internal/render`（ブロックへの分け方は、後で `internal/verify` と共有する）
- 依存：YAML の読み取りのライブラリを一つ追加する
- 前提：`add-go-structure-graph`
