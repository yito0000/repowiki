# Proposal

## Why

縦切りのビルドとデプロイのページは、CI のジョブの依存だけを事実として載せた。
「CI のどのジョブが、何を作り、どこへ出すか」を一枚でわかるようにするには、Makefile、Dockerfile、GoReleaser を読み、CI のステップと結ぶ必要がある（[設計書ごとの抽出](../../../docs/design/design-docs.md)）。
構成管理とリリースのページは、CI のトリガー、git のタグ、リポジトリ内の文書の記載を根拠にするので、タグと Markdown の節をここで構造グラフに入れる。
roadmap の三番めの項目で、このリポジトリ自身の GitHub Actions で確かめられる。

## What Changes

- Makefile のターゲットと依存、Dockerfile のステージとベースイメージと最終イメージの成果物、GoReleaser の対象の OS とアーキテクチャと成果物の形式と配布先を、構造グラフに入れる
- CI のステップの `run` から呼んでいる Makefile のターゲットとコマンドを結ぶ辺を入れる
- git のタグを `git:tag/<名前>` のノードとして入れる
- リポジトリ内の Markdown を見出しごとの節のノードとして入れる
- `design/build-deploy.md` に、ジョブごとに作るものと出す先の説明（LLM）と、ビルドの手順の事実を足す
- `design/release.md` を作る。ブランチの運用、リリースの手順、バージョニングを、事実と文書の記載に分けて書く
- GoReleaser の対象の OS に既定のビルド構成が含まれなければ、警告して対象の OS を候補として示す

## Capabilities

### New Capabilities

- `build-analysis`: Makefile、Dockerfile、GoReleaser の設定を読み、構造グラフに入れる
- `vcs-analysis`: 解析時のクローンにある git のタグを構造グラフに入れる
- `docs-analysis`: リポジトリ内の Markdown を見出しごとの節として構造グラフに入れる
- `release-doc`: 設計書「構成管理とリリース」のページの中身を扱う

### Modified Capabilities

- `build-deploy-doc`: ビルドの手順と、ジョブごとの説明を足す（`add-ci-build-deploy-facts` で導入）
- `go-analysis`: GoReleaser の対象の OS とビルド構成の食い違いの警告を足す（`add-go-structure-graph` で導入）
- `ci-analysis`: ステップから Makefile のターゲットへの辺を足す（`add-ci-build-deploy-facts` で導入）

## Impact

- 新規パッケージ：`internal/analyze/vcs`、`internal/analyze/docs`。`internal/analyze/ci` に Makefile、Dockerfile、GoReleaser を足す
- 実行環境：タグの読み取りに `git` コマンドを使う
- 前提：縦切りの五つの change
