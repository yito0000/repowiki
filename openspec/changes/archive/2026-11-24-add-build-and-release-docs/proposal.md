# Proposal

## Why

縦切りのビルドとデプロイのページは、CI のジョブの依存だけを事実として載せた。
「CI のどのジョブが、何を作り、どこへ出すか」を一枚でわかるようにするには、
Makefile、Dockerfile、GoReleaser を読み、CI のステップと結ぶ必要がある（[設計書ごとの抽出](../../../docs/design/design-docs.md)）。
構成管理とリリースのページは、CI のトリガー、git のタグ、リポジトリ内の文書の記載を根拠にする。
そのため、タグと Markdown の節をここで構造グラフに入れる。
roadmap の三番めの項目で、このリポジトリ自身の GitHub Actions で確かめられる。

## What Changes

- Makefile のターゲットと依存、Dockerfile のステージとベースイメージと最終イメージの成果物を構造グラフに入れる
- GoReleaser の対象の OS とアーキテクチャ、成果物の形式、配布先を構造グラフに入れる
- CI のステップの `run` から呼んでいる Makefile のターゲットとコマンドを結ぶ辺を入れる
- git のタグを `git:tag/<名前>` のノードとして入れる
- リポジトリ内の Markdown を見出しごとの節のノードとして入れる
- `design/build-deploy.md` に、ジョブごとに作るものと出す先の説明（LLM）と、ビルドの手順の事実を足す
- `design/release.md` を作る。ブランチの運用、リリースの手順、バージョニングを、事実と文書の記載に分けて書く
- GoReleaser の対象の OS に既定のビルド構成が含まれなければ、警告して対象の OS を候補として示す

## Non-goals

- GitHub Actions 以外の CI（GitLab CI、CircleCI など）の読み取り
- Makefile の変数展開、`include`、条件分岐の評価。ターゲット名と依存とレシピの行を書かれたまま読むだけにする
- Dockerfile の `ARG` の展開と、ビルドを実際に走らせて成果物を確かめること
- ブランチをノードにすること。クローンのしかたで変わるので入力に含めない
- GitHub のリリースや Releases の API を読むこと（ネットワークに出ない）
- 文書の節の本文を要約すること。節は根拠と例のコードの出どころとしてだけ使う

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

- 新設ファイル:
  - `internal/analyze/ci/makefile.go`、`internal/analyze/ci/dockerfile.go`、`internal/analyze/ci/goreleaser.go`（各 `_test.go` と `testdata/` を含む）
  - `internal/analyze/vcs/vcs.go`（タグのノードを足す。git の呼び出しは `internal/vcs` を使う）
  - `internal/analyze/docs/docs.go`（見出しごとの節のノード）
  - `internal/designdoc/release.go`（構成管理とリリースのページ）
  - `internal/summarize/builddeploy.go`（ジョブごとの説明を書かせる呼び出し）
- 更新ファイル:
  - `internal/graph/graph.go`、`internal/graph/data.go`、`internal/graph/id.go`（ノードの種類 `make-target`、`docker-stage`、`release-target`、`tag`、`doc-section`、辺の種類 `builds`、`invokes`）
  - `internal/vcs/vcs.go`（HEAD のタグだけでなく、すべてのタグと指すコミットを返す関数を足す）
  - `internal/analyze/ci/ci.go`（`Analyze` から三つの読み取りを呼ぶ。ステップの `run` から `invokes` の辺を張る）
  - `cmd/repowiki/check.go` の `analyzeRepo`（vcs と docs の解析を呼ぶ）、`cmd/repowiki/main.go`（GoReleaser の食い違いの警告）
  - `cmd/repowiki/llm.go`（ジョブごとの説明の呼び出し）
  - `internal/designdoc/builddeploy.go`（ビルドの手順の節と説明の段落）、`internal/render/site.go`（`release.md` を足す）
  - `README.md`（構成の一覧と、出力されるページの説明）
- golden の再生成: `internal/render/testdata/golden/design`（`build-deploy.md` の変化と `release.md` の追加）
- 出力・設定の形の変更: wiki に `design/release.md` が増える。`.repowiki/` の設定項目は増えない
- 後続 proposal への引き継ぎ:
  - タグのノードは `add-feature-reference`（リリースの単位の判定）と `add-product-overview` が使う
  - 文書の節のノードは `add-feature-reference`（例の節）と `add-test-design-doc`（方針の記載）が使う
  - 節の ID の付け方（祖先の見出しを含む、重複に `~2`）は、ここで固めたものを後続でも変えない
- 前提：実装済みの縦切りの五つの change（`add-ci-build-deploy-facts` を含む）
