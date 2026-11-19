# Tasks

## 1. 構造グラフの種類

- [x] 1.1 `internal/graph/graph.go` を更新し、ノードの種類 `make-target`、`docker-stage`、`release-target`、`tag`、`doc-section` と、辺の種類 `builds`、`invokes` を足す。完了の判定：`go build ./...` が通る
- [x] 1.2 `internal/graph/data.go` を更新し、五つのノードの属性の型と `HashInput` を足す。完了の判定：`go build ./...` が通る
- [x] 1.3 `internal/graph/id.go` を更新し、五つのノードの ID を作る関数を足す。完了の判定：`go build ./...` が通る
- [x] 1.4 `internal/graph/graph_test.go` を更新し、直列化のテストを足す。完了の判定：`go test ./internal/graph/...` が通る
  - タグのノードの内容ハッシュが、指すコミットのハッシュだけで変わる
  - 文書の節のノードの ID が、祖先の見出しを含む

## 2. ビルドの設定の解析

- [x] 2.1 `internal/analyze/ci/makefile.go` を新設し、Makefile のターゲット、依存、レシピの行を読む。完了の判定：2.2 のテストが通る
- [x] 2.2 `internal/analyze/ci/makefile_test.go` を新設し、`internal/analyze/ci/testdata/make/Makefile` でテストする。完了の判定：`go test ./internal/analyze/ci/...` が通る
  - `build` が `generate` に依存する辺がある
  - `.PHONY` の行はターゲットにならない
  - 変数で組み立てたターゲット名はノードにならない
- [x] 2.3 `internal/analyze/ci/dockerfile.go` を新設し、ステージ、ベースイメージ、`COPY --from` の辺、最終ステージの成果物を読む。完了の判定：2.4 のテストが通る
- [x] 2.4 `internal/analyze/ci/dockerfile_test.go` を新設し、`internal/analyze/ci/testdata/docker/Dockerfile`（マルチステージ）でテストする。完了の判定：`go test ./internal/analyze/ci/...` が通る
  - 二つのステージのノードと、`COPY --from=build` の辺がある
  - 最終ステージの `ENTRYPOINT` が成果物の属性に入る
- [x] 2.5 `internal/analyze/ci/goreleaser.go` を新設し、`.goreleaser.yaml` の対象の OS とアーキテクチャ、成果物の形式、配布先を読む。完了の判定：2.6 のテストが通る
- [x] 2.6 `internal/analyze/ci/goreleaser_test.go` を新設し、`internal/analyze/ci/testdata/goreleaser/.goreleaser.yaml` でテストする。完了の判定：`go test ./internal/analyze/ci/...` が通る
  - 三つの OS と二つのアーキテクチャが属性に入る
  - `brews` と `dockers` の配布先が属性に入る
- [x] 2.7 `internal/analyze/ci/ci.go` を更新し、`Analyze` から 2.1、2.3、2.5 の読み取りを呼び、ステップの `run` から Makefile のターゲット、Dockerfile、GoReleaser への `invokes` の辺を張る。完了の判定：2.8 のテストが通る
- [x] 2.8 `internal/analyze/ci/ci_test.go` にテストを足す。完了の判定：`go test ./internal/analyze/ci/...` が通る
  - `run: make test` のステップから `test` のターゲットへの辺がある
  - `run: docker build .` のステップから Dockerfile の最終ステージへの辺がある
  - `goreleaser/goreleaser-action` を使うステップから GoReleaser のノードへの辺がある
- [x] 2.9 `cmd/repowiki/main.go` を更新し、GoReleaser の対象の OS に解析のビルド構成の OS が含まれなければ、対象の OS を候補として警告する。完了の判定：2.10 のテストが通る
- [x] 2.10 `cmd/repowiki/main_test.go` にテストを足す。完了の判定：`go test ./cmd/repowiki/...` が通る
  - 対象が `windows` だけで `--goos` を指定しないと、`windows` を候補とする警告が出る
  - 対象に `linux` が含まれれば警告は出ない

## 3. タグと文書の解析

- [x] 3.1 `internal/vcs/vcs.go` を更新し、すべてのタグと指すコミットのハッシュを返す関数を足す。完了の判定：`go build ./...` が通る
- [x] 3.2 `internal/analyze/vcs/vcs.go` を新設し、3.1 の結果からタグのノードを足す。git のリポジトリでなければ警告して何も足さない。完了の判定：3.3 のテストが通る
- [x] 3.3 `internal/analyze/vcs/vcs_test.go` を新設し、一時ディレクトリに作った git のリポジトリでテストする。完了の判定：`go test ./internal/analyze/vcs/...` が通る
  - タグを別のコミットに付け替えると、内容ハッシュが変わる
  - タグのないリポジトリでは、タグのノードがなく、タグがなかったことが結果に残る
  - `.git` のないディレクトリでは、警告が出てタグのノードがない
- [x] 3.4 `internal/analyze/docs/docs.go` を新設し、Markdown の見出しごとの節のノード、祖先の見出しを含む ID、重複への `~2`、コードブロックの言語の属性を入れる。完了の判定：3.5 のテストが通る
- [x] 3.5 `internal/analyze/docs/docs_test.go` を新設し、`internal/analyze/docs/testdata/` の文書でテストする。完了の判定：`go test ./internal/analyze/docs/...` が通る
  - 同じ名前の見出しが二つあると、二つめの ID に `~2` が付く
  - 子の節を変えても、親の節の内容ハッシュは変わらない
  - README の使い方の例のコードブロックが、言語の属性付きで節に入る
  - `vendor/`、`testdata/`、`node_modules/`、repowiki の出力の下の文書は入らない
- [x] 3.6 `cmd/repowiki/check.go` の `analyzeRepo` を更新し、3.2 と 3.4 の解析を呼ぶ。完了の判定：`go test ./cmd/repowiki/...` が通る

## 4. ページ

- [x] 4.1 `internal/designdoc/builddeploy.go` を更新し、ビルドの手順の節（Makefile のターゲット、Docker のステージ、GoReleaser の対象と配布先）を事実から書く。完了の判定：4.3 のテストが通る
- [x] 4.2 `internal/summarize/builddeploy.go` を新設し、ワークフローごとにジョブが作るものと出す先の説明を書かせる。キャッシュキーは design.md のとおりにする。完了の判定：4.4 のテストが通る
- [x] 4.3 `internal/designdoc/builddeploy_test.go` にテストを足す。完了の判定：`go test ./internal/designdoc/...` が通る
  - Dockerfile と GoReleaser があると、ビルドの手順の節に両方が載る
  - `--no-llm` ではジョブごとの説明の段落がなく、事実の節だけが載る
- [x] 4.4 `internal/summarize/summarize_test.go` に、偽の LLM の実装で説明の呼び出しを確かめるテストを足す。完了の判定：`go test ./internal/summarize/...` が通る
  - release のジョブの説明の根拠が、ジョブと GoReleaser のノードになる
  - ステップの `run` を変えると、そのワークフローの説明だけが作り直される
- [x] 4.5 `cmd/repowiki/llm.go` を更新し、4.2 の呼び出しを要約の後に呼び、利用上限で止まったときの残りの数に含める。完了の判定：`go test ./cmd/repowiki/...` が通る
- [x] 4.6 `internal/designdoc/release.go` を新設し、ブランチの運用、リリースの手順、バージョニングの節を、事実と文書の節の引用に分けて書く。完了の判定：4.7 のテストが通る
- [x] 4.7 `internal/designdoc/release_test.go` を新設する。完了の判定：`go test ./internal/designdoc/...` が通る
  - 何も根拠のないリポジトリでは、ページが作られない
  - `main` への push でデプロイするワークフローがあると、ブランチの運用の節に事実として載る
  - 文書の記載がない場合に、ブランチ戦略の名前（git-flow など）が現れない
  - タグで GoReleaser を動かすと、リリースの手順の節に載る
  - v2 のモジュールでは、バージョニングの節にメジャーバージョンのパスが載る
  - タグのないクローンでは、バージョニングの節に判定できなかったことが書かれる
- [x] 4.8 `internal/render/site.go` を更新し、`designdoc.Release` のページを足す。完了の判定：`go build ./...` が通る
- [x] 4.9 `go test ./internal/render/... -update` で golden を再生成する。完了の判定：`git diff internal/render/testdata/golden` の差分が `build-deploy.md` のビルドの手順の節と `release.md` の追加だけである
- [x] 4.10 `README.md` の構成の一覧に `internal/analyze/vcs`、`internal/analyze/docs` を、使い方に `design/release.md` を足す。完了の判定：目視

## 5. 結合の確認

- [ ] 5.1 このリポジトリ自身に GitHub Actions のワークフローを足した状態で `generate` を実行する。完了の判定：終了コード 0 で、`design/build-deploy.md` と `design/release.md` が書き出される
- [ ] 5.2 5.1 の二つのページを読む。完了の判定：目視で、推測で書かれた記述がないことを確かめ、見つけたものを design.md に記録する
- [ ] 5.3 5.1 の直後に `check` を実行する。完了の判定：タグと文書の節を根拠にする記述で報告が出ない

## 6. テストの確認

- [x] 6.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 6.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 6.3 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0 で、ページが書き出される
